package provider

import (
	"fmt"
	"sync"
)

var (
	// 全局 provider 注册表
	registry = &providerRegistry{
		providers: make(map[string]Provider),
	}
)

// providerRegistry provider 注册表
type providerRegistry struct {
	mu        sync.RWMutex
	providers map[string]Provider
}

// Register 注册一个 provider
func Register(name string, provider Provider) {
	registry.mu.Lock()
	defer registry.mu.Unlock()

	if name == "" {
		panic("provider name cannot be empty")
	}
	if provider == nil {
		panic("provider cannot be nil")
	}

	registry.providers[name] = provider
}

// Get 获取指定名称的 provider
func Get(name string) (Provider, error) {
	registry.mu.RLock()
	defer registry.mu.RUnlock()

	provider, ok := registry.providers[name]
	if !ok {
		return nil, fmt.Errorf("provider %q not found", name)
	}

	return provider, nil
}

// List 列出所有已注册的 provider 名称
func List() []string {
	registry.mu.RLock()
	defer registry.mu.RUnlock()

	names := make([]string, 0, len(registry.providers))
	for name := range registry.providers {
		names = append(names, name)
	}

	return names
}

// Exists 检查 provider 是否存在
func Exists(name string) bool {
	registry.mu.RLock()
	defer registry.mu.RUnlock()

	_, ok := registry.providers[name]
	return ok
}
