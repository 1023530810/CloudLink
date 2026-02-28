package lanzou

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/OpenListTeam/CloudLink/internal/provider"
	"github.com/OpenListTeam/CloudLink/pkg/httputil"
)

// Lanzou 蓝奏云 Provider
type Lanzou struct {
	client      *httputil.Client
	ylogin      string
	phpdiskInfo string
}

// 编译期接口检查
var _ provider.Provider = (*Lanzou)(nil)

func init() {
	provider.Register("lanzou", &Lanzou{
		client: httputil.NewClient(&httputil.ClientConfig{
			Timeout:      30 * time.Second,
			UserAgent:    "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36",
			MaxRetries:   3,
			RetryBackoff: 1 * time.Second,
		}),
	})
}

// Meta 返回 provider 元数据
func (l *Lanzou) Meta() provider.ProviderMeta {
	return provider.ProviderMeta{
		Name:        "lanzou",
		Type:        "cloud_storage",
		DisplayName: "蓝奏云",
		Icon:        "https://www.lanzou.com/favicon.ico",
		Description: "蓝奏云网盘，支持 Cookie 认证，上传即分享",
		AuthMethods: []provider.AuthMethod{
			{
				Type:        "cookie",
				Label:       "Cookie 登录",
				Description: "使用浏览器获取的 ylogin 和 phpdisk_info 登录",
				Fields: []provider.FieldDef{
					{
						Name:        "ylogin",
						Label:       "ylogin",
						Type:        "text",
						Required:    true,
						Placeholder: "请输入 ylogin",
						HelpText:    "从浏览器 Cookie 中获取 ylogin 值",
					},
					{
						Name:        "phpdisk_info",
						Label:       "phpdisk_info",
						Type:        "textarea",
						Required:    true,
						Placeholder: "请输入 phpdisk_info",
						HelpText:    "从浏览器 Cookie 中获取 phpdisk_info 值",
					},
				},
			},
		},
	}
}

// Auth 使用凭证进行认证
func (l *Lanzou) Auth(ctx context.Context, credentials map[string]string) error {
	ylogin, ok := credentials["ylogin"]
	if !ok || ylogin == "" {
		return fmt.Errorf("缺少 ylogin")
	}
	phpdiskInfo, ok := credentials["phpdisk_info"]
	if !ok || phpdiskInfo == "" {
		return fmt.Errorf("缺少 phpdisk_info")
	}

	l.ylogin = ylogin
	l.phpdiskInfo = phpdiskInfo
	return nil
}

// TestConnection 测试连接
func (l *Lanzou) TestConnection(ctx context.Context) error {
	// 通过访问文件列表接口验证登录状态
	form := url.Values{}
	form.Set("task", "5")      // task=5 获取文件夹列表
	form.Set("folder_id", "0") // 根目录

	httpReq, err := http.NewRequestWithContext(ctx, "POST", fileListURL, nil)
	if err != nil {
		return fmt.Errorf("创建请求失败: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	l.setCommonHeaders(httpReq)
	httpReq.Body = io.NopCloser(
		io.Reader(
			&readerFromString{s: form.Encode()},
		),
	)

	resp, err := l.client.Do(ctx, httpReq)
	if err != nil {
		return fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}

	var result userInfoResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("解析响应失败: %w", err)
	}

	if result.Zt != 1 {
		return fmt.Errorf("登录状态无效: %s", result.Inf)
	}

	return nil
}

// CreateShare 获取文件分享信息
// 蓝奏云上传即分享，此方法获取已有的分享链接
func (l *Lanzou) CreateShare(ctx context.Context, req *provider.CreateShareRequest) (*provider.ShareResult, error) {
	if len(req.FileIDs) == 0 {
		return nil, fmt.Errorf("文件 ID 列表不能为空")
	}

	fileID := req.FileIDs[0] // 蓝奏云单文件分享

	// 获取文件分享信息（task=22）
	shareInfo, err := l.getFileShareInfo(ctx, fileID)
	if err != nil {
		return nil, fmt.Errorf("获取分享信息失败: %w", err)
	}

	// 如果需要设置密码
	if req.Password != "" {
		pwd := req.Password
		if len(pwd) > 6 {
			pwd = pwd[:6] // 蓝奏云密码最多 6 位
		}
		if err := l.setSharePassword(ctx, fileID, pwd); err != nil {
			return nil, fmt.Errorf("设置分享密码失败: %w", err)
		}
	}

	// 构建分享链接
	shareURL := fmt.Sprintf("%s/%s", shareInfo.IsNewd, shareInfo.FName)

	return &provider.ShareResult{
		ShareURL: shareURL,
		SharePwd: req.Password,
		ShareID:  fileID,
	}, nil
}

// getFileShareInfo 获取文件分享信息
func (l *Lanzou) getFileShareInfo(ctx context.Context, fileID string) (*fileShareDetail, error) {
	form := url.Values{}
	form.Set("task", "22")
	form.Set("file_id", fileID)

	body, err := l.doPost(ctx, fileListURL, form)
	if err != nil {
		return nil, err
	}

	var resp fileShareResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if resp.Zt != 1 {
		return nil, fmt.Errorf("获取分享信息失败: %s", resp.Inf)
	}

	if resp.Info == nil {
		return nil, fmt.Errorf("分享信息为空")
	}

	return resp.Info, nil
}

// setSharePassword 设置分享密码
func (l *Lanzou) setSharePassword(ctx context.Context, fileID string, password string) error {
	form := url.Values{}
	form.Set("task", "23")
	form.Set("file_id", fileID)
	form.Set("shows", "1")
	form.Set("shownames", password)

	body, err := l.doPost(ctx, fileListURL, form)
	if err != nil {
		return err
	}

	var resp setPasswordResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return fmt.Errorf("解析响应失败: %w", err)
	}

	if resp.Zt != 1 {
		return fmt.Errorf("设置密码失败: %s", resp.Inf)
	}

	return nil
}

// doPost 发送 POST 请求并返回响应体
func (l *Lanzou) doPost(ctx context.Context, apiURL string, form url.Values) ([]byte, error) {
	httpReq, err := http.NewRequestWithContext(ctx, "POST", apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	l.setCommonHeaders(httpReq)
	httpReq.Body = io.NopCloser(
		io.Reader(
			&readerFromString{s: form.Encode()},
		),
	)

	resp, err := l.client.Do(ctx, httpReq)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}

	return io.ReadAll(resp.Body)
}

// setCommonHeaders 设置通用请求头（含 Cookie 认证）
func (l *Lanzou) setCommonHeaders(req *http.Request) {
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	req.Header.Set("Cookie", fmt.Sprintf("ylogin=%s; phpdisk_info=%s", l.ylogin, l.phpdiskInfo))
	req.Header.Set("Referer", "https://pc.woozooo.com/mydisk.php")
}

// readerFromString 简单的字符串 Reader
type readerFromString struct {
	s string
	i int
}

func (r *readerFromString) Read(p []byte) (n int, err error) {
	if r.i >= len(r.s) {
		return 0, io.EOF
	}
	n = copy(p, r.s[r.i:])
	r.i += n
	return
}
