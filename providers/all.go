package providers

import (
	// 空白导入所有 provider 包
	// 各 provider 在 init() 函数中自动注册到全局注册表
	_ "github.com/OpenListTeam/CloudLink/providers/aliyun"
	_ "github.com/OpenListTeam/CloudLink/providers/baidu"
	_ "github.com/OpenListTeam/CloudLink/providers/pan123"
	_ "github.com/OpenListTeam/CloudLink/providers/tianyi"
	_ "github.com/OpenListTeam/CloudLink/providers/p115"
	_ "github.com/OpenListTeam/CloudLink/providers/quark"
	_ "github.com/OpenListTeam/CloudLink/providers/lanzou"
)

// All 确保所有 provider 包被导入
func All() {
}
