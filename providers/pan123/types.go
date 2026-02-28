package pan123

import "time"

// 123 云盘 OpenAPI 端点
const (
	apiBaseURL     = "https://open-api.123pan.com"
	accessTokenURL = apiBaseURL + "/api/v1/access_token"
	userInfoURL    = apiBaseURL + "/api/v1/user/info"
	createShareURL = apiBaseURL + "/api/v1/share/create"
)

// baseResponse 123 云盘 API 通用响应
type baseResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// accessTokenRequest 获取 AccessToken 请求
type accessTokenRequest struct {
	ClientID     string `json:"clientID"`
	ClientSecret string `json:"clientSecret"`
}

// accessTokenResponse 获取 AccessToken 响应
type accessTokenResponse struct {
	baseResponse
	Data struct {
		AccessToken string `json:"accessToken"`
		ExpiredAt   string `json:"expiredAt"`
	} `json:"data"`
}

// userInfoResponse 用户信息响应
type userInfoResponse struct {
	baseResponse
	Data struct {
		UID            uint64 `json:"uid"`
		SpaceUsed      int64  `json:"spaceUsed"`
		SpacePermanent int64  `json:"spacePermanent"`
		SpaceTemp      int64  `json:"spaceTemp"`
	} `json:"data"`
}

// createShareRequest 创建分享请求
type createShareRequest struct {
	ShareName  string  `json:"shareName"`
	FileIDList []int64 `json:"fileIDList"`
	SharePwd   string  `json:"sharePwd,omitempty"`
	Expiration int     `json:"expiration"`
}

// createShareResponse 创建分享响应
type createShareResponse struct {
	baseResponse
	Data struct {
		ShareID  int64  `json:"shareID"`
		ShareKey string `json:"shareKey"`
	} `json:"data"`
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
