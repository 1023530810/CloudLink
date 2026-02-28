package provider

import "context"

// QRStatus 扫码状态
type QRStatus string

const (
	QRStatusReady     QRStatus = "qr_ready"  // 二维码已生成，等待扫码
	QRStatusScanning  QRStatus = "scanning"  // 用户已扫码，等待确认
	QRStatusConfirmed QRStatus = "confirmed" // 用户已确认
	QRStatusSuccess   QRStatus = "success"   // 登录成功
	QRStatusExpired   QRStatus = "expired"   // 二维码已过期
	QRStatusError     QRStatus = "error"     // 发生错误
)

// QRCodeResult 获取二维码的结果
type QRCodeResult struct {
	// QRData 二维码内容（URL），用于生成二维码图片
	QRData string
	// SessionData provider 内部使用的会话数据（如 token、sid 等）
	// 将在 PollStatus 中传回
	SessionData map[string]string
}

// QRPollResult 轮询扫码状态的结果
type QRPollResult struct {
	// Status 当前扫码状态
	Status QRStatus
	// Credentials 登录成功后的凭据（仅 Status == QRStatusSuccess 时有值）
	Credentials map[string]string
	// Message 附加消息（如错误信息）
	Message string
}

// QRScanner 扫码登录接口，供支持扫码的 provider 实现
type QRScanner interface {
	// GetQRCode 获取二维码数据
	// 返回二维码内容 URL 和 provider 内部会话数据
	GetQRCode(ctx context.Context) (*QRCodeResult, error)

	// PollStatus 轮询扫码状态
	// sessionData 是 GetQRCode 返回的 SessionData
	PollStatus(ctx context.Context, sessionData map[string]string) (*QRPollResult, error)
}
