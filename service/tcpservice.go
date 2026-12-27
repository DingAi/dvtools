package service

import (
	"errors"
	"fmt"
	"io"
	"net"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	tcpMaxLogEntries = 500
	tcpReadTimeout   = 30 * time.Second
	tcpReadBuffer    = 4096
)

// TCPService 提供 TCP 服务端生命周期管理、连接管理和收发日志。
// 对应脚本: tcp-server.go
type TCPService struct {
	mu         sync.Mutex
	listener   net.Listener
	conns      map[string]*tcpConnection
	logs       []TCPLogEntry
	seq        uint64
	running    bool
	listenAddr string
}

type tcpConnection struct {
	info TCPClientInfo
	conn net.Conn
}

func NewTCPService() *TCPService {
	return &TCPService{
		conns: make(map[string]*tcpConnection),
		logs:  make([]TCPLogEntry, 0),
	}
}

// TCPServerConfig 是 TCP 服务端监听配置。
type TCPServerConfig struct {
	Host string `json:"host"`
	Port int    `json:"port"`
}

// TCPServerStatus 是服务端状态。
type TCPServerStatus struct {
	Running    bool   `json:"running"`
	ListenAddr string `json:"listenAddr"`
	Error      string `json:"error,omitempty"`
}

// TCPClientInfo 是一个已连接客户端的信息。
type TCPClientInfo struct {
	ID          string `json:"id"`
	RemoteAddr  string `json:"remoteAddr"`
	ConnectedAt string `json:"connectedAt"`
}

// TCPClientDisconnected 是客户端断开事件负载。
type TCPClientDisconnected struct {
	ID         string `json:"id"`
	RemoteAddr string `json:"remoteAddr"`
}

// TCPLogEntry 是一条收发/系统日志。
type TCPLogEntry struct {
	Time       string `json:"time"`
	Direction  string `json:"direction"` // "in" | "out" | "system"
	ConnID     string `json:"connId,omitempty"`
	RemoteAddr string `json:"remoteAddr,omitempty"`
	Hex        string `json:"hex,omitempty"`
	Text       string `json:"text"`
	Length     int    `json:"length"`
	Level      string `json:"level,omitempty"` // "info" | "error"，仅系统日志使用
}

// TCPServerState 是页面初始化时用于同步当前状态的快照。
type TCPServerState struct {
	Status  TCPServerStatus `json:"status"`
	Clients []TCPClientInfo `json:"clients"`
	Logs    []TCPLogEntry   `json:"logs"`
}

// StartTCPServer 启动监听并返回监听地址。
// 事件: tcp:server:status / tcp:log
func (s *TCPService) StartTCPServer(cfg TCPServerConfig) (*TCPServerStatus, error) {
	if cfg.Port < 1 || cfg.Port > 65535 {
		return nil, fmt.Errorf("端口必须在 1 ~ 65535 之间")
	}

	host := strings.TrimSpace(cfg.Host)
	addr := net.JoinHostPort(host, strconv.Itoa(cfg.Port))

	s.mu.Lock()
	if s.running {
		current := s.listenAddr
		s.mu.Unlock()
		return nil, fmt.Errorf("TCP 服务已在运行，当前监听 %s", current)
	}

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		s.mu.Unlock()
		return nil, fmt.Errorf("监听 %s 失败: %w", addr, err)
	}

	if s.conns == nil {
		s.conns = make(map[string]*tcpConnection)
	}
	s.listener = ln
	s.running = true
	s.listenAddr = ln.Addr().String()
	status := TCPServerStatus{Running: true, ListenAddr: s.listenAddr}
	entry := s.appendLogLocked(TCPLogEntry{
		Direction: "system",
		Text:      fmt.Sprintf("TCP 服务已启动，监听 %s", s.listenAddr),
		Level:     "info",
	})
	s.mu.Unlock()

	emitEvent("tcp:server:status", status)
	emitEvent("tcp:log", entry)
	go s.acceptLoop(ln)
	return &status, nil
}

// StopTCPServer 停止监听并关闭所有客户端连接。
func (s *TCPService) StopTCPServer() error {
	return s.stop(true)
}

// ServiceShutdown 在应用退出时释放监听端口和客户端连接。
func (s *TCPService) ServiceShutdown() error {
	return s.stop(false)
}

func (s *TCPService) stop(emit bool) error {
	s.mu.Lock()
	if !s.running && s.listener == nil {
		s.mu.Unlock()
		return nil
	}

	ln := s.listener
	addr := s.listenAddr
	clients := make([]*tcpConnection, 0, len(s.conns))
	for _, c := range s.conns {
		clients = append(clients, c)
	}

	s.listener = nil
	s.running = false
	s.listenAddr = ""
	s.conns = make(map[string]*tcpConnection)

	var entry TCPLogEntry
	if emit {
		entry = s.appendLogLocked(TCPLogEntry{
			Direction: "system",
			Text:      fmt.Sprintf("TCP 服务已停止（原监听 %s）", addr),
			Level:     "info",
		})
	}
	s.mu.Unlock()

	if ln != nil {
		_ = ln.Close()
	}
	for _, c := range clients {
		_ = c.conn.Close()
	}

	if emit {
		for _, c := range clients {
			emitEvent("tcp:client:disconnected", TCPClientDisconnected{
				ID:         c.info.ID,
				RemoteAddr: c.info.RemoteAddr,
			})
		}
		emitEvent("tcp:log", entry)
		emitEvent("tcp:server:status", TCPServerStatus{Running: false})
	}
	return nil
}

func (s *TCPService) acceptLoop(ln net.Listener) {
	for {
		conn, err := ln.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return
			}
			s.mu.Lock()
			stillRunning := s.running && s.listener == ln
			var entry TCPLogEntry
			if stillRunning {
				entry = s.appendLogLocked(TCPLogEntry{
					Direction: "system",
					Text:      "接受连接失败: " + err.Error(),
					Level:     "error",
				})
			}
			s.mu.Unlock()
			if !stillRunning {
				return
			}
			emitEvent("tcp:log", entry)
			continue
		}

		s.mu.Lock()
		if !s.running || s.listener != ln {
			s.mu.Unlock()
			_ = conn.Close()
			return
		}
		s.seq++
		id := fmt.Sprintf("c%d", s.seq)
		info := TCPClientInfo{
			ID:          id,
			RemoteAddr:  conn.RemoteAddr().String(),
			ConnectedAt: time.Now().Format("15:04:05"),
		}
		s.conns[id] = &tcpConnection{info: info, conn: conn}
		entry := s.appendLogLocked(TCPLogEntry{
			Direction:  "system",
			ConnID:     id,
			RemoteAddr: info.RemoteAddr,
			Text:       fmt.Sprintf("新连接 %s 来自 %s", id, info.RemoteAddr),
			Level:      "info",
		})
		s.mu.Unlock()

		emitEvent("tcp:client:connected", info)
		emitEvent("tcp:log", entry)
		go s.handleConn(id, conn)
	}
}

func (s *TCPService) handleConn(id string, conn net.Conn) {
	buf := make([]byte, tcpReadBuffer)
	reason := "连接关闭"

	for {
		_ = conn.SetReadDeadline(time.Now().Add(tcpReadTimeout))
		n, err := conn.Read(buf)
		if n > 0 {
			data := make([]byte, n)
			copy(data, buf[:n])
			entry := s.dataLog("in", id, conn.RemoteAddr().String(), data)
			emitEvent("tcp:log", entry)
		}
		if err != nil {
			reason = describeReadError(err)
			break
		}
	}

	_ = conn.Close()

	s.mu.Lock()
	client, ok := s.conns[id]
	if ok {
		delete(s.conns, id)
	}
	s.mu.Unlock()

	if !ok {
		// 服务端主动停止时已清理连接并广播过断开事件。
		return
	}

	emitEvent("tcp:client:disconnected", TCPClientDisconnected{
		ID:         id,
		RemoteAddr: client.info.RemoteAddr,
	})
	entry := s.addLog(TCPLogEntry{
		Direction:  "system",
		ConnID:     id,
		RemoteAddr: client.info.RemoteAddr,
		Text:       fmt.Sprintf("连接关闭 %s (%s)：%s", id, client.info.RemoteAddr, reason),
		Level:      "info",
	})
	emitEvent("tcp:log", entry)
}

func describeReadError(err error) string {
	if errors.Is(err, io.EOF) {
		return "对端主动关闭连接"
	}
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() {
		return "读超时（30 秒无数据）"
	}
	if errors.Is(err, net.ErrClosed) {
		return "连接已关闭"
	}
	return "读取错误: " + err.Error()
}

// SendToClient 向指定客户端发送数据。isHex 为 true 时 data 按十六进制解析。
func (s *TCPService) SendToClient(id string, data string, isHex bool) error {
	payload, err := buildTCPPayload(data, isHex)
	if err != nil {
		return err
	}

	s.mu.Lock()
	client, ok := s.conns[id]
	s.mu.Unlock()
	if !ok {
		return fmt.Errorf("客户端 %s 不存在或已断开", id)
	}

	if _, err := writeTCPData(client.conn, payload); err != nil {
		return fmt.Errorf("发送到 %s 失败: %w", id, err)
	}

	entry := s.dataLog("out", id, client.info.RemoteAddr, payload)
	emitEvent("tcp:log", entry)
	return nil
}

// Broadcast 向所有已连接客户端发送数据。
func (s *TCPService) Broadcast(data string, isHex bool) error {
	payload, err := buildTCPPayload(data, isHex)
	if err != nil {
		return err
	}

	s.mu.Lock()
	targets := make([]*tcpConnection, 0, len(s.conns))
	for _, c := range s.conns {
		targets = append(targets, c)
	}
	s.mu.Unlock()

	if len(targets) == 0 {
		return fmt.Errorf("当前没有已连接的客户端")
	}

	succeeded := 0
	failures := make([]string, 0)
	for _, c := range targets {
		if _, err := writeTCPData(c.conn, payload); err != nil {
			failures = append(failures, fmt.Sprintf("%s: %v", c.info.ID, err))
			continue
		}
		succeeded++
	}

	if succeeded > 0 {
		entry := s.addLog(TCPLogEntry{
			Direction:  "out",
			RemoteAddr: "全部客户端",
			Hex:        formatHexBytes(payload),
			Text:       string(payload),
			Length:     len(payload),
		})
		emitEvent("tcp:log", entry)
	}

	if len(failures) > 0 {
		return fmt.Errorf("部分客户端发送失败: %s", strings.Join(failures, "; "))
	}
	return nil
}

// DisconnectClient 主动断开指定客户端。
func (s *TCPService) DisconnectClient(id string) error {
	s.mu.Lock()
	client, ok := s.conns[id]
	s.mu.Unlock()
	if !ok {
		return fmt.Errorf("客户端 %s 不存在或已断开", id)
	}
	if err := client.conn.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
		return fmt.Errorf("断开 %s 失败: %w", id, err)
	}
	return nil
}

// GetServerState 返回当前服务状态、客户端列表与日志快照。
func (s *TCPService) GetServerState() TCPServerState {
	s.mu.Lock()
	defer s.mu.Unlock()

	clients := make([]TCPClientInfo, 0, len(s.conns))
	for _, c := range s.conns {
		clients = append(clients, c.info)
	}
	sort.Slice(clients, func(i, j int) bool {
		if clients[i].ConnectedAt == clients[j].ConnectedAt {
			return connIDLess(clients[i].ID, clients[j].ID)
		}
		return clients[i].ConnectedAt < clients[j].ConnectedAt
	})

	logs := make([]TCPLogEntry, len(s.logs))
	copy(logs, s.logs)

	return TCPServerState{
		Status: TCPServerStatus{
			Running:    s.running,
			ListenAddr: s.listenAddr,
		},
		Clients: clients,
		Logs:    logs,
	}
}

func connIDLess(a, b string) bool {
	if len(a) != len(b) {
		return len(a) < len(b)
	}
	return a < b
}

func writeTCPData(conn net.Conn, payload []byte) (int, error) {
	_ = conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	return conn.Write(payload)
}

func buildTCPPayload(data string, isHex bool) ([]byte, error) {
	if isHex {
		payload, err := parseHexString(data)
		if err != nil {
			return nil, fmt.Errorf("HEX 数据无效: %w", err)
		}
		if len(payload) == 0 {
			return nil, fmt.Errorf("发送内容不能为空")
		}
		return payload, nil
	}
	if data == "" {
		return nil, fmt.Errorf("发送内容不能为空")
	}
	return []byte(data), nil
}

func (s *TCPService) dataLog(direction, id, remoteAddr string, data []byte) TCPLogEntry {
	return s.addLog(TCPLogEntry{
		Direction:  direction,
		ConnID:     id,
		RemoteAddr: remoteAddr,
		Hex:        formatHexBytes(data),
		Text:       string(data),
		Length:     len(data),
	})
}

func (s *TCPService) addLog(entry TCPLogEntry) TCPLogEntry {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.appendLogLocked(entry)
}

func (s *TCPService) appendLogLocked(entry TCPLogEntry) TCPLogEntry {
	if entry.Time == "" {
		entry.Time = time.Now().Format("15:04:05.000")
	}
	s.logs = append(s.logs, entry)
	if len(s.logs) > tcpMaxLogEntries {
		trimmed := make([]TCPLogEntry, tcpMaxLogEntries)
		copy(trimmed, s.logs[len(s.logs)-tcpMaxLogEntries:])
		s.logs = trimmed
	}
	return entry
}
