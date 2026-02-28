package quark

// 夸克网盘 API 端点
const (
	// 认证相关
	qrTokenURL = "https://uop.quark.cn/cas/ajax/getTokenForQrcodeLogin"
	qrQueryURL = "https://uop.quark.cn/cas/ajax/getServiceTicketByQrcodeToken"
	qrImageURL = "https://uop.quark.cn/cas/ajax/getQrcodeForLogin" // 二维码图片页面（实际用 token 拼 URL）

	// API 相关
	apiBaseURL     = "https://drive-pc.quark.cn/1/clouddrive"
	configURL      = apiBaseURL + "/config"
	shareCreateURL = apiBaseURL + "/share"
	memberInfoURL  = apiBaseURL + "/member"

	// 通用参数
	clientID = "532"
	apiVer   = "1.2"

	// User-Agent（夸克网盘 PC 客户端）
	quarkUA      = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) quark-cloud-drive/2.5.20 Chrome/100.0.4896.160 Electron/18.3.5.4-b478491100 Safari/537.36 Channel/pckk_other_ch"
	quarkReferer = "https://pan.quark.cn"
)

// qrTokenResponse 获取二维码 token 响应
type qrTokenResponse struct {
	Status  int          `json:"status"`
	Data    *qrTokenData `json:"data"`
	Message string       `json:"message"`
}

type qrTokenData struct {
	Members struct {
		Token string `json:"token"`
	} `json:"members"`
}

// qrQueryResponse 轮询扫码状态响应
type qrQueryResponse struct {
	Status  int          `json:"status"`
	Data    *qrQueryData `json:"data"`
	Message string       `json:"message"`
}

type qrQueryData struct {
	Members struct {
		// Status: NEW / SCANED / CONFIRMED / EXPIRED / CANCELED
		Status        string `json:"status"`
		ServiceTicket string `json:"service_ticket"`
	} `json:"members"`
}

// configResponse /config 接口响应（用于验证 Cookie 有效性）
type configResponse struct {
	Status  int    `json:"status"`
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// memberInfoResponse /member 接口响应
type memberInfoResponse struct {
	Status  int    `json:"status"`
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		MemberType    string `json:"member_type"`
		UseCapacity   int64  `json:"use_capacity"`
		TotalCapacity int64  `json:"total_capacity"`
	} `json:"data"`
}

// shareCreateRequest 创建分享请求
type shareCreateRequest struct {
	FidList     []string `json:"fid_list"`
	Title       string   `json:"title,omitempty"`
	Passcode    string   `json:"passcode,omitempty"`
	ExpiredType int      `json:"expired_type"` // 1=1天, 2=7天, 3=30天, 4=永久
	URLType     int      `json:"url_type"`     // 1=普通链接
}

// shareCreateResponse 创建分享响应
type shareCreateResponse struct {
	Status  int    `json:"status"`
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		ShareID  string `json:"share_id"`
		ShareURL string `json:"share_url"`
		Passcode string `json:"passcode"`
		Title    string `json:"title"`
	} `json:"data"`
}
