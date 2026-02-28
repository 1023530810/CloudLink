package provider

import (
	"context"
	"testing"
)

// mockProvider 用于测试的 mock provider
type mockProvider struct {
	meta ProviderMeta
}

func (m *mockProvider) Meta() ProviderMeta { return m.meta }
func (m *mockProvider) Auth(ctx context.Context, credentials map[string]string) error {
	return nil
}
func (m *mockProvider) TestConnection(ctx context.Context) error { return nil }
func (m *mockProvider) CreateShare(ctx context.Context, req *CreateShareRequest) (*ShareResult, error) {
	return &ShareResult{ShareURL: "https://mock.example.com/share/123"}, nil
}

func newMockProvider(name string) *mockProvider {
	return &mockProvider{
		meta: ProviderMeta{
			Name:        name,
			Type:        "cloud_storage",
			DisplayName: "Mock " + name,
			Description: "Mock provider for testing",
		},
	}
}

// resetRegistry 重置全局注册表（测试隔离）
func resetRegistry() {
	registry.mu.Lock()
	defer registry.mu.Unlock()
	registry.providers = make(map[string]Provider)
}

func TestRegisterAndGet(t *testing.T) {
	resetRegistry()

	mock := newMockProvider("test_provider")
	Register("test_provider", mock)

	got, err := Get("test_provider")
	if err != nil {
		t.Fatalf("Get registered provider failed: %v", err)
	}

	if got.Meta().Name != "test_provider" {
		t.Fatalf("Expected provider name 'test_provider', got %q", got.Meta().Name)
	}
}

func TestGetNotFound(t *testing.T) {
	resetRegistry()

	_, err := Get("nonexistent")
	if err == nil {
		t.Fatal("Expected error for nonexistent provider, got nil")
	}
}

func TestRegisterDuplicate(t *testing.T) {
	resetRegistry()

	mock1 := newMockProvider("dup")
	mock2 := newMockProvider("dup_v2")

	Register("dup", mock1)
	// 重复注册应覆盖
	Register("dup", mock2)

	got, err := Get("dup")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	if got.Meta().DisplayName != "Mock dup_v2" {
		t.Fatalf("Expected overwritten provider, got %q", got.Meta().DisplayName)
	}
}

func TestRegisterEmptyNamePanics(t *testing.T) {
	resetRegistry()

	defer func() {
		if r := recover(); r == nil {
			t.Fatal("Expected panic for empty name, but did not panic")
		}
	}()

	Register("", newMockProvider("x"))
}

func TestRegisterNilProviderPanics(t *testing.T) {
	resetRegistry()

	defer func() {
		if r := recover(); r == nil {
			t.Fatal("Expected panic for nil provider, but did not panic")
		}
	}()

	Register("nil_provider", nil)
}

func TestList(t *testing.T) {
	resetRegistry()

	Register("aaa", newMockProvider("aaa"))
	Register("bbb", newMockProvider("bbb"))
	Register("ccc", newMockProvider("ccc"))

	names := List()
	if len(names) != 3 {
		t.Fatalf("Expected 3 providers, got %d", len(names))
	}

	nameSet := make(map[string]bool)
	for _, n := range names {
		nameSet[n] = true
	}
	for _, expected := range []string{"aaa", "bbb", "ccc"} {
		if !nameSet[expected] {
			t.Fatalf("Expected provider %q in list", expected)
		}
	}
}

func TestExists(t *testing.T) {
	resetRegistry()

	Register("exists_test", newMockProvider("exists_test"))

	if !Exists("exists_test") {
		t.Fatal("Expected Exists to return true for registered provider")
	}

	if Exists("not_registered") {
		t.Fatal("Expected Exists to return false for unregistered provider")
	}
}

func TestListEmpty(t *testing.T) {
	resetRegistry()

	names := List()
	if len(names) != 0 {
		t.Fatalf("Expected empty list, got %d items", len(names))
	}
}
