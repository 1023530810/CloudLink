package tianyi

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/OpenListTeam/CloudLink/internal/provider"
	"github.com/OpenListTeam/CloudLink/pkg/httputil"
)

// Tianyi 天翼云盘 Provider
type Tianyi struct {
	client      *httputil.Client
	accessToken string
	sessionKey  string
	// Cookie 认证模式的 cookie 字符串
	cookie string
	// 认证模式：password 或 cookie
	authMode string
}

// 编译期接口检查
var _ provider.Provider = (*Tianyi)(nil)

func init() {
	provider.Register("tianyi", &Tianyi{
		client: httputil.NewClient(&httputil.ClientConfig{
			Timeout:      30 * time.Second,
			UserAgent:    "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36",
			MaxRetries:   3,
			RetryBackoff: 1 * time.Second,
		}),
	})
}

// Meta 返回 provider 元数据
func (t *Tianyi) Meta() provider.ProviderMeta {
	return provider.ProviderMeta{
		Name:        "tianyi",
		Type:        "cloud_storage",
		DisplayName: "天翼云盘",
		Icon:        "https://cloud.189.cn/favicon.ico",
		Description: "天翼云盘，支持帐号密码登录和 Cookie 认证",
		AuthMethods: []provider.AuthMethod{
			{
				Type:        "password",
				Label:       "帐号密码登录",
				Description: "使用天翼云盘帐号密码登录（内置 RSA 加密）",
				Fields: []provider.FieldDef{
					{
						Name:        "username",
						Label:       "帐号",
						Type:        "text",
						Required:    true,
						Placeholder: "请输入手机号/邮箱",
						HelpText:    "天翼云盘登录帐号（手机号或邮箱）",
					},
					{
						Name:        "password",
						Label:       "密码",
						Type:        "password",
						Required:    true,
						Placeholder: "请输入密码",
						HelpText:    "天翼云盘登录密码",
					},
				},
			},
			{
				Type:        "cookie",
				Label:       "Cookie 认证",
				Description: "使用浏览器获取的 Cookie 登录",
				Fields: []provider.FieldDef{
					{
						Name:        "cookie",
						Label:       "Cookie",
						Type:        "textarea",
						Required:    true,
						Placeholder: "请输入完整 Cookie",
						HelpText:    "从浏览器开发者工具中获取 cloud.189.cn 的 Cookie",
					},
				},
			},
		},
	}
}

// Auth 使用凭证进行认证
func (t *Tianyi) Auth(ctx context.Context, credentials map[string]string) error {
	// 优先检查 cookie 模式
	if cookie, ok := credentials["cookie"]; ok && cookie != "" {
		t.cookie = cookie
		t.authMode = "cookie"
		return nil
	}

	// 帐号密码模式
	username, ok := credentials["username"]
	if !ok || username == "" {
		return fmt.Errorf("缺少 username")
	}
	password, ok := credentials["password"]
	if !ok || password == "" {
		return fmt.Errorf("缺少 password")
	}

	t.authMode = "password"
	return t.loginByPassword(ctx, username, password)
}

// TestConnection 测试连接
func (t *Tianyi) TestConnection(ctx context.Context) error {
	_, err := t.getUserInfo(ctx)
	return err
}

// CreateShare 创建分享链接
func (t *Tianyi) CreateShare(ctx context.Context, req *provider.CreateShareRequest) (*provider.ShareResult, error) {
	if len(req.FileIDs) == 0 {
		return nil, fmt.Errorf("文件 ID 列表不能为空")
	}

	expireTime := parseExpireDays(req.ExpireDays)

	// 构建 form 表单参数
	form := url.Values{}
	form.Set("fileId", strings.Join(req.FileIDs, ","))
	form.Set("expireTime", fmt.Sprintf("%d", expireTime))

	if req.Password != "" {
		form.Set("shareType", "3") // 私密分享
		pwd := req.Password
		if len(pwd) > 4 {
			pwd = pwd[:4]
		}
		form.Set("accessCode", pwd)
	} else {
		form.Set("shareType", "1") // 公开分享
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", createShareURL, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	t.setCommonHeaders(httpReq)

	resp, err := t.client.Do(ctx, httpReq)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}

	var shareResp createShareResp
	if err := json.NewDecoder(resp.Body).Decode(&shareResp); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if shareResp.ResCode != 0 {
		return nil, fmt.Errorf("创建分享失败: res_code=%d, %s", shareResp.ResCode, shareResp.ResMessage)
	}

	shareURL := shareResp.ShortURL
	if shareURL == "" {
		shareURL = fmt.Sprintf("https://cloud.189.cn/web/share?code=%d", shareResp.ShareID)
	}

	return &provider.ShareResult{
		ShareURL:   shareURL,
		SharePwd:   shareResp.AccessCode,
		ShareID:    fmt.Sprintf("%d", shareResp.ShareID),
		Expiration: shareExpiration(expireTime),
	}, nil
}

// loginByPassword 帐号密码登录
func (t *Tianyi) loginByPassword(ctx context.Context, username, password string) error {
	// 1. 获取登录页面参数
	loginPageURL := fmt.Sprintf("%s?appId=%s&clientType=%s&returnURL=%s&timeStamp=%d",
		unifyLoginURL, appID, clientType, url.QueryEscape(returnURL), time.Now().UnixMilli())

	pageReq, err := http.NewRequestWithContext(ctx, "GET", loginPageURL, nil)
	if err != nil {
		return fmt.Errorf("创建登录页请求失败: %w", err)
	}
	pageReq.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")

	pageResp, err := t.client.Do(ctx, pageReq)
	if err != nil {
		return fmt.Errorf("获取登录页失败: %w", err)
	}
	defer pageResp.Body.Close()

	pageBody, err := io.ReadAll(pageResp.Body)
	if err != nil {
		return fmt.Errorf("读取登录页失败: %w", err)
	}
	pageStr := string(pageBody)

	// 解析页面参数
	captchaToken := extractParam(pageStr, `'captchaToken' value='(.+?)'`)
	lt := extractParam(pageStr, `lt = "(.+?)"`)
	paramId := extractParam(pageStr, `paramId = "(.+?)"`)
	reqId := extractParam(pageStr, `reqId = "(.+?)"`)

	if lt == "" || paramId == "" || reqId == "" {
		return fmt.Errorf("解析登录页参数失败")
	}

	// 2. 获取 RSA 公钥
	encForm := url.Values{}
	encForm.Set("appId", appID)

	encReq, err := http.NewRequestWithContext(ctx, "POST", encryptConfURL, strings.NewReader(encForm.Encode()))
	if err != nil {
		return fmt.Errorf("创建加密配置请求失败: %w", err)
	}
	encReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	encReq.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")

	encResp, err := t.client.Do(ctx, encReq)
	if err != nil {
		return fmt.Errorf("获取加密配置失败: %w", err)
	}
	defer encResp.Body.Close()

	var encConf encryptConfResp
	if err := json.NewDecoder(encResp.Body).Decode(&encConf); err != nil {
		return fmt.Errorf("解析加密配置失败: %w", err)
	}

	// RSA 加密用户名和密码
	pubKeyPEM := fmt.Sprintf("-----BEGIN PUBLIC KEY-----\n%s\n-----END PUBLIC KEY-----", encConf.Data.PubKey)
	rsaUsername := encConf.Data.Pre + rsaEncrypt(pubKeyPEM, username)
	rsaPassword := encConf.Data.Pre + rsaEncrypt(pubKeyPEM, password)

	// 3. 提交登录
	loginForm := url.Values{}
	loginForm.Set("appKey", appID)
	loginForm.Set("accountType", accountType)
	loginForm.Set("userName", rsaUsername)
	loginForm.Set("password", rsaPassword)
	loginForm.Set("validateCode", "")
	loginForm.Set("captchaToken", captchaToken)
	loginForm.Set("returnUrl", returnURL)
	loginForm.Set("dynamicCheck", "FALSE")
	loginForm.Set("clientType", clientType)
	loginForm.Set("cb_SaveName", "1")
	loginForm.Set("isOauth2", "false")
	loginForm.Set("state", "")
	loginForm.Set("paramId", paramId)

	loginReq, err := http.NewRequestWithContext(ctx, "POST", loginSubmitURL, strings.NewReader(loginForm.Encode()))
	if err != nil {
		return fmt.Errorf("创建登录请求失败: %w", err)
	}
	loginReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	loginReq.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	loginReq.Header.Set("REQID", reqId)
	loginReq.Header.Set("lt", lt)

	loginHTTPResp, err := t.client.Do(ctx, loginReq)
	if err != nil {
		return fmt.Errorf("登录请求失败: %w", err)
	}
	defer loginHTTPResp.Body.Close()

	var loginResult loginResp
	if err := json.NewDecoder(loginHTTPResp.Body).Decode(&loginResult); err != nil {
		return fmt.Errorf("解析登录响应失败: %w", err)
	}

	if loginResult.ToUrl == "" {
		return fmt.Errorf("登录失败: %s", loginResult.Msg)
	}

	// 4. 获取 Session
	sessionURL := fmt.Sprintf("%s?clientType=%s&version=6.2&channelId=web_cloud.189.cn&redirectURL=%s",
		getSessionURL, "TELEPC", url.QueryEscape(loginResult.ToUrl))

	sessionReq, err := http.NewRequestWithContext(ctx, "POST", sessionURL, nil)
	if err != nil {
		return fmt.Errorf("创建会话请求失败: %w", err)
	}
	sessionReq.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")

	sessionHTTPResp, err := t.client.Do(ctx, sessionReq)
	if err != nil {
		return fmt.Errorf("获取会话失败: %w", err)
	}
	defer sessionHTTPResp.Body.Close()

	var session sessionResp
	if err := json.NewDecoder(sessionHTTPResp.Body).Decode(&session); err != nil {
		return fmt.Errorf("解析会话响应失败: %w", err)
	}

	if session.ResCode != 0 {
		return fmt.Errorf("获取会话失败: res_code=%d, %s", session.ResCode, session.ResMessage)
	}

	t.accessToken = session.AccessToken
	t.sessionKey = session.SessionKey
	return nil
}

// getUserInfo 获取用户信息
func (t *Tianyi) getUserInfo(ctx context.Context) (*userInfoResp, error) {
	infoURL := fmt.Sprintf("%s?accessToken=%s", userInfoURL, t.accessToken)

	httpReq, err := http.NewRequestWithContext(ctx, "GET", infoURL, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	t.setCommonHeaders(httpReq)

	resp, err := t.client.Do(ctx, httpReq)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}

	var info userInfoResp
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if info.ResCode != 0 {
		return nil, fmt.Errorf("获取用户信息失败: res_code=%d, %s", info.ResCode, info.ResMessage)
	}

	return &info, nil
}

// setCommonHeaders 设置通用请求头
func (t *Tianyi) setCommonHeaders(req *http.Request) {
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	req.Header.Set("Referer", "https://cloud.189.cn")

	if t.authMode == "cookie" {
		req.Header.Set("Cookie", t.cookie)
	} else if t.accessToken != "" {
		// 密码登录模式通过 query 参数传递 accessToken（由各方法自行处理）
	}
}

// rsaEncrypt RSA 加密
func rsaEncrypt(publicKeyPEM, data string) string {
	block, _ := pem.Decode([]byte(publicKeyPEM))
	if block == nil {
		return ""
	}
	pubInterface, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return ""
	}
	encrypted, err := rsa.EncryptPKCS1v15(rand.Reader, pubInterface.(*rsa.PublicKey), []byte(data))
	if err != nil {
		return ""
	}
	return strings.ToUpper(hex.EncodeToString(encrypted))
}

// extractParam 从 HTML 中提取参数
func extractParam(html, pattern string) string {
	re := regexp.MustCompile(pattern)
	matches := re.FindStringSubmatch(html)
	if len(matches) < 2 {
		return ""
	}
	return matches[1]
}

// 确保未使用的导入不报错
var _ = cookiejar.New
