package baidu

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

// Baidu 百度网盘 Provider
type Baidu struct {
	client *httputil.Client
	bduss  string
	stoken string
}

// 编译期接口检查
var _ provider.Provider = (*Baidu)(nil)

func init() {
	provider.Register("baidu", &Baidu{
		client: httputil.NewClient(&httputil.ClientConfig{
			Timeout:      30 * time.Second,
			UserAgent:    "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36",
			MaxRetries:   3,
			RetryBackoff: 1 * time.Second,
		}),
	})
}

// Meta 返回 provider 元数据
func (b *Baidu) Meta() provider.ProviderMeta {
	return provider.ProviderMeta{
		Name:        "baidu",
		Type:        "cloud_storage",
		DisplayName: "百度网盘",
		Icon:        "https://nd-static.bdstatic.com/m-static/wp-brand/favicon.ico",
		Description: "百度网盘，支持 Cookie/BDUSS 认证，需要 STOKEN 才能使用分享功能",
		AuthMethods: []provider.AuthMethod{
			{
				Type:        "cookie",
				Label:       "Cookie/BDUSS",
				Description: "使用浏览器获取的 BDUSS 和 STOKEN 登录",
				Fields: []provider.FieldDef{
					{
						Name:        "bduss",
						Label:       "BDUSS",
						Type:        "textarea",
						Required:    true,
						Placeholder: "请输入 BDUSS",
						HelpText:    "从浏览器 Cookie 中获取 BDUSS 值",
					},
					{
						Name:        "stoken",
						Label:       "STOKEN",
						Type:        "textarea",
						Required:    true,
						Placeholder: "请输入 STOKEN",
						HelpText:    "从浏览器 Cookie 中获取 STOKEN 值，分享功能必需",
					},
				},
			},
		},
	}
}

// Auth 使用凭证进行认证
func (b *Baidu) Auth(ctx context.Context, credentials map[string]string) error {
	bduss, ok := credentials["bduss"]
	if !ok || bduss == "" {
		return fmt.Errorf("缺少 bduss")
	}
	stoken, ok := credentials["stoken"]
	if !ok || stoken == "" {
		return fmt.Errorf("缺少 stoken，分享功能需要 STOKEN")
	}

	b.bduss = bduss
	b.stoken = stoken
	return nil
}

// TestConnection 测试连接
func (b *Baidu) TestConnection(ctx context.Context) error {
	_, err := b.getUserInfo(ctx)
	return err
}

// CreateShare 创建分享链接
func (b *Baidu) CreateShare(ctx context.Context, req *provider.CreateShareRequest) (*provider.ShareResult, error) {
	if len(req.FileIDs) == 0 {
		return nil, fmt.Errorf("文件 ID 列表不能为空")
	}

	// 构建 fid_list JSON 数组
	fidList, err := json.Marshal(req.FileIDs)
	if err != nil {
		return nil, fmt.Errorf("序列化文件 ID 列表失败: %w", err)
	}

	period := parseExpireDays(req.ExpireDays)

	// 构建 form 表单参数
	form := url.Values{}
	form.Set("fid_list", string(fidList))
	form.Set("schannel", "0")
	form.Set("channel_list", "[]")
	form.Set("period", fmt.Sprintf("%d", period))

	if req.Password != "" {
		// 百度网盘分享密码为 4 位
		pwd := req.Password
		if len(pwd) > 4 {
			pwd = pwd[:4]
		}
		form.Set("pwd", pwd)
		form.Set("schannel", "4")
	}

	// 发送请求
	apiURL := createShareURL + "?channel=chunlei&clienttype=0&web=1"
	httpReq, err := http.NewRequestWithContext(ctx, "POST", apiURL, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	b.setCommonHeaders(httpReq)

	resp, err := b.client.Do(ctx, httpReq)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}

	var shareResp createShareResponse
	if err := json.NewDecoder(resp.Body).Decode(&shareResp); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if shareResp.Errno != 0 {
		return nil, fmt.Errorf("创建分享失败: errno=%d, %s", shareResp.Errno, shareResp.ErrMsg)
	}

	shareURL := shareResp.Link
	if shareResp.ShortURL != "" {
		shareURL = shareResp.ShortURL
	}

	return &provider.ShareResult{
		ShareURL:   shareURL,
		SharePwd:   req.Password,
		ShareID:    fmt.Sprintf("%d", shareResp.ShareID),
		Expiration: shareExpiration(period),
	}, nil
}

// getUserInfo 获取用户信息
func (b *Baidu) getUserInfo(ctx context.Context) (*userInfoResponse, error) {
	httpReq, err := http.NewRequestWithContext(ctx, "GET", userInfoURL, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	b.setCommonHeaders(httpReq)

	resp, err := b.client.Do(ctx, httpReq)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}

	var info userInfoResponse
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if info.Errno != 0 {
		return nil, fmt.Errorf("获取用户信息失败: errno=%d, %s", info.Errno, info.Errmsg)
	}

	return &info, nil
}

// setCommonHeaders 设置通用请求头（含 Cookie 认证）
func (b *Baidu) setCommonHeaders(req *http.Request) {
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	req.Header.Set("Cookie", fmt.Sprintf("BDUSS=%s; STOKEN=%s", b.bduss, b.stoken))
	req.Header.Set("Referer", "https://pan.baidu.com/disk/main")
}
