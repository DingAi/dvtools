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
