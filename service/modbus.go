package service

import (
	"context"
	"fmt"
	"sync"
	"time"

	"go.bug.st/serial"
)

// ModbusService 封装 Modbus RTU 串口读取与从站地址扫描。
// 对应脚本: modbus-rtu-tr.go、modbus-scan.go
type ModbusService struct {
	// opMu 保证同一时间只有一个串口操作（读取或扫描）占用串口。
	opMu sync.Mutex

	mu         sync.Mutex
	scanning   bool
	scanCancel context.CancelFunc
}

func NewModbusService() *ModbusService {
	return &ModbusService{}
}

// RTUReadConfig 是一次 Modbus RTU 寄存器读取的配置。
type RTUReadConfig struct {
	PortName  string `json:"portName"`
	BaudRate  int    `json:"baudRate"`
	DataBits  int    `json:"dataBits"`
	Parity    string `json:"parity"`
	StopBits  int    `json:"stopBits"`
	SlaveID   int    `json:"slaveId"`
	FuncCode  int    `json:"funcCode"`
	StartAddr int    `json:"startAddr"`
	RegCount  int    `json:"regCount"`
	TimeoutMs int    `json:"timeoutMs"`
}

// RTUReadResult 是一次读取的结果，Frame 是对完整返回帧的字段拆解，
// Decoded 复用了十六进制解析器的数据结构（与 Frame.Decoded 相同）。
type RTUReadResult struct {
	RequestHex  string        `json:"requestHex"`
	ResponseHex string        `json:"responseHex"`
	DataHex     string        `json:"dataHex"`
	DataLength  int           `json:"dataLength"`
	Frame       *RTUFrameInfo `json:"frame"`
	Decoded     *DecodeResult `json:"decoded"`
}

// ScanConfig 是从站地址扫描配置。
type ScanConfig struct {
	PortName   string `json:"portName"`
	BaudRate   int    `json:"baudRate"`
	DataBits   int    `json:"dataBits"`
	Parity     string `json:"parity"`
	StopBits   int    `json:"stopBits"`
	SlaveStart int    `json:"slaveStart"`
	SlaveEnd   int    `json:"slaveEnd"`
	TimeoutMs  int    `json:"timeoutMs"`
	FrameGapMs int    `json:"frameGapMs"`
	RetryCount int    `json:"retryCount"`
}

// ScanFound 是一个在线的从站。
type ScanFound struct {
	Address       int           `json:"address"`
	FunctionCode  int           `json:"functionCode"`
	ResponseHex   string        `json:"responseHex"`
	Exception     bool          `json:"exception"`
	ExceptionCode int           `json:"exceptionCode,omitempty"`
	DataHex       string        `json:"dataHex,omitempty"`
	Decoded       *DecodeResult `json:"decoded,omitempty"`
	Time          string        `json:"time"`
}

// ScanProgress 是扫描过程中的进度事件负载。
type ScanProgress struct {
	Current    int `json:"current"`
	Total      int `json:"total"`
	Address    int `json:"address"`
	FoundCount int `json:"foundCount"`
}

// ScanDone 是扫描完成/停止时的事件负载。
type ScanDone struct {
	Found     []ScanFound `json:"found"`
	Stopped   bool        `json:"stopped"`
	ElapsedMs int64       `json:"elapsedMs"`
	Total     int         `json:"total"`
	Scanned   int         `json:"scanned"`
}

// ReadRegisters 打开串口，发送 0x03 / 0x04 读寄存器请求并解析响应。
func (s *ModbusService) ReadRegisters(cfg RTUReadConfig) (*RTUReadResult, error) {
	if cfg.TimeoutMs <= 0 {
		cfg.TimeoutMs = 500
	}
	if cfg.TimeoutMs < 50 {
		cfg.TimeoutMs = 50
	}
	if cfg.TimeoutMs > 10000 {
		cfg.TimeoutMs = 10000
	}

	if cfg.SlaveID < 1 || cfg.SlaveID > 247 {
		return nil, fmt.Errorf("从站地址必须在 1 ~ 247 之间")
	}
	if cfg.FuncCode != 3 && cfg.FuncCode != 4 {
		return nil, fmt.Errorf("功能码只支持 3(读保持寄存器) 或 4(读输入寄存器)")
	}
	if cfg.StartAddr < 0 || cfg.StartAddr > 65535 {
		return nil, fmt.Errorf("起始地址必须在 0 ~ 65535 之间")
	}
	if cfg.RegCount < 1 || cfg.RegCount > 125 {
		return nil, fmt.Errorf("寄存器数量必须在 1 ~ 125 之间")
	}
	if cfg.StartAddr+cfg.RegCount-1 > 65535 {
		return nil, fmt.Errorf("起始地址 + 寄存器数量超出 65535 上限")
	}

	if !s.opMu.TryLock() {
		return nil, fmt.Errorf("串口正在被其他操作占用（扫描进行中），请稍后再试")
	}
	defer s.opMu.Unlock()

	port, _, err := openSerialPort(cfg.PortName, cfg.BaudRate, cfg.DataBits, cfg.Parity, cfg.StopBits)
	if err != nil {
		return nil, err
	}
	defer port.Close()

	slave := byte(cfg.SlaveID)
	fc := byte(cfg.FuncCode)
	req := buildReadRequest(slave, fc, uint16(cfg.StartAddr), uint16(cfg.RegCount))

	frame, err := exchangeRTU(port, req, slave, fc, time.Duration(cfg.TimeoutMs)*time.Millisecond)
	if err != nil {
		return nil, err
	}

	if frame[1] == (fc | 0x80) {
		return nil, fmt.Errorf("Modbus 异常响应，异常码: 0x%02X", frame[2])
	}

	byteCount := int(frame[2])
	data := frame[3 : len(frame)-2]
	expected := cfg.RegCount * 2
	if byteCount != expected || len(data) != expected {
		return nil, fmt.Errorf("响应数据长度不匹配：期望 %d 字节，实际 %d 字节", expected, len(data))
	}

	frameInfo, err := DecodeRTUFrame(frame)
	if err != nil {
		return nil, err
	}

	return &RTUReadResult{
		RequestHex:  formatHexBytes(req),
		ResponseHex: formatHexBytes(frame),
		DataHex:     formatHexBytes(data),
		DataLength:  len(data),
		Frame:       frameInfo,
		Decoded:     frameInfo.Decoded,
	}, nil
}

// StartScan 启动从站地址扫描。立即返回，扫描进度通过事件推送：
// modbus:scan:progress / modbus:scan:found / modbus:scan:done
func (s *ModbusService) StartScan(cfg ScanConfig) error {
	if cfg.TimeoutMs <= 0 {
		cfg.TimeoutMs = 300
	}
	if cfg.TimeoutMs < 30 {
		cfg.TimeoutMs = 30
	}
	if cfg.TimeoutMs > 5000 {
		cfg.TimeoutMs = 5000
	}
	if cfg.FrameGapMs <= 0 {
		cfg.FrameGapMs = 50
	}
	if cfg.FrameGapMs > 2000 {
		cfg.FrameGapMs = 2000
	}
	if cfg.RetryCount < 0 {
		cfg.RetryCount = 0
	}
	if cfg.RetryCount > 5 {
		cfg.RetryCount = 5
	}

	if cfg.SlaveStart == 0 {
		cfg.SlaveStart = 1
	}
	if cfg.SlaveEnd == 0 {
		cfg.SlaveEnd = 247
	}
	if cfg.SlaveStart < 1 || cfg.SlaveStart > 247 || cfg.SlaveEnd < 1 || cfg.SlaveEnd > 247 {
		return fmt.Errorf("从站地址范围必须在 1 ~ 247 之间")
	}
	if cfg.SlaveStart > cfg.SlaveEnd {
		return fmt.Errorf("起始从站地址不能大于结束地址")
	}

	if !s.opMu.TryLock() {
		return fmt.Errorf("串口正在被其他操作占用，请先等待当前操作完成或停止扫描")
	}

	port, _, err := openSerialPort(cfg.PortName, cfg.BaudRate, cfg.DataBits, cfg.Parity, cfg.StopBits)
	if err != nil {
		s.opMu.Unlock()
		return err
	}

	ctx, cancel := context.WithCancel(context.Background())
	s.mu.Lock()
	s.scanning = true
	s.scanCancel = cancel
	s.mu.Unlock()

	go s.runScan(ctx, port, cfg)
	return nil
}

// StopScan 请求停止当前扫描，扫描协程会在当前请求超时或间隔结束后退出并发送 done 事件。
func (s *ModbusService) StopScan() error {
	s.mu.Lock()
	cancel := s.scanCancel
	scanning := s.scanning
	s.mu.Unlock()
	if scanning && cancel != nil {
		cancel()
	}
	return nil
}

// ServiceShutdown 在应用退出时停止扫描并释放资源。
func (s *ModbusService) ServiceShutdown() error {
	return s.StopScan()
}

func (s *ModbusService) runScan(ctx context.Context, port serial.Port, cfg ScanConfig) {
	defer func() {
		_ = port.Close()
		s.mu.Lock()
		s.scanning = false
		s.scanCancel = nil
		s.mu.Unlock()
		s.opMu.Unlock()
	}()

	startedAt := time.Now()
	total := cfg.SlaveEnd - cfg.SlaveStart + 1
	timeout := time.Duration(cfg.TimeoutMs) * time.Millisecond
	gap := time.Duration(cfg.FrameGapMs) * time.Millisecond

	found := make([]ScanFound, 0)
	scanned := 0
	stopped := false

	emitEvent("modbus:scan:progress", ScanProgress{
		Current:    0,
		Total:      total,
		Address:    cfg.SlaveStart,
		FoundCount: 0,
	})

	for addr := cfg.SlaveStart; addr <= cfg.SlaveEnd; addr++ {
		if ctx.Err() != nil {
			stopped = true
			break
		}

		slave := byte(addr)
		req := buildReadRequest(slave, 0x03, 0, 1)
		frame, err := exchangeRTU(port, req, slave, 0x03, timeout)

		if err == nil {
			confirmed := true
			for r := 0; r < cfg.RetryCount; r++ {
				if !sleepContext(ctx, gap) {
					confirmed = false
					break
				}
				if _, retryErr := exchangeRTU(port, req, slave, 0x03, timeout); retryErr != nil {
					confirmed = false
					break
				}
			}

			if confirmed && ctx.Err() == nil {
				item := ScanFound{
					Address:      addr,
					FunctionCode: int(frame[1]),
					ResponseHex:  formatHexBytes(frame),
					Exception:    frame[1]&0x80 != 0,
					Time:         time.Now().Format("15:04:05.000"),
				}
				if item.Exception {
					item.ExceptionCode = int(frame[2])
				} else if info, parseErr := DecodeRTUFrame(frame); parseErr == nil {
					item.DataHex = info.DataHex
					item.Decoded = info.Decoded
				}
				found = append(found, item)
				emitEvent("modbus:scan:found", item)
			}
		}

		scanned++
		emitEvent("modbus:scan:progress", ScanProgress{
			Current:    scanned,
			Total:      total,
			Address:    addr,
			FoundCount: len(found),
		})

		if ctx.Err() != nil {
			stopped = true
			break
		}
		if addr < cfg.SlaveEnd {
			if !sleepContext(ctx, gap) {
				stopped = true
				break
			}
		}
	}

	emitEvent("modbus:scan:done", ScanDone{
		Found:     found,
		Stopped:   stopped,
		ElapsedMs: time.Since(startedAt).Milliseconds(),
		Total:     total,
		Scanned:   scanned,
	})
}

// exchangeRTU 发送请求并读取完整响应帧（含 CRC 校验）。
// 正常响应与异常响应都会返回完整帧；通信失败/超时/CRC 错误返回 error。
func exchangeRTU(port serial.Port, req []byte, slave, funcCode byte, timeout time.Duration) ([]byte, error) {
	// 丢弃上次超时可能残留的字节；部分平台/驱动不支持该调用时忽略错误继续。
	_ = port.ResetInputBuffer()
	if _, err := port.Write(req); err != nil {
		return nil, fmt.Errorf("发送失败: %w", err)
	}

	deadline := time.Now().Add(timeout)

	head, err := readExact(port, 2, deadline, timeout)
	if err != nil {
		return nil, fmt.Errorf("接收响应超时（请检查串口参数、从站地址与接线）: %w", err)
	}
	if head[0] != slave {
		return nil, fmt.Errorf("响应从站地址不匹配: 期望 %d，实际 %d", slave, head[0])
	}

	switch {
	case head[1] == funcCode:
		bc, err := readExact(port, 1, deadline, timeout)
		if err != nil {
			return nil, fmt.Errorf("读取字节数字段失败: %w", err)
		}
		byteCount := int(bc[0])
		if byteCount == 0 || byteCount > 250 {
			return nil, fmt.Errorf("响应字节数字段异常: %d", byteCount)
		}
		rest, err := readExact(port, byteCount+2, deadline, timeout)
		if err != nil {
			return nil, fmt.Errorf("接收响应数据不完整: %w", err)
		}
		frame := make([]byte, 0, 3+len(rest))
		frame = append(frame, head[0], head[1], bc[0])
		frame = append(frame, rest...)
		if !CRCValid(frame) {
			return nil, fmt.Errorf("CRC 校验失败，数据可能受到干扰")
		}
		return frame, nil

	case head[1] == (funcCode | 0x80):
		rest, err := readExact(port, 3, deadline, timeout)
		if err != nil {
			return nil, fmt.Errorf("接收异常响应不完整: %w", err)
		}
		frame := make([]byte, 0, 5)
		frame = append(frame, head...)
		frame = append(frame, rest...)
		if !CRCValid(frame) {
			return nil, fmt.Errorf("CRC 校验失败，数据可能受到干扰")
		}
		return frame, nil

	default:
		return nil, fmt.Errorf("未知的功能码响应: 0x%02X", head[1])
	}
}

func sleepContext(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		return ctx.Err() == nil
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
