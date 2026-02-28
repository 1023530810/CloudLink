package p115

// 115 网盘 API 端点
const (
	// 认证相关
	qrCodeTokenURL  = "https://qrcodeapi.115.com/api/1.0/web/1.0/token"
	qrCodeStatusURL = "https://qrcodeapi.115.com/get/status/"
	qrCodeLoginURL  = "https://passportapi.115.com/app/1.0/web/1.0/login/qrcode"

	// API 相关
	apiBaseURL     = "https://webapi.115.com"
	userInfoURL    = "https://my.115.com/?ct=ajax&ac=nav"
	shareCreateURL = apiBaseURL + "/share/send"

	// Open API
	openAPIBaseURL    = "https://open.115.com"
	openAPITokenURL   = openAPIBaseURL + "/auth/token"
	openAPIRefreshURL = openAPIBaseURL + "/auth/refresh"

	// User-Agent
	p115UA = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
)

// qrTokenResponse 获取二维码 token 响应
type qrTokenResponse struct {
	State   int    `json:"state"`
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    *struct {
		UID    string `json:"uid"`
		Time   int64  `json:"time"`
		Sign   string `json:"sign"`
		Qrcode string `json:"qrcode"` // 二维码内容 URL
	} `json:"data"`
}

// qrStatusResponse 轮询扫码状态响应
type qrStatusResponse struct {
	State   int    `json:"state"`
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    *struct {
		Status  int    `json:"status"` // 0=等待扫码, 1=已扫码, 2=已确认, -1=已取消, -2=已过期
		Msg     string `json:"msg"`
		Version string `json:"version"`
	} `json:"data"`
}

// qrLoginResponse 扫码登录确认后获取 cookie 的响应
type qrLoginResponse struct {
	State   int    `json:"state"`
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    *struct {
		Cookie struct {
			UID  string `json:"UID"`
			CID  string `json:"CID"`
			SEID string `json:"SEID"`
			KID  string `json:"KID"`
		} `json:"cookie"`
		UserID int64 `json:"user_id"`
	} `json:"data"`
}

// userInfoResponse 用户信息响应
type userInfoResponse struct {
	State bool `json:"state"`
	Data  *struct {
		UserID   int64  `json:"user_id"`
		UserName string `json:"user_name"`
	} `json:"data"`
	Error string `json:"error"`
	Errno int    `json:"errno"`
}

// shareCreateResponse 创建分享响应
type shareCreateResponse struct {
	State bool `json:"state"`
	Data  *struct {
		ShareCode   string `json:"share_code"`
		ShareURL    string `json:"share_url"`
		ReceiveCode string `json:"receive_code"`
	} `json:"data"`
	Error string `json:"error"`
	Errno int    `json:"errno"`
}

// openAPITokenResponse Open API token 响应
type openAPITokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
	TokenType    string `json:"token_type"`
	// 错误
	Error     string `json:"error"`
	ErrorDesc string `json:"error_description"`
}
