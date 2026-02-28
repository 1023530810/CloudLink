package aliyun

import "time"

// 阿里云盘 Web API 端点
const (
	// 认证相关
	authBaseURL   = "https://auth.aliyundrive.com"
	tokenURL      = authBaseURL + "/v2/account/token"
	qrGenerateURL = "https://passport.aliyundrive.com/newlogin/qrcode/generate.do?appName=aliyun_drive&fromSite=52&appEntrance=web_default"
	qrQueryURL    = "https://passport.aliyundrive.com/newlogin/qrcode/query.do?appName=aliyun_drive&fromSite=52&_bx-v=2.5.3"

	// API 相关
	apiBaseURL     = "https://api.aliyundrive.com"
	userInfoURL    = apiBaseURL + "/v2/user/get"
	createShareURL = apiBaseURL + "/v2/share_link/create"
)

// tokenRequest 获取 AccessToken 请求
type tokenRequest struct {
	GrantType    string `json:"grant_type"`
	RefreshToken string `json:"refresh_token"`
}

// tokenResponse AccessToken 响应
type tokenResponse struct {
	AccessToken    string `json:"access_token"`
	RefreshToken   string `json:"refresh_token"`
	ExpiresIn      int    `json:"expires_in"`
	TokenType      string `json:"token_type"`
	UserID         string `json:"user_id"`
	DefaultDriveID string `json:"default_drive_id"`
	// 错误信息
	Code    string `json:"code"`
	Message string `json:"message"`
}

// userInfoResponse 用户信息响应
type userInfoResponse struct {
	UserID          string `json:"user_id"`
	UserName        string `json:"user_name"`
	NickName        string `json:"nick_name"`
	DefaultDriveID  string `json:"default_drive_id"`
	ResourceDriveID string `json:"resource_drive_id"`
	BackupDriveID   string `json:"backup_drive_id"`
	// 错误信息
	Code    string `json:"code"`
	Message string `json:"message"`
}

// qrGenerateResponse 二维码生成响应
type qrGenerateResponse struct {
	Content struct {
		Data struct {
			// TitleMsg 标题
			TitleMsg string `json:"titleMsg"`
			// CodeContent 二维码内容 URL
			CodeContent string `json:"codeContent"`
			// Ck ck 参数
			Ck string `json:"ck"`
			// T t 参数（时间戳）
			T string `json:"t"`
			// ResultCode 结果码
			ResultCode int `json:"resultCode"`
		} `json:"data"`
		Status int `json:"status"`
	} `json:"content"`
	HasError bool `json:"hasError"`
}

// qrQueryRequest 二维码轮询请求（form 表单）
type qrQueryRequest struct {
	T        string `form:"t"`
	Ck       string `form:"ck"`
	AppName  string `form:"appName"`
	FromSite string `form:"fromSite"`
}

// qrQueryResponse 二维码轮询响应
type qrQueryResponse struct {
	Content struct {
		Data struct {
			// QRCodeStatus 状态: NEW / SCANED / CONFIRMED / EXPIRED
			QRCodeStatus string `json:"qrCodeStatus"`
			// BizExt 扫码成功后的扩展数据（JSON 字符串，含 pds_login_result）
			BizExt string `json:"bizExt"`
			// ResultCode 结果码
			ResultCode int `json:"resultCode"`
		} `json:"data"`
		Status int `json:"status"`
	} `json:"content"`
	HasError bool `json:"hasError"`
}

// bizExtData 扫码成功后 BizExt 解析结果
type bizExtData struct {
	PdsLoginResult struct {
		AccessToken    string `json:"accessToken"`
		RefreshToken   string `json:"refreshToken"`
		ExpiresIn      int    `json:"expiresIn"`
		UserID         string `json:"userId"`
		DefaultDriveID string `json:"defaultDriveId"`
		NickName       string `json:"nickName"`
	} `json:"pds_login_result"`
}

// createShareRequest 创建分享请求
type createShareRequest struct {
	DriveID         string   `json:"drive_id"`
	FileIDList      []string `json:"file_id_list"`
	Expiration      string   `json:"expiration,omitempty"`
	Description     string   `json:"description,omitempty"`
	SharePwd        string   `json:"share_pwd,omitempty"`
	DisablePreview  bool     `json:"disable_preview,omitempty"`
	DisableSave     bool     `json:"disable_save,omitempty"`
	DisableDownload bool     `json:"disable_download,omitempty"`
}

// createShareResponse 创建分享响应
type createShareResponse struct {
	ShareID    string `json:"share_id"`
	ShareURL   string `json:"share_url"`
	SharePwd   string `json:"share_pwd"`
	Expiration string `json:"expiration"`
	Expired    bool   `json:"expired"`
	Status     string `json:"status"`
	DriveID    string `json:"drive_id"`
	// 错误信息
	Code    string `json:"code"`
	Message string `json:"message"`
}

// parseExpiration 解析过期时间字符串
func parseExpiration(s string) time.Time {
	if s == "" {
		return time.Time{}
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}
	}
	return t
}
