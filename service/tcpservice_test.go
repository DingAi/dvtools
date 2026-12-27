package service

import (
	"io"
	"net"
	"strconv"
	"testing"
	"time"
)

func freeTCPPort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve port: %v", err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()
	return port
}

func waitFor(t *testing.T, timeout time.Duration, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if condition() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("condition not met before timeout")
}

func TestTCPServiceLifecycle(t *testing.T) {
	port := freeTCPPort(t)
	svc := NewTCPService()

	status, err := svc.StartTCPServer(TCPServerConfig{Host: "127.0.0.1", Port: port})
	if err != nil {
		t.Fatalf("StartTCPServer() error = %v", err)
	}
	if !status.Running || status.ListenAddr == "" {
		t.Fatalf("unexpected status: %+v", status)
	}

	addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
	client, err := net.DialTimeout("tcp", addr, time.Second)
	if err != nil {
		t.Fatalf("dial server: %v", err)
	}
	defer client.Close()

	waitFor(t, time.Second, func() bool {
		return len(svc.GetServerState().Clients) == 1
	})
	state := svc.GetServerState()
	clientID := state.Clients[0].ID

	if _, err := client.Write([]byte{0x01, 0x03, 0x00, 0x00, 0x00, 0x01, 0x84, 0x0A}); err != nil {
		t.Fatalf("client write: %v", err)
	}

	waitFor(t, time.Second, func() bool {
		for _, entry := range svc.GetServerState().Logs {
			if entry.Direction == "in" && entry.Hex == "01 03 00 00 00 01 84 0A" {
				return true
			}
		}
		return false
	})

	if err := svc.SendToClient(clientID, "48 65 6C 6C 6F", true); err != nil {
		t.Fatalf("SendToClient() error = %v", err)
	}
	_ = client.SetReadDeadline(time.Now().Add(time.Second))
	reply := make([]byte, 5)
	if _, err := io.ReadFull(client, reply); err != nil {
		t.Fatalf("client read: %v", err)
	}
	if string(reply) != "Hello" {
		t.Fatalf("client received %q, want Hello", reply)
	}

	if err := svc.DisconnectClient(clientID); err != nil {
		t.Fatalf("DisconnectClient() error = %v", err)
	}
	waitFor(t, time.Second, func() bool {
		return len(svc.GetServerState().Clients) == 0
	})

	if err := svc.StopTCPServer(); err != nil {
		t.Fatalf("StopTCPServer() error = %v", err)
	}
	if svc.GetServerState().Status.Running {
		t.Fatal("server still running after stop")
	}
}
