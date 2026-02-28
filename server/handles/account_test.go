package handles

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/OpenListTeam/CloudLink/internal/db"
	"github.com/OpenListTeam/CloudLink/internal/provider"
	"github.com/OpenListTeam/CloudLink/server/middlewares"
	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.TestMode)
}

// testMockProvider 测试用 mock provider
type testMockProvider struct{}

func (m *testMockProvider) Meta() provider.ProviderMeta {
	return provider.ProviderMeta{
		Name:        "mock",
		Type:        "cloud_storage",
		DisplayName: "Mock Provider",
		Description: "Mock provider for testing",
		AuthMethods: []provider.AuthMethod{
			{Type: "cookie", Label: "Cookie 登录", Fields: []provider.FieldDef{
				{Name: "cookie", Label: "Cookie", Type: "textarea", Required: true},
			}},
		},
	}
}
func (m *testMockProvider) Auth(ctx context.Context, creds map[string]string) error {
	return nil
}
func (m *testMockProvider) TestConnection(ctx context.Context) error { return nil }
func (m *testMockProvider) CreateShare(ctx context.Context, req *provider.CreateShareRequest) (*provider.ShareResult, error) {
	return &provider.ShareResult{ShareURL: "https://mock.example.com/s/abc"}, nil
}

type apiResp struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func setupTestEnv(t *testing.T) *gin.Engine {
	t.Helper()

	os.Setenv("API_TOKEN", "test-token-for-handles")
	t.Cleanup(func() { os.Unsetenv("API_TOKEN") })

	// 使用内存 SQLite
	if err := db.InitDB(":memory:"); err != nil {
		t.Fatalf("Failed to init test DB: %v", err)
	}

	// 注册 mock provider
	provider.Register("mock", &testMockProvider{})

	r := gin.New()
	api := r.Group("/api/v1")
	api.Use(middlewares.Auth())
	{
		api.POST("/accounts", CreateAccount)
		api.GET("/accounts", ListAccounts)
		api.GET("/accounts/:id", GetAccount)
		api.PUT("/accounts/:id", UpdateAccount)
		api.DELETE("/accounts/:id", DeleteAccount)
		api.POST("/accounts/:id/test", TestConnection)
		api.GET("/providers", ListProviders)
	}
	return r
}

func doRequest(r *gin.Engine, method, path string, body interface{}) *httptest.ResponseRecorder {
	var reqBody *bytes.Buffer
	if body != nil {
		data, _ := json.Marshal(body)
		reqBody = bytes.NewBuffer(data)
	} else {
		reqBody = bytes.NewBuffer(nil)
	}

	req := httptest.NewRequest(method, path, reqBody)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "test-token-for-handles")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func parseResp(t *testing.T, w *httptest.ResponseRecorder) apiResp {
	t.Helper()
	var resp apiResp
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Failed to parse response: %v\nBody: %s", err, w.Body.String())
	}
	return resp
}

func TestCreateAccount(t *testing.T) {
	r := setupTestEnv(t)

	body := map[string]interface{}{
		"provider_type": "mock",
		"name":          "test-account",
		"credentials":   map[string]string{"cookie": "abc123"},
	}

	w := doRequest(r, "POST", "/api/v1/accounts", body)
	resp := parseResp(t, w)

	if resp.Code != 200 {
		t.Fatalf("Expected code 200, got %d: %s", resp.Code, resp.Message)
	}

	var account map[string]interface{}
	if err := json.Unmarshal(resp.Data, &account); err != nil {
		t.Fatalf("Failed to parse account data: %v", err)
	}
	if account["name"] != "test-account" {
		t.Fatalf("Expected name 'test-account', got %v", account["name"])
	}
	if account["provider_type"] != "mock" {
		t.Fatalf("Expected provider_type 'mock', got %v", account["provider_type"])
	}
}

func TestCreateAccountInvalidProvider(t *testing.T) {
	r := setupTestEnv(t)

	body := map[string]interface{}{
		"provider_type": "nonexistent",
		"name":          "bad-account",
		"credentials":   map[string]string{"cookie": "abc"},
	}

	w := doRequest(r, "POST", "/api/v1/accounts", body)
	resp := parseResp(t, w)

	if resp.Code != 400 {
		t.Fatalf("Expected code 400, got %d: %s", resp.Code, resp.Message)
	}
}

func TestCreateAccountMissingFields(t *testing.T) {
	r := setupTestEnv(t)

	// 缺少 name
	body := map[string]interface{}{
		"provider_type": "mock",
		"credentials":   map[string]string{"cookie": "abc"},
	}

	w := doRequest(r, "POST", "/api/v1/accounts", body)
	resp := parseResp(t, w)

	if resp.Code != 400 {
		t.Fatalf("Expected code 400 for missing name, got %d", resp.Code)
	}
}

func TestListAccounts(t *testing.T) {
	r := setupTestEnv(t)

	// 创建两个帐号
	for i := 0; i < 2; i++ {
		body := map[string]interface{}{
			"provider_type": "mock",
			"name":          fmt.Sprintf("account-%d", i),
			"credentials":   map[string]string{"cookie": "test"},
		}
		doRequest(r, "POST", "/api/v1/accounts", body)
	}

	w := doRequest(r, "GET", "/api/v1/accounts", nil)
	resp := parseResp(t, w)

	if resp.Code != 200 {
		t.Fatalf("Expected code 200, got %d", resp.Code)
	}

	var accounts []map[string]interface{}
	if err := json.Unmarshal(resp.Data, &accounts); err != nil {
		t.Fatalf("Failed to parse accounts: %v", err)
	}
	if len(accounts) < 2 {
		t.Fatalf("Expected at least 2 accounts, got %d", len(accounts))
	}
}

func TestGetAccount(t *testing.T) {
	r := setupTestEnv(t)

	// 创建帐号
	body := map[string]interface{}{
		"provider_type": "mock",
		"name":          "get-test",
		"credentials":   map[string]string{"cookie": "val"},
	}
	w := doRequest(r, "POST", "/api/v1/accounts", body)
	resp := parseResp(t, w)
	var created map[string]interface{}
	json.Unmarshal(resp.Data, &created)
	id := fmt.Sprintf("%.0f", created["id"].(float64))

	// 获取帐号
	w = doRequest(r, "GET", "/api/v1/accounts/"+id, nil)
	resp = parseResp(t, w)

	if resp.Code != 200 {
		t.Fatalf("Expected code 200, got %d", resp.Code)
	}
}

func TestGetAccountNotFound(t *testing.T) {
	r := setupTestEnv(t)

	w := doRequest(r, "GET", "/api/v1/accounts/99999", nil)
	resp := parseResp(t, w)

	if resp.Code != 404 {
		t.Fatalf("Expected code 404, got %d", resp.Code)
	}
}

func TestUpdateAccount(t *testing.T) {
	r := setupTestEnv(t)

	// 创建帐号
	body := map[string]interface{}{
		"provider_type": "mock",
		"name":          "update-test",
		"credentials":   map[string]string{"cookie": "old"},
	}
	w := doRequest(r, "POST", "/api/v1/accounts", body)
	resp := parseResp(t, w)
	var created map[string]interface{}
	json.Unmarshal(resp.Data, &created)
	id := fmt.Sprintf("%.0f", created["id"].(float64))

	// 更新名称
	updateBody := map[string]interface{}{
		"name": "updated-name",
	}
	w = doRequest(r, "PUT", "/api/v1/accounts/"+id, updateBody)
	resp = parseResp(t, w)

	if resp.Code != 200 {
		t.Fatalf("Expected code 200, got %d: %s", resp.Code, resp.Message)
	}

	var updated map[string]interface{}
	json.Unmarshal(resp.Data, &updated)
	if updated["name"] != "updated-name" {
		t.Fatalf("Expected name 'updated-name', got %v", updated["name"])
	}
}

func TestDeleteAccount(t *testing.T) {
	r := setupTestEnv(t)

	// 创建帐号
	body := map[string]interface{}{
		"provider_type": "mock",
		"name":          "delete-test",
		"credentials":   map[string]string{"cookie": "del"},
	}
	w := doRequest(r, "POST", "/api/v1/accounts", body)
	resp := parseResp(t, w)
	var created map[string]interface{}
	json.Unmarshal(resp.Data, &created)
	id := fmt.Sprintf("%.0f", created["id"].(float64))

	// 删除
	w = doRequest(r, "DELETE", "/api/v1/accounts/"+id, nil)
	resp = parseResp(t, w)

	if resp.Code != 200 {
		t.Fatalf("Expected code 200, got %d", resp.Code)
	}

	// 确认已删除
	w = doRequest(r, "GET", "/api/v1/accounts/"+id, nil)
	resp = parseResp(t, w)
	if resp.Code != 404 {
		t.Fatalf("Expected code 404 after delete, got %d", resp.Code)
	}
}

func TestDeleteAccountNotFound(t *testing.T) {
	r := setupTestEnv(t)

	w := doRequest(r, "DELETE", "/api/v1/accounts/99999", nil)
	resp := parseResp(t, w)

	if resp.Code != 404 {
		t.Fatalf("Expected code 404, got %d", resp.Code)
	}
}

func TestListProviders(t *testing.T) {
	r := setupTestEnv(t)

	w := doRequest(r, "GET", "/api/v1/providers", nil)
	resp := parseResp(t, w)

	if resp.Code != 200 {
		t.Fatalf("Expected code 200, got %d", resp.Code)
	}

	var providers []map[string]interface{}
	if err := json.Unmarshal(resp.Data, &providers); err != nil {
		t.Fatalf("Failed to parse providers: %v", err)
	}

	// 至少有 mock provider
	found := false
	for _, p := range providers {
		if p["name"] == "mock" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("Expected mock provider in list")
	}
}

func TestInvalidAccountID(t *testing.T) {
	r := setupTestEnv(t)

	w := doRequest(r, "GET", "/api/v1/accounts/abc", nil)
	resp := parseResp(t, w)

	if resp.Code != 400 {
		t.Fatalf("Expected code 400 for invalid ID, got %d", resp.Code)
	}
}
