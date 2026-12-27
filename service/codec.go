package service

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"
)

// CodecService 提供十六进制数据与寄存器/浮点数值之间的解析能力。
// 对应脚本: modbus-data-handle.go
type CodecService struct{}

func NewCodecService() *CodecService {
	return &CodecService{}
}

// Register16 是一个 16 位寄存器在大小端下的两种解释。
type Register16 struct {
	Index int    `json:"index"`
	Hex   string `json:"hex"`
	BE    uint16 `json:"be"`
	LE    uint16 `json:"le"`
}

// Word32 是从某个起始寄存器开始、按 4 种字节序解释的 32 位数据。
// 浮点数以字符串返回，避免 NaN / Inf 导致 JSON 序列化失败。
type Word32 struct {
	StartRegister int    `json:"startRegister"`
	Hex           string `json:"hex"`
	ABCD          uint32 `json:"abcd"`
	DCBA          uint32 `json:"dcba"`
	CDAB          uint32 `json:"cdab"`
	BADC          uint32 `json:"badc"`
	ABCDFloat     string `json:"abcdFloat"`
	DCBAFloat     string `json:"dcbaFloat"`
	CDABFloat     string `json:"cdabFloat"`
	BADCFloat     string `json:"badcFloat"`
}

// Word64 是从某个起始寄存器开始、按大端/小端解释的 64 位数据。
// 64 位整数以十进制字符串返回，避免 JS Number 精度丢失。
type Word64 struct {
	StartRegister int    `json:"startRegister"`
	Hex           string `json:"hex"`
	ABCDEFGH      string `json:"abcdefgh"`
	HGFEDCBA      string `json:"hgfedcba"`
	ABCDEFGHFloat string `json:"abcdefghFloat"`
	HGFEDCBAFloat string `json:"hgfedcbaFloat"`
}

// DecodeResult 是对一段字节流的完整解析结果。
type DecodeResult struct {
	RawHex       string       `json:"rawHex"`
	ByteLength   int          `json:"byteLength"`
	Registers    []Register16 `json:"registers"`
	Words32      []Word32     `json:"words32"`
	Words64      []Word64     `json:"words64"`
	TrailingByte string       `json:"trailingByte,omitempty"`
}

// ParseHex 清理并解析用户输入的十六进制字符串，然后交给 DecodeBytes。
func (s *CodecService) ParseHex(input string) (*DecodeResult, error) {
	data, err := parseHexString(input)
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("请输入十六进制数据")
	}
	return DecodeBytes(data), nil
}

// DecodeBytes 复刻 modbus-data-handle.go 的三段解析逻辑：
// 16 位寄存器逐个解析、32 位滑动窗口、64 位滑动窗口。
func DecodeBytes(data []byte) *DecodeResult {
	result := &DecodeResult{
		RawHex:     formatHexBytes(data),
		ByteLength: len(data),
		Registers:  make([]Register16, 0, len(data)/2),
		Words32:    make([]Word32, 0),
		Words64:    make([]Word64, 0),
	}

	if len(data)%2 == 1 {
		result.TrailingByte = fmt.Sprintf("%02X", data[len(data)-1])
	}

	// 第一部分：16 位寄存器独立解析。
	for i := 0; i+1 < len(data); i += 2 {
		reg := data[i : i+2]
		result.Registers = append(result.Registers, Register16{
			Index: i / 2,
			Hex:   formatHexBytes(reg),
			BE:    binary.BigEndian.Uint16(reg),
			LE:    binary.LittleEndian.Uint16(reg),
		})
	}

	// 第二部分：32 位滑动窗口（步进 1 个寄存器）。
	for i := 0; i+3 < len(data); i += 2 {
		b4 := data[i : i+4]

		abcd := binary.BigEndian.Uint32(b4)
		dcba := binary.LittleEndian.Uint32(b4)
		cdab := binary.BigEndian.Uint32([]byte{b4[2], b4[3], b4[0], b4[1]})
		badc := binary.BigEndian.Uint32([]byte{b4[1], b4[0], b4[3], b4[2]})

		result.Words32 = append(result.Words32, Word32{
			StartRegister: i / 2,
			Hex:           formatHexBytes(b4),
			ABCD:          abcd,
			DCBA:          dcba,
			CDAB:          cdab,
			BADC:          badc,
			ABCDFloat:     formatFloat32(math.Float32frombits(abcd)),
			DCBAFloat:     formatFloat32(math.Float32frombits(dcba)),
			CDABFloat:     formatFloat32(math.Float32frombits(cdab)),
			BADCFloat:     formatFloat32(math.Float32frombits(badc)),
		})
	}

	// 第三部分：64 位滑动窗口（步进 1 个寄存器）。
	for i := 0; i+7 < len(data); i += 2 {
		b8 := data[i : i+8]

		be := binary.BigEndian.Uint64(b8)
		le := binary.LittleEndian.Uint64(b8)

		result.Words64 = append(result.Words64, Word64{
			StartRegister: i / 2,
			Hex:           formatHexBytes(b8),
			ABCDEFGH:      strconv.FormatUint(be, 10),
			HGFEDCBA:      strconv.FormatUint(le, 10),
			ABCDEFGHFloat: formatFloat64(math.Float64frombits(be)),
			HGFEDCBAFloat: formatFloat64(math.Float64frombits(le)),
		})
	}

	return result
}

// parseHexString 去除空白、常见分隔符与 0x 前缀后解码为字节。
func parseHexString(input string) ([]byte, error) {
	cleaned := strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || r == ',' || r == ';' || r == '-' || r == ':' {
			return -1
		}
		return r
	}, input)
	cleaned = strings.ReplaceAll(cleaned, "0x", "")
	cleaned = strings.ReplaceAll(cleaned, "0X", "")

	if cleaned == "" {
		return nil, fmt.Errorf("十六进制数据为空")
	}

	data, err := hex.DecodeString(cleaned)
	if err != nil {
		return nil, fmt.Errorf("HEX 解析失败（请检查是否包含非十六进制字符或长度为奇数）: %w", err)
	}
	return data, nil
}

// formatHexBytes 输出与 Go 的 "% X" 一致的格式，例如 "41 19 9F F8"。
func formatHexBytes(data []byte) string {
	if len(data) == 0 {
		return ""
	}
	const digits = "0123456789ABCDEF"
	buf := make([]byte, 0, len(data)*3-1)
	for i, b := range data {
		if i > 0 {
			buf = append(buf, ' ')
		}
		buf = append(buf, digits[b>>4], digits[b&0x0F])
	}
	return string(buf)
}

func formatFloat32(v float32) string {
	f := float64(v)
	switch {
	case math.IsNaN(f):
		return "NaN"
	case math.IsInf(f, 1):
		return "+Inf"
	case math.IsInf(f, -1):
		return "-Inf"
	default:
		return strconv.FormatFloat(f, 'f', 6, 32)
	}
}

func formatFloat64(v float64) string {
	switch {
	case math.IsNaN(v):
		return "NaN"
	case math.IsInf(v, 1):
		return "+Inf"
	case math.IsInf(v, -1):
		return "-Inf"
	default:
		return strconv.FormatFloat(v, 'f', 6, 64)
	}
}
