package baidu

import "time"

// 百度网盘 Web API 端点
const (
	// API 基础 URL
	panBaseURL = "https://pan.baidu.com"

	// 用户信息
	userInfoURL = "https://pan.baidu.com/rest/2.0/xpan/nas?method=uinfo"

	// 分享相关
	createShareURL = panBaseURL + "/share/set"
)

// userInfoResponse 用户信息响应
type userInfoResponse struct {
	BaiduName   string `json:"baidu_name"`
	NetdiskName string `json:"netdisk_name"`
	VipType     int    `json:"vip_type"`
	UK          int64  `json:"uk"`
	// 错误信息
	Errno  int    `json:"errno"`
	Errmsg string `json:"errmsg"`
}

// createShareRequest 创建分享请求（form 表单）
type createShareRequest struct {
	FidList     string `json:"fid_list"`     // JSON 数组字符串，如 "[123,456]"
	Schannel    int    `json:"schannel"`     // 4=有密码
	ChannelList string `json:"channel_list"` // 固定值 "[]"
	Period      int    `json:"period"`       // 有效期：0=永久, 1=1天, 7=7天, 30=30天
	Pwd         string `json:"pwd"`          // 4位分享密码
}

// createShareResponse 创建分享响应
type createShareResponse struct {
	Errno       int    `json:"errno"`
	ErrMsg      string `json:"err_msg"`
	ShareID     int64  `json:"shareid"`
	Link        string `json:"link"`
	ShortURL    string `json:"shorturl"`
	Premis      bool   `json:"premis"`
	ExpiredType int    `json:"expiredtype"`
	// 创建时间
	CTime int64 `json:"ctime"`
}

// parseExpireDays 将过期天数转换为百度 API 的 period 参数
// 百度支持：0=永久, 1=1天, 7=7天, 30=30天
func parseExpireDays(days int) int {
	switch {
	case days <= 0:
		return 0
	case days <= 1:
		return 1
	case days <= 7:
		return 7
	default:
		return 30
	}
}

// shareExpiration 根据 period 计算过期时间
func shareExpiration(period int) time.Time {
	if period == 0 {
		return time.Time{}
	}
	return time.Now().AddDate(0, 0, period)
}
