package lanzou

// 蓝奏云 Web API 端点
const (
	// API 基础 URL
	baseURL = "https://pc.woozooo.com"

	// 用户信息（登录状态验证）
	userInfoURL = baseURL + "/account.php?action=login"

	// 文件列表（获取文件分享信息）
	fileListURL = baseURL + "/doupload.php"
)

// userInfoResponse 用户信息页面中的关键字段
// 蓝奏云没有标准 JSON API，通过访问 account.php 验证登录状态
type userInfoResponse struct {
	Zt  int    `json:"zt"`  // 状态码：1=成功
	Inf string `json:"inf"` // 信息
}

// fileShareRequest 获取文件分享信息请求（form 表单）
type fileShareRequest struct {
	Task   int    `json:"task"`    // 22=获取文件分享信息
	FileID string `json:"file_id"` // 文件 ID
}

// fileShareResponse 文件分享信息响应
type fileShareResponse struct {
	Zt   int              `json:"zt"`   // 状态码：1=成功
	Inf  string           `json:"inf"`  // 信息
	Info *fileShareDetail `json:"info"` // 分享详情
}

// fileShareDetail 分享详情
type fileShareDetail struct {
	FID         interface{} `json:"f_id"`         // 文件 ID（可能是 string 或 number）
	IsNewd      string      `json:"is_newd"`      // 分享链接域名，如 "https://wwxs.lanzoue.com"
	FName       string      `json:"f_name"`       // 文件名
	Onof        string      `json:"onof"`         // "1"=有密码
	IsCopyright int         `json:"is_copyright"` // 版权标记
}

// setPasswordRequest 设置分享密码请求
type setPasswordRequest struct {
	Task      int    `json:"task"`      // 23=设置分享密码
	FileID    string `json:"file_id"`   // 文件 ID
	Shows     int    `json:"shows"`     // 1=设置密码, 0=取消密码
	Shownames string `json:"shownames"` // 密码（最多 6 位）
}

// setPasswordResponse 设置分享密码响应
type setPasswordResponse struct {
	Zt  int    `json:"zt"`  // 状态码：1=成功
	Inf string `json:"inf"` // 信息
}
