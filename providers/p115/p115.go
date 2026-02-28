package p115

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

// P115 115 网盘 Provider
type P115 struct {
	client       *httputil.Client
	cookie       string
	appID        string
	accessToken  string
	refreshToken string
	tokenExpiry  time.Time
}

// 编译期接口检查
var (
	_ provider.Provider  = (*P115)(nil)
	_ provider.QRScanner = (*P115)(nil)
)

func init() {
	provider.Register("p115", &P115{
		client: httputil.NewClient(&httputil.ClientConfig{
			Timeout:      30 * time.Second,
			UserAgent:    p115UA,
			MaxRetries:   3,
			RetryBackoff: 1 * time.Second,
		}),
	})
}

// Meta 返回 provider 元数据
func (p *P115) Meta() provider.ProviderMeta {
	return provider.ProviderMeta{
		Name:        "p115",
		Type:        "cloud_storage",
		DisplayName: "115 网盘",
		Icon:        "https://115.com/favicon.ico",
		Description: "115 网盘，支持扫码登录、Cookie 和 Open API 认证",
		AuthMethods: []provider.AuthMethod{
			{
				Type:        "qrcode",
				Label:       "扫码登录",
				Description: "使用 115 网盘 App 扫码登录",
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
						Placeholder: "请输入 115 网盘 Cookie（格式：UID=...; CID=...; SEID=...; KID=...）",
						HelpText:    "从浏览器开发者工具中获取 115.com 的 Cookie",
					},
				},
			},
			{
				Type:        "apikey",
				Label:       "Open API",
				Description: "使用 115 开放平台 AppID 认证",
				Fields: []provider.FieldDef{
					{
						Name:        "app_id",
						Label:       "AppID",
						Type:        "text",
						Required:    true,
						Placeholder: "请输入 AppID",
						HelpText:    "115 开放平台申请的 AppID",
					},
					{
						Name:        "refresh_token",
						Label:       "RefreshToken",
						Type:        "textarea",
						Required:    true,
						Placeholder: "请输入 RefreshToken",
						HelpText:    "通过 Open API 授权获取的 refresh_token",
					},
				},
			},
		},
	}
}

// Auth 使用凭证进行认证
func (p *P115) Auth(ctx context.Context, credentials map[string]string) error {
	// 优先检查 cookie 认证
	if cookie, ok := credentials["cookie"]; ok && cookie != "" {
		p.cookie = cookie
		return p.TestConnection(ctx)
	}

	// Open API 认证
	appID, hasAppID := credentials["app_id"]
	rt, hasRT := credentials["refresh_token"]
	if hasAppID && appID != "" && hasRT && rt != "" {
		p.appID = appID
		p.refreshToken = rt
		return p.refreshOpenAPIToken(ctx)
	}

	return fmt.Errorf("缺少认证凭据：需要 cookie 或 app_id + refresh_token")
}

// TestConnection 测试连接
func (p *P115) TestConnection(ctx context.Context) error {
	if p.cookie == "" && p.accessToken == "" {
		return fmt.Errorf("未认证，请先登录")
	}

	var resp userInfoResponse
	if err := p.doGet(ctx, userInfoURL, &resp); err != nil {
		return fmt.Errorf("连接测试失败: %w", err)
	}

	if !resp.State {
		return fmt.Errorf("认证无效: [%d] %s", resp.Errno, resp.Error)
	}

	return nil
}

// CreateShare 创建分享链接
func (p *P115) CreateShare(ctx context.Context, req *provider.CreateShareRequest) (*provider.ShareResult, error) {
	if p.cookie == "" && p.accessToken == "" {
		return nil, fmt.Errorf("未认证，请先登录")
	}

	// 构建 form 表单参数
	form := url.Values{}
	form.Set("file_ids", strings.Join(req.FileIDs, ","))
	if req.Password != "" {
		form.Set("share_pwd", req.Password)
	}
	if req.ExpireDays > 0 {
		// 115 分享有效期：1=1天, 7=7天, 0=永久
		switch {
		case req.ExpireDays <= 1:
			form.Set("share_ex", "1")
		case req.ExpireDays <= 7:
			form.Set("share_ex", "7")
		default:
			form.Set("share_ex", "0")
		}
	} else {
		form.Set("share_ex", "0") // 永久
	}

	var shareResp shareCreateResponse
	if err := p.doPostForm(ctx, shareCreateURL, form, &shareResp); err != nil {
		return nil, fmt.Errorf("创建分享失败: %w", err)
	}

	if !shareResp.State || shareResp.Data == nil {
		return nil, fmt.Errorf("创建分享失败: [%d] %s", shareResp.Errno, shareResp.Error)
	}

	return &provider.ShareResult{
		ShareURL: shareResp.Data.ShareURL,
		SharePwd: shareResp.Data.ReceiveCode,
		ShareID:  shareResp.Data.ShareCode,
	}, nil
}

// GetQRCode 获取二维码
func (p *P115) GetQRCode(ctx context.Context) (*provider.QRCodeResult, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", qrCodeTokenURL, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}
	req.Header.Set("User-Agent", p115UA)

	resp, err := p.client.Do(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("获取二维码 token 失败: %w", err)
	}
	defer resp.Body.Close()

	var tokenResp qrTokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return nil, fmt.Errorf("解析二维码 token 响应失败: %w", err)
	}

	if tokenResp.State != 1 || tokenResp.Data == nil {
		return nil, fmt.Errorf("获取二维码 token 失败: code=%d, message=%s", tokenResp.Code, tokenResp.Message)
	}

	return &provider.QRCodeResult{
		QRData: tokenResp.Data.Qrcode,
		SessionData: map[string]string{
			"uid":  tokenResp.Data.UID,
			"time": fmt.Sprintf("%d", tokenResp.Data.Time),
			"sign": tokenResp.Data.Sign,
		},
	}, nil
}

// PollStatus 轮询扫码状态
func (p *P115) PollStatus(ctx context.Context, sessionData map[string]string) (*provider.QRPollResult, error) {
	uid := sessionData["uid"]
	if uid == "" {
		return &provider.QRPollResult{
			Status:  provider.QRStatusError,
			Message: "缺少 uid",
		}, nil
	}

	// 查询扫码状态
	statusURL := fmt.Sprintf("%s?uid=%s&time=%s&sign=%s", qrCodeStatusURL, uid, sessionData["time"], sessionData["sign"])
	req, err := http.NewRequestWithContext(ctx, "GET", statusURL, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}
	req.Header.Set("User-Agent", p115UA)

	resp, err := p.client.Do(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("轮询扫码状态失败: %w", err)
	}
	defer resp.Body.Close()

	var statusResp qrStatusResponse
	if err := json.NewDecoder(resp.Body).Decode(&statusResp); err != nil {
		return nil, fmt.Errorf("解析轮询响应失败: %w", err)
	}

	if statusResp.Data == nil {
		return &provider.QRPollResult{
			Status:  provider.QRStatusError,
			Message: fmt.Sprintf("轮询响应异常: code=%d", statusResp.Code),
		}, nil
	}

	switch statusResp.Data.Status {
	case 0:
		return &provider.QRPollResult{
			Status:  provider.QRStatusReady,
			Message: "等待扫码",
		}, nil

	case 1:
		return &provider.QRPollResult{
			Status:  provider.QRStatusScanning,
			Message: "已扫码，等待确认",
		}, nil

	case 2:
		// 已确认，调用登录接口获取 cookie
		cookie, err := p.qrCodeLogin(ctx, uid)
		if err != nil {
			return &provider.QRPollResult{
				Status:  provider.QRStatusError,
				Message: fmt.Sprintf("登录失败: %v", err),
			}, nil
		}
		return &provider.QRPollResult{
			Status: provider.QRStatusSuccess,
			Credentials: map[string]string{
				"cookie": cookie,
			},
			Message: "登录成功",
		}, nil

	case -1:
		return &provider.QRPollResult{
			Status:  provider.QRStatusExpired,
			Message: "用户取消登录",
		}, nil

	case -2:
		return &provider.QRPollResult{
			Status:  provider.QRStatusExpired,
			Message: "二维码已过期",
		}, nil

	default:
		return &provider.QRPollResult{
			Status:  provider.QRStatusError,
			Message: fmt.Sprintf("未知状态: %d", statusResp.Data.Status),
		}, nil
	}
}

// qrCodeLogin 扫码确认后调用登录接口获取 cookie
func (p *P115) qrCodeLogin(ctx context.Context, uid string) (string, error) {
	form := url.Values{}
	form.Set("account", uid)
	form.Set("app", "web")

	req, err := http.NewRequestWithContext(ctx, "POST", qrCodeLoginURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", fmt.Errorf("创建请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", p115UA)

	resp, err := p.client.Do(ctx, req)
	if err != nil {
		return "", fmt.Errorf("登录请求失败: %w", err)
	}
	defer resp.Body.Close()

	var loginResp qrLoginResponse
	if err := json.NewDecoder(resp.Body).Decode(&loginResp); err != nil {
		return "", fmt.Errorf("解析登录响应失败: %w", err)
	}

	if loginResp.State != 1 || loginResp.Data == nil {
		return "", fmt.Errorf("登录失败: code=%d, message=%s", loginResp.Code, loginResp.Message)
	}

	c := loginResp.Data.Cookie
	cookie := fmt.Sprintf("UID=%s; CID=%s; SEID=%s; KID=%s", c.UID, c.CID, c.SEID, c.KID)
	return cookie, nil
}

// refreshOpenAPIToken 使用 Open API 刷新 access_token
func (p *P115) refreshOpenAPIToken(ctx context.Context) error {
	form := url.Values{}
	form.Set("app_id", p.appID)
	form.Set("refresh_token", p.refreshToken)
	form.Set("grant_type", "refresh_token")

	req, err := http.NewRequestWithContext(ctx, "POST", openAPITokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return fmt.Errorf("创建请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", p115UA)

	resp, err := p.client.Do(ctx, req)
	if err != nil {
		return fmt.Errorf("刷新 token 失败: %w", err)
	}
	defer resp.Body.Close()

	var tokenResp openAPITokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return fmt.Errorf("解析 token 响应失败: %w", err)
	}

	if tokenResp.Error != "" {
		return fmt.Errorf("刷新 token 失败: %s - %s", tokenResp.Error, tokenResp.ErrorDesc)
	}

	p.accessToken = tokenResp.AccessToken
	if tokenResp.RefreshToken != "" {
		p.refreshToken = tokenResp.RefreshToken
	}
	if tokenResp.ExpiresIn > 0 {
		p.tokenExpiry = time.Now().Add(time.Duration(tokenResp.ExpiresIn) * time.Second)
	}

	return nil
}

// doGet 发送带认证的 GET 请求
func (p *P115) doGet(ctx context.Context, apiURL string, result interface{}) error {
	req, err := http.NewRequestWithContext(ctx, "GET", apiURL, nil)
	if err != nil {
		return fmt.Errorf("创建请求失败: %w", err)
	}

	p.setAuthHeaders(req)

	resp, err := p.client.Do(ctx, req)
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

// doPostForm 发送带认证的 POST form 请求
func (p *P115) doPostForm(ctx context.Context, apiURL string, form url.Values, result interface{}) error {
	req, err := http.NewRequestWithContext(ctx, "POST", apiURL, strings.NewReader(form.Encode()))
	if err != nil {
		return fmt.Errorf("创建请求失败: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	p.setAuthHeaders(req)

	resp, err := p.client.Do(ctx, req)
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

// setAuthHeaders 设置认证请求头
func (p *P115) setAuthHeaders(req *http.Request) {
	req.Header.Set("User-Agent", p115UA)
	if p.cookie != "" {
		req.Header.Set("Cookie", p.cookie)
	} else if p.accessToken != "" {
		req.Header.Set("Authorization", "Bearer "+p.accessToken)
	}
}
