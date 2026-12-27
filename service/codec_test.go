package service

import (
	"encoding/hex"
	"math"
	"testing"
)

func TestCRC16Modbus(t *testing.T) {
	req := []byte{0x01, 0x03, 0x00, 0x00, 0x00, 0x01}
	got := CRC16Modbus(req)
	want := []byte{0x84, 0x0A}
	if got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("CRC16Modbus() = % X, want % X", got, want)
	}

	frame := append(append([]byte{}, req...), got...)
	if !CRCValid(frame) {
		t.Fatal("CRCValid() = false, want true")
	}
	frame[0] = 0x02
	if CRCValid(frame) {
		t.Fatal("CRCValid() = true for corrupted frame, want false")
	}
}

func TestParseHexAndDecode(t *testing.T) {
	svc := &CodecService{}
	result, err := svc.ParseHex("41 19 9F F8 00 00 00 00 40 C3 2B 80 00 00")
	if err != nil {
		t.Fatalf("ParseHex() error = %v", err)
	}
	if result.ByteLength != 14 {
		t.Fatalf("ByteLength = %d, want 14", result.ByteLength)
	}
	if len(result.Registers) != 7 {
		t.Fatalf("len(Registers) = %d, want 7", len(result.Registers))
	}
	if result.Registers[0].BE != 0x4119 || result.Registers[0].LE != 0x1941 {
		t.Fatalf("Register[0] = %+v", result.Registers[0])
	}
	if len(result.Words32) != 6 {
		t.Fatalf("len(Words32) = %d, want 6", len(result.Words32))
	}
	first := result.Words32[0]
	if first.ABCD != 0x41199FF8 {
		t.Fatalf("ABCD = %#x, want 0x41199FF8", first.ABCD)
	}
	wantFloat := math.Float32frombits(0x41199FF8)
	if first.ABCDFloat != formatFloat32(wantFloat) {
		t.Fatalf("ABCDFloat = %s, want %s", first.ABCDFloat, formatFloat32(wantFloat))
	}
	if len(result.Words64) != 4 {
		t.Fatalf("len(Words64) = %d, want 4", len(result.Words64))
	}
}

func TestParseHexAcceptsPrefixAndSeparators(t *testing.T) {
	data, err := parseHexString("0x41, 0x19\n9f:f8")
	if err != nil {
		t.Fatalf("parseHexString() error = %v", err)
	}
	if got := hex.EncodeToString(data); got != "41199ff8" {
		t.Fatalf("decoded = %s, want 41199ff8", got)
	}

	if _, err := parseHexString("0x4"); err == nil {
		t.Fatal("expected error for odd-length hex input")
	}
	if _, err := parseHexString("zz"); err == nil {
		t.Fatal("expected error for non-hex input")
	}
}

func buildRTUResponseFrame(address, funcCode byte, payload []byte) []byte {
	frame := []byte{address, funcCode, byte(len(payload))}
	frame = append(frame, payload...)
	return append(frame, CRC16Modbus(frame)...)
}

func TestDecodeRTUFrame(t *testing.T) {
	data := []byte{
		0x41, 0x19, 0x9F, 0xF8, 0x00, 0x00, 0x00, 0x00,
		0x40, 0xC3, 0x2B, 0x80, 0x00, 0x00,
	}
	frame := buildRTUResponseFrame(1, 0x03, data)

	info, err := DecodeRTUFrame(frame)
	if err != nil {
		t.Fatalf("DecodeRTUFrame() error = %v", err)
	}
	if info.Address != 1 || info.FuncCode != 3 {
		t.Fatalf("Address/FuncCode = %d/%d, want 1/3", info.Address, info.FuncCode)
	}
	if info.IsException || !info.CRCValid {
		t.Fatalf("IsException/CRCValid = %v/%v, want false/true", info.IsException, info.CRCValid)
	}
	if info.ByteCount != len(data) || info.DataLength != len(data) {
		t.Fatalf("ByteCount/DataLength = %d/%d, want %d", info.ByteCount, info.DataLength, len(data))
	}
	if info.DataHex != "41 19 9F F8 00 00 00 00 40 C3 2B 80 00 00" {
		t.Fatalf("DataHex = %q", info.DataHex)
	}
	if info.CRCHex != "31 26" {
		t.Fatalf("CRCHex = %q, want 31 26", info.CRCHex)
	}
	if info.Decoded == nil || len(info.Decoded.Registers) != 7 || len(info.Decoded.Words32) != 6 || len(info.Decoded.Words64) != 4 {
		t.Fatalf("Decoded = %+v", info.Decoded)
	}

	// 完整返回帧的 HEX 解析入口与直接解析字节结果一致。
	svc := &CodecService{}
	parsed, err := svc.ParseFrameHex(formatHexBytes(frame))
	if err != nil {
		t.Fatalf("ParseFrameHex() error = %v", err)
	}
	if parsed.RawHex != info.RawHex || parsed.DataHex != info.DataHex || parsed.CRCHex != info.CRCHex {
		t.Fatalf("ParseFrameHex() = %+v, want %+v", parsed, info)
	}
}

func TestDecodeRTUFrameException(t *testing.T) {
	frame := []byte{0x01, 0x83, 0x02}
	frame = append(frame, CRC16Modbus(frame)...)

	info, err := DecodeRTUFrame(frame)
	if err != nil {
		t.Fatalf("DecodeRTUFrame() error = %v", err)
	}
	if !info.IsException || info.ExceptionCode != 2 || !info.CRCValid {
		t.Fatalf("info = %+v, want exception code 2 with valid CRC", info)
	}
	if info.Decoded != nil || info.DataHex != "" {
		t.Fatalf("exception frame decoded data = %+v / %q, want empty", info.Decoded, info.DataHex)
	}
}

func TestDecodeRTUFrameRejectsInvalidFrames(t *testing.T) {
	valid := buildRTUResponseFrame(1, 0x03, []byte{0x00, 0x01})

	badCRC := append([]byte{}, valid...)
	badCRC[len(badCRC)-1] ^= 0xFF
	if _, err := DecodeRTUFrame(badCRC); err == nil {
		t.Fatal("expected CRC error for corrupted frame")
	}

	if _, err := DecodeRTUFrame(valid[:len(valid)-1]); err == nil {
		t.Fatal("expected length error for truncated frame")
	}

	if _, err := DecodeRTUFrame([]byte{0x01, 0x06, 0x00, 0x00, 0x00, 0x01}); err == nil {
		t.Fatal("expected unsupported function code error")
	}

	if _, err := DecodeRTUFrame([]byte{0x01, 0x03}); err == nil {
		t.Fatal("expected too-short frame error")
	}
}

func TestFloatSpecialValuesDoNotBreakJSON(t *testing.T) {
	// 0x7FC00000 为 NaN，0x7F800000 为 +Inf
	nanResult := DecodeBytes([]byte{0x7F, 0xC0, 0x00, 0x00})
	if nanResult.Words32[0].ABCDFloat != "NaN" {
		t.Fatalf("ABCDFloat = %s, want NaN", nanResult.Words32[0].ABCDFloat)
	}
	infResult := DecodeBytes([]byte{0x7F, 0x80, 0x00, 0x00})
	if infResult.Words32[0].ABCDFloat != "+Inf" {
		t.Fatalf("ABCDFloat = %s, want +Inf", infResult.Words32[0].ABCDFloat)
	}
}
