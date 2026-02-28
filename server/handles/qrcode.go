package handles

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"log"
	"sync"
	"time"

	"github.com/OpenListTeam/CloudLink/internal/provider"
	"github.com/OpenListTeam/CloudLink/pkg/httputil"
	"github.com/OpenListTeam/CloudLink/server/common"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const (
	qrCodeExpireTime = 5 * time.Minute // 二维码过期时间
	pollInterval     = 2 * time.Second // 轮询间隔
)

// qrSession 扫码会话
type qrSession struct {
	ID           string
	ProviderType string
	Scanner      provider.QRScanner
	SessionData  map[string]string
	CreatedAt    time.Time
	Events       chan sseEvent
	Done         chan struct{}
}

// sseEvent SSE 事件
type sseEvent struct {
	Event string      `json:"event"`
	Data  interface{} `json:"data"`
}

// qrSessionManager 扫码会话管理器
type qrSessionManager struct {
	mu       sync.RWMutex
	sessions map[string]*qrSession
}

var sessionMgr = &qrSessionManager{
	sessions: make(map[string]*qrSession),
}

func (m *qrSessionManager) get(id string) (*qrSession, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	s, ok := m.sessions[id]
	return s, ok
}

func (m *qrSessionManager) set(s *qrSession) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sessions[s.ID] = s
}

func (m *qrSessionManager) delete(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.sessions, id)
}

// startQRReq 发起扫码登录请求
type startQRReq struct {
	ProviderType string `json:"provider_type" binding:"required"`
}

// StartQRLogin 发起扫码登录
// @Summary 发起扫码登录
// @Description 发起扫码登录请求，返回二维码图片和会话 ID
// @Tags 扫码登录
// @Accept json
// @Produce json
// @Param request body startQRReq true "扫码登录请求"
// @Success 200 {object} map[string]interface{} "成功返回二维码和会话 ID"
// @Failure 400 {object} map[string]interface{} "请求参数错误"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Security ApiKeyAuth
// @Router /api/v1/accounts/qr/start [post]
func StartQRLogin(c *gin.Context) {
	var req startQRReq
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ErrorStrResp(c, 400, "请求参数错误: "+err.Error())
		return
	}

	// 获取 provider
	p, err := provider.Get(req.ProviderType)
	if err != nil {
		common.ErrorStrResp(c, 400, "不支持的 provider 类型: "+req.ProviderType)
		return
	}

	// 检查 provider 是否支持扫码登录
	scanner, ok := p.(provider.QRScanner)
	if !ok {
		common.ErrorStrResp(c, 400, "该 provider 不支持扫码登录")
		return
	}

	// 获取二维码
	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()

	qrResult, err := scanner.GetQRCode(ctx)
	if err != nil {
		common.ErrorStrResp(c, 500, "获取二维码失败: "+err.Error())
		return
	}

	// 生成二维码图片
	qrPNG, err := httputil.GenerateQRCodeDefault(qrResult.QRData)
	if err != nil {
		common.ErrorStrResp(c, 500, "生成二维码图片失败: "+err.Error())
		return
	}
	qrBase64 := base64.StdEncoding.EncodeToString(qrPNG)

	// 创建会话
	sessionID := uuid.New().String()
	session := &qrSession{
		ID:           sessionID,
		ProviderType: req.ProviderType,
		Scanner:      scanner,
		SessionData:  qrResult.SessionData,
		CreatedAt:    time.Now(),
		Events:       make(chan sseEvent, 16),
		Done:         make(chan struct{}),
	}
	sessionMgr.set(session)

	// 发送初始 qr_ready 事件
	session.Events <- sseEvent{
		Event: "qr_ready",
		Data: map[string]string{
			"qr_image": "data:image/png;base64," + qrBase64,
			"qr_data":  qrResult.QRData,
		},
	}

	// 启动后台轮询 goroutine
	go pollQRStatus(session)

	common.SuccessResp(c, gin.H{
		"session_id": sessionID,
	})
}

// pollQRStatus 后台轮询扫码状态
func pollQRStatus(session *qrSession) {
	defer func() {
		close(session.Done)
		// 延迟清理会话，给 SSE 客户端时间读取最终事件
		time.AfterFunc(30*time.Second, func() {
			sessionMgr.delete(session.ID)
		})
	}()

	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	expireTimer := time.NewTimer(qrCodeExpireTime)
	defer expireTimer.Stop()

	for {
		select {
		case <-expireTimer.C:
			session.Events <- sseEvent{
				Event: "expired",
				Data:  map[string]string{"message": "二维码已过期，请重新发起扫码"},
			}
			return

		case <-ticker.C:
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			result, err := session.Scanner.PollStatus(ctx, session.SessionData)
			cancel()

			if err != nil {
				log.Printf("[QR] poll error for session %s: %v", session.ID, err)
				session.Events <- sseEvent{
					Event: "error",
					Data:  map[string]string{"message": "轮询状态失败"},
				}
				return
			}

			switch result.Status {
			case provider.QRStatusScanning:
				session.Events <- sseEvent{
					Event: "scanning",
					Data:  map[string]string{"message": "已扫码，等待确认"},
				}

			case provider.QRStatusConfirmed:
				session.Events <- sseEvent{
					Event: "confirmed",
					Data:  map[string]string{"message": "已确认，正在登录"},
				}

			case provider.QRStatusSuccess:
				session.Events <- sseEvent{
					Event: "success",
					Data: map[string]interface{}{
						"message":     "登录成功",
						"credentials": result.Credentials,
					},
				}
				return

			case provider.QRStatusExpired:
				session.Events <- sseEvent{
					Event: "expired",
					Data:  map[string]string{"message": "二维码已过期，请重新发起扫码"},
				}
				return

			case provider.QRStatusError:
				session.Events <- sseEvent{
					Event: "error",
					Data:  map[string]string{"message": result.Message},
				}
				return

			case provider.QRStatusReady:
				// 仍在等待扫码，不推送事件
			}
		}
	}
}

// QRLoginStatus SSE 端点，推送扫码状态
// @Summary 轮询扫码状态
// @Description 通过 SSE 流实时推送扫码登录状态更新
// @Tags 扫码登录
// @Produce text/event-stream
// @Param session_id path string true "会话 ID"
// @Success 200 {string} string "SSE 事件流"
// @Failure 404 {string} string "会话不存在或已过期"
// @Security ApiKeyAuth
// @Router /api/v1/accounts/qr/status/{session_id} [get]
func QRLoginStatus(c *gin.Context) {
	sessionID := c.Param("session_id")

	session, ok := sessionMgr.get(sessionID)
	if !ok {
		// 以 SSE 格式返回错误，方便客户端统一处理
		c.Writer.Header().Set("Content-Type", "text/event-stream")
		c.Writer.Header().Set("Cache-Control", "no-cache")
		c.Writer.Header().Set("Connection", "keep-alive")
		c.Writer.Flush()
		fmt.Fprintf(c.Writer, "event: error\ndata: {\"message\":\"会话不存在或已过期\"}\n\n")
		c.Writer.Flush()
		return
	}

	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.Header().Set("X-Accel-Buffering", "no")
	c.Writer.Flush()

	c.Stream(func(w io.Writer) bool {
		select {
		case event, ok := <-session.Events:
			if !ok {
				return false
			}
			c.SSEvent(event.Event, event.Data)
			// 终止事件：success, expired, error
			if event.Event == "success" || event.Event == "expired" || event.Event == "error" {
				return false
			}
			return true

		case <-session.Done:
			return false

		case <-c.Request.Context().Done():
			return false
		}
	})
}
