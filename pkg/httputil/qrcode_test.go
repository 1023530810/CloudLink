package httputil

import (
	"testing"

	"github.com/skip2/go-qrcode"
)

func TestDefaultQRCodeConfig(t *testing.T) {
	cfg := DefaultQRCodeConfig()
	if cfg.Size != 256 {
		t.Fatalf("Expected size 256, got %d", cfg.Size)
	}
	if cfg.Level != qrcode.Medium {
		t.Fatalf("Expected level Medium, got %v", cfg.Level)
	}
}

func TestGenerateQRCode(t *testing.T) {
	data, err := GenerateQRCode("https://example.com", nil)
	if err != nil {
		t.Fatalf("GenerateQRCode failed: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("Expected non-empty QR code data")
	}
	// PNG magic bytes
	if data[0] != 0x89 || data[1] != 0x50 {
		t.Fatal("Expected PNG format")
	}
}

func TestGenerateQRCodeDefault(t *testing.T) {
	data, err := GenerateQRCodeDefault("test content")
	if err != nil {
		t.Fatalf("GenerateQRCodeDefault failed: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("Expected non-empty data")
	}
}

func TestGenerateQRCodeWithSize(t *testing.T) {
	data, err := GenerateQRCodeWithSize("test", 128)
	if err != nil {
		t.Fatalf("GenerateQRCodeWithSize failed: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("Expected non-empty data")
	}
}

func TestGenerateQRCodeWithLevel(t *testing.T) {
	data, err := GenerateQRCodeWithLevel("test", qrcode.Highest)
	if err != nil {
		t.Fatalf("GenerateQRCodeWithLevel failed: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("Expected non-empty data")
	}
}

func TestGenerateQRCodeCustomConfig(t *testing.T) {
	cfg := &QRCodeConfig{
		Size:  512,
		Level: qrcode.Low,
	}
	data, err := GenerateQRCode("custom config test", cfg)
	if err != nil {
		t.Fatalf("GenerateQRCode with custom config failed: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("Expected non-empty data")
	}
}
