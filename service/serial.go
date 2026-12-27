package service

import (
	"fmt"
	"strings"
	"time"

	"go.bug.st/serial"
	"go.bug.st/serial/enumerator"
)

// SerialPortInfo 是返回给前端的串口信息。
type SerialPortInfo struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	IsUSB       bool   `json:"isUsb"`
	VID         string `json:"vid"`
	PID         string `json:"pid"`
}

// ListSerialPorts 枚举当前系统可用串口。
func (s *ModbusService) ListSerialPorts() ([]SerialPortInfo, error) {
	ports, err := enumerator.GetDetailedPortsList()
	if err != nil {
		return nil, fmt.Errorf("枚举串口失败: %w", err)
	}

	result := make([]SerialPortInfo, 0, len(ports))
	for _, p := range ports {
		desc := strings.TrimSpace(p.Product)
		if desc == "" {
			desc = strings.TrimSpace(p.Manufacturer)
		}
		if desc == "" && p.IsUSB && p.VID != "" && p.PID != "" {
			desc = fmt.Sprintf("USB VID:%s PID:%s", p.VID, p.PID)
		}

		result = append(result, SerialPortInfo{
			Name:        p.Name,
			Description: desc,
			IsUSB:       p.IsUSB,
			VID:         p.VID,
			PID:         p.PID,
		})
	}
	return result, nil
}

// openSerialPort 校验串口参数并打开串口。
func openSerialPort(portName string, baudRate, dataBits int, parity string, stopBits int) (serial.Port, string, error) {
	name := strings.TrimSpace(portName)
	if name == "" {
		return nil, "", fmt.Errorf("请选择或填写串口名称")
	}
	if baudRate <= 0 {
		return nil, "", fmt.Errorf("波特率必须大于 0")
	}
	if dataBits < 5 || dataBits > 8 {
		return nil, "", fmt.Errorf("数据位只能是 5、6、7 或 8")
	}

	parityMode, parityLabel, err := parseParity(parity)
	if err != nil {
		return nil, "", err
	}

	var stopMode serial.StopBits
	switch stopBits {
	case 1:
		stopMode = serial.OneStopBit
	case 2:
		stopMode = serial.TwoStopBits
	default:
		return nil, "", fmt.Errorf("停止位只能是 1 或 2")
	}

	port, err := serial.Open(name, &serial.Mode{
		BaudRate: baudRate,
		DataBits: dataBits,
		Parity:   parityMode,
		StopBits: stopMode,
	})
	if err != nil {
		return nil, "", fmt.Errorf("打开串口 %s 失败: %w", name, err)
	}
	return port, parityLabel, nil
}

func parseParity(parity string) (serial.Parity, string, error) {
	switch strings.ToUpper(strings.TrimSpace(parity)) {
	case "", "N":
		return serial.NoParity, "N", nil
	case "E":
		return serial.EvenParity, "E", nil
	case "O":
		return serial.OddParity, "O", nil
	default:
		return serial.NoParity, "", fmt.Errorf("校验位只能是 N(无)、E(偶) 或 O(奇)")
	}
}

// readExact 在 deadline 之前尽量读满 n 个字节。
// go.bug.st/serial 超时时 Read 可能返回 (0, nil)，因此循环中同时检查 deadline。
func readExact(port serial.Port, n int, deadline time.Time, maxTimeout time.Duration) ([]byte, error) {
	buf := make([]byte, n)
	total := 0

	for total < n {
		remain := time.Until(deadline)
		if remain <= 0 {
			if total > 0 {
				return nil, fmt.Errorf("读取超时，仅收到 %d/%d 字节", total, n)
			}
			return nil, fmt.Errorf("读取超时")
		}
		if remain > maxTimeout {
			remain = maxTimeout
		}
		if err := port.SetReadTimeout(remain); err != nil {
			return nil, fmt.Errorf("设置读超时失败: %w", err)
		}

		read, err := port.Read(buf[total:])
		if read > 0 {
			total += read
		}
		if err != nil {
			if total > 0 {
				return nil, fmt.Errorf("读取中断（已收到 %d/%d 字节）: %w", total, n, err)
			}
			return nil, err
		}
	}
	return buf, nil
}
