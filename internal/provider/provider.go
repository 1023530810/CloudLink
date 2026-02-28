package provider

import "context"

// Provider 云存储提供商接口
type Provider interface {
	// Meta 返回提供商元数据
	Meta() ProviderMeta

	// Auth 使用给定的凭证进行认证
	// credentials 是一个 map，包含认证所需的字段
	// 例如：{"username": "user", "password": "pass"} 或 {"cookie": "..."}
	Auth(ctx context.Context, credentials map[string]string) error

	// TestConnection 测试连接是否有效
	TestConnection(ctx context.Context) error

	// CreateShare 创建分享链接
	CreateShare(ctx context.Context, req *CreateShareRequest) (*ShareResult, error)
}
