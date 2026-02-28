package quark

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/OpenListTeam/CloudLink/internal/provider"
	"github.com/OpenListTeam/CloudLink/pkg/httputil"
)

// Quark 夸克网盘 Provider
type Quark struct {
	client *httputil.Client
	cookie string
}

// 编译期接口检查
var (
	_ provider.Provider  = (*Quark)(nil)
	_ provider.QRScanner = (*Quark)(nil)
)

func init() {
	provider.Register("quark", &Quark{
		client: httputil.NewClient(&httputil.ClientConfig{
			Timeout:      30 * time.Second,
			UserAgent:    quarkUA,
			MaxRetries:   3,
			RetryBackoff: 1 * time.Second,
		}),
	})
}

// Meta 返回 provider 元数据
func (q *Quark) Meta() provider.ProviderMeta {
	return provider.ProviderMeta{
		Name:        "quark",
		Type:        "cloud_storage",
		DisplayName: "夸克网盘",
		Icon:        "https://pan.quark.cn/favicon.ico",
		Description: "夸克网盘，支持扫码登录和 Cookie 认证",
		AuthMethods: []provider.AuthMethod{
			{
				Type:        "qrcode",
				Label:       "扫码登录",
				Description: "使用夸克网盘 App 扫码登录",
				Fields:      []provider.FieldDef{},
			},
			{
				Type:        "cookie",
				Label:       "Cookie",
				Description: "使用浏览器获取的 Cookie 登录",
				Fields: []provider.FieldDef{
					{
						Name:        "cookie",
						Label:       "Cookie",
						Type:        "textarea",
						Required:    true,
						Placeholder: "请输入夸克网盘 Cookie",
						HelpText:    "从浏览器开发者工具中获取 pan.quark.cn 的 Cookie",
					},
				},
			},
		},
	}
}

// Auth 使用凭证进行认证
func (q *Quark) Auth(ctx context.Context, credentials map[string]string) error {
	cookie, ok := credentials["cookie"]
	if !ok || cookie == "" {
		return fmt.Errorf("缺少 cookie")
	}

	q.cookie = cookie
	return q.TestConnection(ctx)
}

// TestConnection 测试连接
func (q *Quark) TestConnection(ctx context.Context) error {
	if q.cookie == "" {
		return fmt.Errorf("未认证，请先登录")
	}

	var resp configResponse
	if err := q.doAPIGet(ctx, configURL, nil, &resp); err != nil {
		return fmt.Errorf("连接测试失败: %w", err)
	}

	if resp.Code != 0 && resp.Status >= 400 {
		return fmt.Errorf("认证无效: [%d] %s", resp.Code, resp.Message)
	}

	return nil
}

// CreateShare 创建分享链接
func (q *Quark) CreateShare(ctx context.Context, req *provider.CreateShareRequest) (*provider.ShareResult, error) {
	if q.cookie == "" {
		return nil, fmt.Errorf("未认证，请先登录")
	}

	// 计算过期类型
	expiredType := 4 // 默认永久
	if req.ExpireDays > 0 {
		switch {
		case req.ExpireDays <= 1:
			expiredType = 1 // 1天
		case req.ExpireDays <= 7:
			expiredType = 2 // 7天
		case req.ExpireDays <= 30:
			expiredType = 3 // 30天
		default:
			expiredType = 4 // 永久
		}
	}

	shareReq := shareCreateRequest{
		FidList:     req.FileIDs,
		Title:       req.Description,
		Passcode:    req.Password,
		ExpiredType: expiredType,
		URLType:     1,
	}

	var shareResp shareCreateResponse
	if err := q.doAPIPost(ctx, shareCreateURL, shareReq, &shareResp); err != nil {
		return nil, fmt.Errorf("创建分享失败: %w", err)
	}

	if shareResp.Code != 0 {
		return nil, fmt.Errorf("创建分享失败: [%d] %s", shareResp.Code, shareResp.Message)
	}

	return &provider.ShareResult{
		ShareURL: shareResp.Data.ShareURL,
		SharePwd: shareResp.Data.Passcode,
		ShareID:  shareResp.Data.ShareID,
	}, nil
}

// GetQRCode 获取二维码
func (q *Quark) GetQRCode(ctx context.Context) (*provider.QRCodeResult, error) {
	// 请求获取 QR token
	params := url.Values{}
	params.Set("client_id", clientID)
	params.Set("v", apiVer)

	reqURL := qrTokenURL + "?" + params.Encode()

	req, err := http.NewRequestWithContext(ctx, "GET", reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}
	req.Header.Set("User-Agent", quarkUA)

	resp, err := q.client.Do(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("获取二维码 token 失败: %w", err)
	}
	defer resp.Body.Close()

	var tokenResp qrTokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return nil, fmt.Errorf("解析二维码 token 响应失败: %w", err)
	}

	if tokenResp.Status != 2000000 || tokenResp.Data == nil {
		return nil, fmt.Errorf("获取二维码 token 失败: status=%d, message=%s", tokenResp.Status, tokenResp.Message)
	}

	token := tokenResp.Data.Members.Token
	if token == "" {
		return nil, fmt.Errorf("获取二维码 token 为空")
	}

	// 二维码内容 URL：用户扫描此 URL 完成登录
	qrData := fmt.Sprintf("https://su.quark.cn/4_eMHBJ?token=%s&client_id=%s&ssb=weblogin&uc_param_str=&uc_biz_str=S%%3Acustom%%7CC%%3Atitlebar_fix", token, clientID)

	return &provider.QRCodeResult{
		QRData: qrData,
		SessionData: map[string]string{
			"token": token,
		},
	}, nil
}

// PollStatus 轮询扫码状态
func (q *Quark) PollStatus(ctx context.Context, sessionData map[string]string) (*provider.QRPollResult, error) {
	token := sessionData["token"]
	if token == "" {
		return &provider.QRPollResult{
			Status:  provider.QRStatusError,
			Message: "缺少 token",
		}, nil
	}

	params := url.Values{}
	params.Set("client_id", clientID)
	params.Set("v", apiVer)
	params.Set("token", token)

	reqURL := qrQueryURL + "?" + params.Encode()

	req, err := http.NewRequestWithContext(ctx, "GET", reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}
	req.Header.Set("User-Agent", quarkUA)

	resp, err := q.client.Do(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("轮询扫码状态失败: %w", err)
	}
	defer resp.Body.Close()

	// 提取 Set-Cookie 中的关键 cookie
	cookies := resp.Cookies()

	var queryResp qrQueryResponse
	if err := json.NewDecoder(resp.Body).Decode(&queryResp); err != nil {
		return nil, fmt.Errorf("解析轮询响应失败: %w", err)
	}

	if queryResp.Data == nil {
		return &provider.QRPollResult{
			Status:  provider.QRStatusError,
			Message: fmt.Sprintf("轮询响应异常: status=%d", queryResp.Status),
		}, nil
	}

	status := queryResp.Data.Members.Status
	switch status {
	case "NEW":
		return &provider.QRPollResult{
			Status:  provider.QRStatusReady,
			Message: "等待扫码",
		}, nil

	case "SCANED":
		return &provider.QRPollResult{
			Status:  provider.QRStatusScanning,
			Message: "已扫码，等待确认",
		}, nil

	case "CONFIRMED":
		// 扫码成功，从响应 cookie 和 service_ticket 构建认证凭据
		cookieStr := extractCookies(cookies)
		return &provider.QRPollResult{
			Status: provider.QRStatusSuccess,
			Credentials: map[string]string{
				"cookie": cookieStr,
			},
			Message: "登录成功",
		}, nil

	case "EXPIRED", "CANCELED":
		return &provider.QRPollResult{
			Status:  provider.QRStatusExpired,
			Message: "二维码已过期",
		}, nil

	default:
		return &provider.QRPollResult{
			Status:  provider.QRStatusError,
			Message: fmt.Sprintf("未知状态: %s", status),
		}, nil
	}
}

// doAPIGet 发送带 Cookie 的 GET 请求
func (q *Quark) doAPIGet(ctx context.Context, apiURL string, params map[string]string, result interface{}) error {
	u, err := url.Parse(apiURL)
	if err != nil {
		return fmt.Errorf("解析 URL 失败: %w", err)
	}

	query := u.Query()
	query.Set("pr", "ucpro")
	query.Set("fr", "pc")
	for k, v := range params {
		query.Set(k, v)
	}
	u.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(ctx, "GET", u.String(), nil)
	if err != nil {
		return fmt.Errorf("创建请求失败: %w", err)
	}

	req.Header.Set("Cookie", q.cookie)
	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("Referer", quarkReferer)
	req.Header.Set("User-Agent", quarkUA)

	resp, err := q.client.Do(ctx, req)
	if err != nil {
		return fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}

	return json.NewDecoder(resp.Body).Decode(result)
}

// doAPIPost 发送带 Cookie 的 POST JSON 请求
func (q *Quark) doAPIPost(ctx context.Context, apiURL string, body interface{}, result interface{}) error {
	u, err := url.Parse(apiURL)
	if err != nil {
		return fmt.Errorf("解析 URL 失败: %w", err)
	}

	query := u.Query()
	query.Set("pr", "ucpro")
	query.Set("fr", "pc")
	u.RawQuery = query.Encode()

	jsonData, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("序列化请求失败: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", u.String(), strings.NewReader(string(jsonData)))
	if err != nil {
		return fmt.Errorf("创建请求失败: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Cookie", q.cookie)
	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("Referer", quarkReferer)
	req.Header.Set("User-Agent", quarkUA)

	resp, err := q.client.Do(ctx, req)
	if err != nil {
		return fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(respBody))
	}

	return json.NewDecoder(resp.Body).Decode(result)
}

// extractCookies 从 http.Cookie 切片提取 cookie 字符串
func extractCookies(cookies []*http.Cookie) string {
	parts := make([]string, 0, len(cookies))
	for _, c := range cookies {
		parts = append(parts, c.Name+"="+c.Value)
	}
	return strings.Join(parts, "; ")
}
