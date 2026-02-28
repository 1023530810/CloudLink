package provider

import "time"

// ProviderMeta 提供商元数据
type ProviderMeta struct {
	// Name 提供商名称（如 "aliyun", "baidu", "quark"）
	Name string
	// Type 提供商类型（如 "cloud_storage"）
	Type string
	// DisplayName 显示名称（如 "阿里云盘"）
	DisplayName string
	// Icon 图标 URL
	Icon string
	// AuthMethods 支持的认证方式列表
	AuthMethods []AuthMethod
	// Description 提供商描述
	Description string
}

// AuthMethod 认证方式定义
type AuthMethod struct {
	// Type 认证类型：qrcode, password, cookie, apikey
	Type string
	// Label 认证方式标签（如 "扫码登录"）
	Label string
	// Fields 认证字段列表
	Fields []FieldDef
	// Description 认证方式描述
	Description string
}

// FieldDef 认证字段定义
type FieldDef struct {
	// Name 字段名（如 "username", "password", "cookie"）
	Name string
	// Label 字段标签（如 "用户名"）
	Label string
	// Type 字段类型：text, password, textarea, file
	Type string
	// Required 是否必填
	Required bool
	// Placeholder 占位符文本
	Placeholder string
	// HelpText 帮助文本
	HelpText string
}

// CreateShareRequest 创建分享请求
type CreateShareRequest struct {
	// FileIDs 文件 ID 列表
	FileIDs []string
	// Password 分享密码（可选）
	Password string
	// ExpireDays 过期天数（0 表示永久有效）
	ExpireDays int
	// Description 分享描述
	Description string
	// DisablePreview 禁止预览
	DisablePreview bool
	// DisableSave 禁止转存
	DisableSave bool
	// DisableDownload 禁止下载
	DisableDownload bool
}

// ShareResult 分享结果
type ShareResult struct {
	// ShareURL 分享链接
	ShareURL string
	// SharePwd 分享密码
	SharePwd string
	// ShareID 分享 ID
	ShareID string
	// Expiration 过期时间
	Expiration time.Time
	// Expired 是否已过期
	Expired bool
}
