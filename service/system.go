package service

import (
	"os"
	"runtime"
)

type SystemService struct{}

func NewSystemService() *SystemService {
	return &SystemService{}
}

// GetOSInfo 返回给前端的系统环境信息（基础版）
func (s *SystemService) GetOSInfo() map[string]string {
	return map[string]string{
		"os":       runtime.GOOS,   // "windows", "darwin", "linux"
		"arch":     runtime.GOARCH, // "amd64", "arm64"
		"hostname": getHostname(),  // 计算机名称
	}
}

func getHostname() string {
	name, err := os.Hostname()
	if err != nil {
		return "unknown"
	}
	return name
}
