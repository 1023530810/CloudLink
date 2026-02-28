package tianyi

import "time"

// 天翼云盘 API 端点
const (
	// 认证相关
	webURL  = "https://cloud.189.cn"
	authURL = "https://open.e.189.cn"
	apiURL  = "https://api.cloud.189.cn"

	// 登录流程
	unifyLoginURL  = webURL + "/api/portal/unifyLoginForPC.action"
	encryptConfURL = authURL + "/api/logbox/config/encryptConf.do"
	loginSubmitURL = authURL + "/api/logbox/oauth2/loginSubmit.do"
	getSessionURL  = apiURL + "/getSessionForPC.action"

	// 用户信息
	userInfoURL = apiURL + "/v2/getUserBriefInfo.action"

	// 分享相关
	createShareURL = webURL + "/api/open/share/createShare.action"

	// 应用参数
	appID       = "8025431004"
	clientType  = "10020"
	accountType = "02"
	returnURL   = "https://m.cloud.189.cn/zhuanti/2020/loginErrorPc/index.html"
)

// encryptConfResp RSA 加密配置响应
type encryptConfResp struct {
	Result int `json:"result"`
	Data   struct {
		UpSmsOn   string `json:"upSmsOn"`
		Pre       string `json:"pre"`
		PreDomain string `json:"preDomain"`
		PubKey    string `json:"pubKey"`
	} `json:"data"`
}

// loginResp 登录响应
type loginResp struct {
	Msg    string `json:"msg"`
	Result int    `json:"result"`
	ToUrl  string `json:"toUrl"`
}

// sessionResp 会话响应
type sessionResp struct {
	ResCode    int    `json:"res_code"`
	ResMessage string `json:"res_message"`

	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	SessionKey   string `json:"sessionKey"`
	LoginName    string `json:"loginName"`
}

// userInfoResp 用户信息响应
type userInfoResp struct {
	ResCode    int    `json:"res_code"`
	ResMessage string `json:"res_message"`
	Account    string `json:"account"`
	NickName   string `json:"nickName"`
}

// createShareReq 创建分享请求
type createShareReq struct {
	FileIDs    string `json:"fileId"`     // 逗号分隔的文件 ID
	ExpireTime int    `json:"expireTime"` // 1=1天, 7=7天, 2099=永久
	ShareType  int    `json:"shareType"`  // 1=公开, 3=私密
	AccessCode string `json:"accessCode"` // 4位分享密码
}

// createShareResp 创建分享响应
type createShareResp struct {
	ResCode    int    `json:"res_code"`
	ResMessage string `json:"res_message"`
	ShareID    int64  `json:"shareId"`
	ShortURL   string `json:"shortUrl"`
	AccessCode string `json:"accessCode"`
	ExpireTime int    `json:"expireTime"`
}

// parseExpireDays 将过期天数转换为天翼 API 的 expireTime 参数
// 天翼支持：1=1天, 7=7天, 2099=永久
func parseExpireDays(days int) int {
	switch {
	case days <= 0:
		return 2099
	case days <= 1:
		return 1
	case days <= 7:
		return 7
	default:
		return 2099
	}
}

// shareExpiration 根据 expireTime 计算过期时间
func shareExpiration(expireTime int) time.Time {
	if expireTime == 2099 {
		return time.Time{}
	}
	return time.Now().AddDate(0, 0, expireTime)
}
