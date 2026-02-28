package httputil

import (
	"bytes"
	"image/png"

	"github.com/skip2/go-qrcode"
)

// QRCodeConfig QR 码配置
type QRCodeConfig struct {
	Size     int // 像素大小，默认 256
	Level    qrcode.RecoveryLevel
	MinLevel bool
}

// DefaultQRCodeConfig 默认 QR 码配置
func DefaultQRCodeConfig() *QRCodeConfig {
	return &QRCodeConfig{
		Size:  256,
		Level: qrcode.Medium,
	}
}

// GenerateQRCode 生成 QR 码图片（PNG 格式）
func GenerateQRCode(content string, cfg *QRCodeConfig) ([]byte, error) {
	if cfg == nil {
		cfg = DefaultQRCodeConfig()
	}

	qr, err := qrcode.New(content, cfg.Level)
	if err != nil {
		return nil, err
	}

	qr.DisableBorder = false

	// 生成 PNG 图片
	img := qr.Image(cfg.Size)

	// 编码为 PNG
	buf := new(bytes.Buffer)
	err = png.Encode(buf, img)
	if err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// GenerateQRCodeDefault 使用默认配置生成 QR 码
func GenerateQRCodeDefault(content string) ([]byte, error) {
	return GenerateQRCode(content, DefaultQRCodeConfig())
}

// GenerateQRCodeWithSize 生成指定大小的 QR 码
func GenerateQRCodeWithSize(content string, size int) ([]byte, error) {
	cfg := DefaultQRCodeConfig()
	cfg.Size = size
	return GenerateQRCode(content, cfg)
}

// GenerateQRCodeWithLevel 生成指定纠错级别的 QR 码
func GenerateQRCodeWithLevel(content string, level qrcode.RecoveryLevel) ([]byte, error) {
	cfg := DefaultQRCodeConfig()
	cfg.Level = level
	return GenerateQRCode(content, cfg)
}
