package pan123

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/OpenListTeam/CloudLink/internal/provider"
	"github.com/OpenListTeam/CloudLink/pkg/httputil"
)

// Pan123 123 云盘 Provider
type Pan123 struct {
	client       *httputil.Client
	clientID     string
	clientSecret string
	accessToken  string
	tokenExpiry  time.Time
}

// 编译期接口检查
var _ provider.Provider = (*Pan123)(nil)

func init() {
	provider.Register("pan123", &Pan123{
		client: httputil.NewClient(&httputil.ClientConfig{
			Timeout:      30 * time.Second,
			UserAgent:    "CloudLink/1.0",
			MaxRetries:   3,
			RetryBackoff: 1 * time.Second,
		}),
	})
}

// Meta 返回 provider 元数据
func (p *Pan123) Meta() provider.ProviderMeta {
	return provider.ProviderMeta{
		Name:        "pan123",
		Type:        "cloud_storage",
		DisplayName: "123 云盘",
		Icon:        "https://statics.123957.com/static/favicon.ico",
		Description: "123 云盘，支持官方 OpenAPI Key 认证",
		AuthMethods: []provider.AuthMethod{
			{
				Type:        "apikey",
				Label:       "API Key",
				Description: "使用 123 云盘开放平台的 CLIENT_ID 和 CLIENT_SECRET 认证",
				Fields: []provider.FieldDef{
					{
						Name:        "client_id",
						Label:       "Client ID",
						Type:        "text",
						Required:    true,
						Placeholder: "请输入 Client ID",
						HelpText:    "从 https://www.123pan.com/developer 获取",
					},
					{
						Name:        "client_secret",
						Label:       "Client Secret",
						Type:        "password",
						Required:    true,
						Placeholder: "请输入 Client Secret",
						HelpText:    "从 https://www.123pan.com/developer 获取",
					},
				},
			},
		},
	}
}

// Auth 使用凭证进行认证
func (p *Pan123) Auth(ctx context.Context, credentials map[string]string) error {
	clientID, ok := credentials["client_id"]
	if !ok || clientID == "" {
		return fmt.Errorf("缺少 client_id")
	}
	clientSecret, ok := credentials["client_secret"]
	if !ok || clientSecret == "" {
		return fmt.Errorf("缺少 client_secret")
	}

	p.clientID = clientID
	p.clientSecret = clientSecret
	return p.refreshAccessToken(ctx)
}

// TestConnection 测试连接
func (p *Pan123) TestConnection(ctx context.Context) error {
	if err := p.ensureToken(ctx); err != nil {
		return fmt.Errorf("认证失败: %w", err)
	}

	_, err := p.getUserInfo(ctx)
	return err
}

// CreateShare 创建分享链接
func (p *Pan123) CreateShare(ctx context.Context, req *provider.CreateShareRequest) (*provider.ShareResult, error) {
	if err := p.ensureToken(ctx); err != nil {
		return nil, fmt.Errorf("认证失败: %w", err)
	}

	// 将字符串文件 ID 转为 int64
	fileIDs := make([]int64, 0, len(req.FileIDs))
	for _, id := range req.FileIDs {
		fid, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("无效的文件 ID %q: %w", id, err)
		}
		fileIDs = append(fileIDs, fid)
	}

	// 计算过期时间（天数）
	// 123 云盘 expiration: 1=1天, 7=7天, 0=永久
	expiration := 0
	if req.ExpireDays > 0 {
		expiration = req.ExpireDays
	}

	shareReq := createShareRequest{
		ShareName:  "CloudLink Share",
		FileIDList: fileIDs,
		Expiration: expiration,
	}
	if req.Password != "" {
		shareReq.SharePwd = req.Password
	}

	var shareResp createShareResponse
	if err := p.doAPIRequest(ctx, http.MethodPost, createShareURL, shareReq, &shareResp); err != nil {
		return nil, fmt.Errorf("创建分享失败: %w", err)
	}

	if shareResp.Code != 0 {
		return nil, fmt.Errorf("创建分享失败: [%d] %s", shareResp.Code, shareResp.Message)
	}

	// 构建分享链接
	shareURL := fmt.Sprintf("https://www.123pan.com/s/%s", shareResp.Data.ShareKey)

	var expirationTime time.Time
	if req.ExpireDays > 0 {
		expirationTime = time.Now().AddDate(0, 0, req.ExpireDays)
	}

	return &provider.ShareResult{
		ShareURL:   shareURL,
		SharePwd:   req.Password,
		ShareID:    strconv.FormatInt(shareResp.Data.ShareID, 10),
		Expiration: expirationTime,
	}, nil
}

// refreshAccessToken 刷新 AccessToken
func (p *Pan123) refreshAccessToken(ctx context.Context) error {
	tokenReq := accessTokenRequest{
		ClientID:     p.clientID,
		ClientSecret: p.clientSecret,
	}

	var tokenResp accessTokenResponse
	if err := p.doAPIRequest(ctx, http.MethodPost, accessTokenURL, tokenReq, &tokenResp); err != nil {
		return fmt.Errorf("获取 AccessToken 失败: %w", err)
	}

	if tokenResp.Code != 0 {
		return fmt.Errorf("获取 AccessToken 失败: [%d] %s", tokenResp.Code, tokenResp.Message)
	}

	p.accessToken = tokenResp.Data.AccessToken
	p.tokenExpiry = parseExpiration(tokenResp.Data.ExpiredAt)
	return nil
}

// ensureToken 确保 token 有效（过期前 5 分钟自动刷新）
func (p *Pan123) ensureToken(ctx context.Context) error {
	if p.accessToken == "" || time.Now().After(p.tokenExpiry.Add(-5*time.Minute)) {
		return p.refreshAccessToken(ctx)
	}
	return nil
}

// getUserInfo 获取用户信息
func (p *Pan123) getUserInfo(ctx context.Context) (*userInfoResponse, error) {
	var info userInfoResponse
	if err := p.doAPIRequest(ctx, http.MethodGet, userInfoURL, nil, &info); err != nil {
		return nil, fmt.Errorf("获取用户信息失败: %w", err)
	}

	if info.Code != 0 {
		return nil, fmt.Errorf("获取用户信息失败: [%d] %s", info.Code, info.Message)
	}

	return &info, nil
}

// doAPIRequest 发送 API 请求
func (p *Pan123) doAPIRequest(ctx context.Context, method, apiURL string, body interface{}, result interface{}) error {
	var reqBody io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("序列化请求失败: %w", err)
		}
		reqBody = strings.NewReader(string(jsonData))
	}

	req, err := http.NewRequestWithContext(ctx, method, apiURL, reqBody)
	if err != nil {
		return fmt.Errorf("创建请求失败: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if p.accessToken != "" {
		req.Header.Set("Authorization", "Bearer "+p.accessToken)
	}
	req.Header.Set("Platform", "open_platform")

	resp, err := p.client.Do(ctx, req)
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
