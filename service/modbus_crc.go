package service

// CRC16Modbus 计算 Modbus RTU 的 CRC16，返回低字节在前、高字节在后的 2 字节切片。
func CRC16Modbus(data []byte) []byte {
	var crc uint16 = 0xFFFF
	for _, b := range data {
		crc ^= uint16(b)
		for i := 0; i < 8; i++ {
			if crc&0x0001 != 0 {
				crc = (crc >> 1) ^ 0xA001
			} else {
				crc >>= 1
			}
		}
	}
	return []byte{byte(crc & 0xFF), byte(crc >> 8)}
}

// CRCValid 校验一帧 Modbus RTU 报文末尾的 CRC 是否正确。
func CRCValid(frame []byte) bool {
	if len(frame) < 4 {
		return false
	}
	want := CRC16Modbus(frame[:len(frame)-2])
	got := frame[len(frame)-2:]
	return want[0] == got[0] && want[1] == got[1]
}

// buildReadRequest 拼装读保持寄存器(0x03) / 读输入寄存器(0x04) 的请求帧。
func buildReadRequest(slaveID, funcCode byte, startAddr, regCount uint16) []byte {
	req := []byte{
		slaveID,
		funcCode,
		byte(startAddr >> 8), byte(startAddr & 0xFF),
		byte(regCount >> 8), byte(regCount & 0xFF),
	}
	return append(req, CRC16Modbus(req)...)
}
