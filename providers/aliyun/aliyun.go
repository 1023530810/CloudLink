package aliyun

import (
	"context"
	"encoding/base64"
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

// Aliyun 阿里云盘 Provider
type Aliyun struct {
	client       *httputil.Client
	accessToken  string
	refreshToken string
	driveID      string
	tokenExpiry  time.Time
}

// 编译期接口检查
var (
	_ provider.Provider  = (*Aliyun)(nil)
	_ provider.QRScanner = (*Aliyun)(nil)
)

func init() {
	provider.Register("aliyun", &Aliyun{
		client: httputil.NewClient(&httputil.ClientConfig{
			Timeout:      30 * time.Second,
			UserAgent:    "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36",
			MaxRetries:   3,
			RetryBackoff: 1 * time.Second,
		}),
	})
}

// Meta 返回 provider 元数据
func (a *Aliyun) Meta() provider.ProviderMeta {
	return provider.ProviderMeta{
		Name:        "aliyun",
		Type:        "cloud_storage",
		DisplayName: "阿里云盘",
		Icon:        "https://img.alicdn.com/imgextra/i1/O1CN01BnnJov1VyR6018ovl_!!6000000002722-2-tps-64-64.png",
		Description: "阿里云盘，支持扫码登录和 RefreshToken 认证",
		AuthMethods: []provider.AuthMethod{
			{
				Type:        "qrcode",
				Label:       "扫码登录",
				Description: "使用阿里云盘 App 扫码登录",
				Fields:      []provider.FieldDef{},
			},
			{
				Type:        "refresh_token",
				Label:       "RefreshToken",
				Description: "使用浏览器获取的 RefreshToken 登录",
				Fields: []provider.FieldDef{
					{
						Name:        "refresh_token",
						Label:       "RefreshToken",
						Type:        "textarea",
						Required:    true,
						Placeholder: "请输入 RefreshToken",
						HelpText:    "从浏览器开发者工具中获取阿里云盘的 refresh_token",
					},
				},
			},
		},
	}
}

// Auth 使用凭证进行认证
func (a *Aliyun) Auth(ctx context.Context, credentials map[string]string) error {
	rt, ok := credentials["refresh_token"]
	if !ok || rt == "" {
		return fmt.Errorf("缺少 refresh_token")
	}

	a.refreshToken = rt
	return a.refreshAccessToken(ctx)
}

// TestConnection 测试连接
func (a *Aliyun) TestConnection(ctx context.Context) error {
	if err := a.ensureToken(ctx); err != nil {
		return fmt.Errorf("认证失败: %w", err)
	}

	// 获取用户信息验证连接
	_, err := a.getUserInfo(ctx)
	return err
}

// CreateShare 创建分享链接
func (a *Aliyun) CreateShare(ctx context.Context, req *provider.CreateShareRequest) (*provider.ShareResult, error) {
	if err := a.ensureToken(ctx); err != nil {
		return nil, fmt.Errorf("认证失败: %w", err)
	}

	if a.driveID == "" {
		// 获取 drive_id
		info, err := a.getUserInfo(ctx)
		if err != nil {
			return nil, fmt.Errorf("获取用户信息失败: %w", err)
		}
		a.driveID = info.DefaultDriveID
	}

	// 构建分享请求
	shareReq := createShareRequest{
		DriveID:         a.driveID,
		FileIDList:      req.FileIDs,
		DisablePreview:  req.DisablePreview,
		DisableSave:     req.DisableSave,
		DisableDownload: req.DisableDownload,
	}

	if req.Description != "" {
		shareReq.Description = req.Description
	}
	if req.Password != "" {
		shareReq.SharePwd = req.Password
	}
	if req.ExpireDays > 0 {
		shareReq.Expiration = time.Now().AddDate(0, 0, req.ExpireDays).Format(time.RFC3339)
	}

	var shareResp createShareResponse
	if err := a.doAPIRequest(ctx, createShareURL, shareReq, &shareResp); err != nil {
		return nil, fmt.Errorf("创建分享失败: %w", err)
	}

	if shareResp.Code != "" {
		return nil, fmt.Errorf("创建分享失败: [%s] %s", shareResp.Code, shareResp.Message)
	}

	return &provider.ShareResult{
		ShareURL:   shareResp.ShareURL,
		SharePwd:   shareResp.SharePwd,
		ShareID:    shareResp.ShareID,
		Expiration: parseExpiration(shareResp.Expiration),
		Expired:    shareResp.Expired,
	}, nil
}

// GetQRCode 获取二维码
func (a *Aliyun) GetQRCode(ctx context.Context) (*provider.QRCodeResult, error) {
	resp, err := a.client.Get(ctx, qrGenerateURL)
	if err != nil {
		return nil, fmt.Errorf("获取二维码失败: %w", err)
	}
	defer resp.Body.Close()

	var qrResp qrGenerateResponse
	if err := json.NewDecoder(resp.Body).Decode(&qrResp); err != nil {
		return nil, fmt.Errorf("解析二维码响应失败: %w", err)
	}

	if qrResp.HasError || qrResp.Content.Data.CodeContent == "" {
		return nil, fmt.Errorf("获取二维码失败: resultCode=%d", qrResp.Content.Data.ResultCode)
	}

	return &provider.QRCodeResult{
		QRData: qrResp.Content.Data.CodeContent,
		SessionData: map[string]string{
			"t":  qrResp.Content.Data.T,
			"ck": qrResp.Content.Data.Ck,
		},
	}, nil
}

// PollStatus 轮询扫码状态
func (a *Aliyun) PollStatus(ctx context.Context, sessionData map[string]string) (*provider.QRPollResult, error) {
	t := sessionData["t"]
	ck := sessionData["ck"]

	// 构建 form 表单数据
	form := url.Values{}
	form.Set("t", t)
	form.Set("ck", ck)
	form.Set("appName", "aliyun_drive")
	form.Set("fromSite", "52")

	resp, err := a.client.Post(ctx, qrQueryURL, "application/x-www-form-urlencoded", strings.NewReader(form.Encode()))
	if err != nil {
		return nil, fmt.Errorf("轮询扫码状态失败: %w", err)
	}
	defer resp.Body.Close()

	var qrResp qrQueryResponse
	if err := json.NewDecoder(resp.Body).Decode(&qrResp); err != nil {
		return nil, fmt.Errorf("解析轮询响应失败: %w", err)
	}

	status := qrResp.Content.Data.QRCodeStatus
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
		// 解析 BizExt 获取 token
		credentials, err := a.parseBizExt(qrResp.Content.Data.BizExt)
		if err != nil {
			return &provider.QRPollResult{
				Status:  provider.QRStatusError,
				Message: fmt.Sprintf("解析登录数据失败: %v", err),
			}, nil
		}
		return &provider.QRPollResult{
			Status:      provider.QRStatusSuccess,
			Credentials: credentials,
			Message:     "登录成功",
		}, nil

	case "EXPIRED":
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

// parseBizExt 解析扫码成功后的 BizExt 数据
func (a *Aliyun) parseBizExt(bizExtB64 string) (map[string]string, error) {
	decoded, err := base64.StdEncoding.DecodeString(bizExtB64)
	if err != nil {
		return nil, fmt.Errorf("base64 解码失败: %w", err)
	}

	var data bizExtData
	if err := json.Unmarshal(decoded, &data); err != nil {
		return nil, fmt.Errorf("JSON 解析失败: %w", err)
	}

	if data.PdsLoginResult.RefreshToken == "" {
		return nil, fmt.Errorf("未获取到 refresh_token")
	}

	return map[string]string{
		"refresh_token": data.PdsLoginResult.RefreshToken,
	}, nil
}

// refreshAccessToken 使用 RefreshToken 获取 AccessToken
func (a *Aliyun) refreshAccessToken(ctx context.Context) error {
	reqBody := tokenRequest{
		GrantType:    "refresh_token",
		RefreshToken: a.refreshToken,
	}

	var tokenResp tokenResponse
	if err := a.client.PostJSONWithResult(ctx, tokenURL, reqBody, &tokenResp); err != nil {
		return fmt.Errorf("刷新 token 失败: %w", err)
	}

	if tokenResp.Code != "" {
		return fmt.Errorf("刷新 token 失败: [%s] %s", tokenResp.Code, tokenResp.Message)
	}

	a.accessToken = tokenResp.AccessToken
	if tokenResp.RefreshToken != "" {
		a.refreshToken = tokenResp.RefreshToken
	}
	if tokenResp.DefaultDriveID != "" {
		a.driveID = tokenResp.DefaultDriveID
	}
	a.tokenExpiry = time.Now().Add(time.Duration(tokenResp.ExpiresIn) * time.Second)

	return nil
}

// ensureToken 确保 AccessToken 有效
func (a *Aliyun) ensureToken(ctx context.Context) error {
	if a.accessToken == "" || time.Now().After(a.tokenExpiry.Add(-5*time.Minute)) {
		return a.refreshAccessToken(ctx)
	}
	return nil
}

// getUserInfo 获取用户信息
func (a *Aliyun) getUserInfo(ctx context.Context) (*userInfoResponse, error) {
	var info userInfoResponse
	if err := a.doAPIRequest(ctx, userInfoURL, struct{}{}, &info); err != nil {
		return nil, err
	}
	if info.Code != "" {
		return nil, fmt.Errorf("[%s] %s", info.Code, info.Message)
	}
	if info.DefaultDriveID != "" {
		a.driveID = info.DefaultDriveID
	}
	return &info, nil
}

// doAPIRequest 发送带认证的 API 请求
func (a *Aliyun) doAPIRequest(ctx context.Context, apiURL string, body interface{}, result interface{}) error {
	jsonData, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("序列化请求失败: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", apiURL, strings.NewReader(string(jsonData)))
	if err != nil {
		return fmt.Errorf("创建请求失败: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+a.accessToken)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")

	resp, err := a.client.Do(ctx, req)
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
