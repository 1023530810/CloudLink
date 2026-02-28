package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/OpenListTeam/CloudLink/internal/db"
	"github.com/OpenListTeam/CloudLink/internal/provider"
	"github.com/OpenListTeam/CloudLink/server"
	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.TestMode)
}

// integrationMockProvider 集成测试用 mock provider
type integrationMockProvider struct{}

func (m *integrationMockProvider) Meta() provider.ProviderMeta {
	return provider.ProviderMeta{
		Name:        "integration_mock",
		Type:        "cloud_storage",
		DisplayName: "集成测试 Mock",
		Description: "Integration test mock provider",
		AuthMethods: []provider.AuthMethod{
			{Type: "cookie", Label: "Cookie", Fields: []provider.FieldDef{
				{Name: "cookie", Label: "Cookie", Type: "textarea", Required: true},
			}},
		},
	}
}
func (m *integrationMockProvider) Auth(ctx context.Context, creds map[string]string) error {
	return nil
}
func (m *integrationMockProvider) TestConnection(ctx context.Context) error { return nil }
func (m *integrationMockProvider) CreateShare(ctx context.Context, req *provider.CreateShareRequest) (*provider.ShareResult, error) {
	return &provider.ShareResult{
		ShareURL: "https://mock.example.com/share/integration",
		SharePwd: "test123",
	}, nil
}

type apiResp struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

const testAPIToken = "integration-test-token-secret"

func setupIntegrationServer(t *testing.T) *gin.Engine {
	t.Helper()

	os.Setenv("API_TOKEN", testAPIToken)
	t.Cleanup(func() { os.Unsetenv("API_TOKEN") })

	if err := db.InitDB(":memory:"); err != nil {
		t.Fatalf("Failed to init test DB: %v", err)
	}

	provider.Register("integration_mock", &integrationMockProvider{})

	r := gin.New()

	// 健康检查（无需认证）
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "CloudLink"})
	})
	r.GET("/api/v1/version", func(c *gin.Context) {
		c.JSON(200, gin.H{"version": "0.1.0", "service": "CloudLink"})
	})

	// API 路由（带认证）
	server.InitRouter(r)

	return r
}

func doReq(r *gin.Engine, method, path string, body interface{}, token string) *httptest.ResponseRecorder {
	var reqBody *bytes.Buffer
	if body != nil {
		data, _ := json.Marshal(body)
		reqBody = bytes.NewBuffer(data)
	} else {
		reqBody = bytes.NewBuffer(nil)
	}

	req := httptest.NewRequest(method, path, reqBody)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", token)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func parseResponse(t *testing.T, w *httptest.ResponseRecorder) apiResp {
	t.Helper()
	var resp apiResp
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Failed to parse response: %v\nBody: %s", err, w.Body.String())
	}
	return resp
}

// TestIntegrationHealthCheck 健康检查端点
func TestIntegrationHealthCheck(t *testing.T) {
	r := setupIntegrationServer(t)

	w := doReq(r, "GET", "/health", nil, "")
	if w.Code != http.StatusOK {
		t.Fatalf("Health check failed: status %d", w.Code)
	}

	var body map[string]string
	json.Unmarshal(w.Body.Bytes(), &body)
	if body["status"] != "ok" {
		t.Fatalf("Expected status 'ok', got %q", body["status"])
	}
}

// TestIntegrationVersion 版本端点
func TestIntegrationVersion(t *testing.T) {
	r := setupIntegrationServer(t)

	w := doReq(r, "GET", "/api/v1/version", nil, "")
	if w.Code != http.StatusOK {
		t.Fatalf("Version check failed: status %d", w.Code)
	}
}

// TestIntegrationAuthRequired 未认证请求被拒绝
func TestIntegrationAuthRequired(t *testing.T) {
	r := setupIntegrationServer(t)

	w := doReq(r, "GET", "/api/v1/accounts", nil, "")
	resp := parseResponse(t, w)
	if resp.Code != 401 {
		t.Fatalf("Expected 401 without token, got %d", resp.Code)
	}
}

// TestIntegrationAuthInvalidToken 无效 token 被拒绝
func TestIntegrationAuthInvalidToken(t *testing.T) {
	r := setupIntegrationServer(t)

	w := doReq(r, "GET", "/api/v1/accounts", nil, "wrong-token")
	resp := parseResponse(t, w)
	if resp.Code != 401 {
		t.Fatalf("Expected 401 with invalid token, got %d", resp.Code)
	}
}

// TestIntegrationE2EFlow 端到端流程：认证 → 添加帐号 → 查询列表 → 查询详情 → 创建分享 → 查询分享 → 删除帐号
func TestIntegrationE2EFlow(t *testing.T) {
	r := setupIntegrationServer(t)
	token := testAPIToken

	// Step 1: 查询空帐号列表
	w := doReq(r, "GET", "/api/v1/accounts", nil, token)
	resp := parseResponse(t, w)
	if resp.Code != 200 {
		t.Fatalf("Step 1 - List accounts failed: code %d, msg: %s", resp.Code, resp.Message)
	}
	var accounts []interface{}
	json.Unmarshal(resp.Data, &accounts)
	initialCount := len(accounts)

	// Step 2: 添加帐号
	createBody := map[string]interface{}{
		"provider_type": "integration_mock",
		"name":          "e2e-test-account",
		"credentials":   map[string]string{"cookie": "e2e-cookie-value"},
	}
	w = doReq(r, "POST", "/api/v1/accounts", createBody, token)
	resp = parseResponse(t, w)
	if resp.Code != 200 {
		t.Fatalf("Step 2 - Create account failed: code %d, msg: %s", resp.Code, resp.Message)
	}

	var createdAccount map[string]interface{}
	json.Unmarshal(resp.Data, &createdAccount)
	accountID := fmt.Sprintf("%.0f", createdAccount["id"].(float64))

	if createdAccount["name"] != "e2e-test-account" {
		t.Fatalf("Step 2 - Expected name 'e2e-test-account', got %v", createdAccount["name"])
	}
	if createdAccount["status"] != "active" {
		t.Fatalf("Step 2 - Expected status 'active', got %v", createdAccount["status"])
	}

	// Step 3: 查询帐号列表（应多一个）
	w = doReq(r, "GET", "/api/v1/accounts", nil, token)
	resp = parseResponse(t, w)
	json.Unmarshal(resp.Data, &accounts)
	if len(accounts) != initialCount+1 {
		t.Fatalf("Step 3 - Expected %d accounts, got %d", initialCount+1, len(accounts))
	}

	// Step 4: 查询帐号详情
	w = doReq(r, "GET", "/api/v1/accounts/"+accountID, nil, token)
	resp = parseResponse(t, w)
	if resp.Code != 200 {
		t.Fatalf("Step 4 - Get account failed: code %d", resp.Code)
	}

	// Step 5: 更新帐号
	updateBody := map[string]interface{}{
		"name": "e2e-updated-name",
	}
	w = doReq(r, "PUT", "/api/v1/accounts/"+accountID, updateBody, token)
	resp = parseResponse(t, w)
	if resp.Code != 200 {
		t.Fatalf("Step 5 - Update account failed: code %d, msg: %s", resp.Code, resp.Message)
	}
	var updatedAccount map[string]interface{}
	json.Unmarshal(resp.Data, &updatedAccount)
	if updatedAccount["name"] != "e2e-updated-name" {
		t.Fatalf("Step 5 - Expected updated name, got %v", updatedAccount["name"])
	}

	// Step 6: 创建分享
	var aid float64
	fmt.Sscanf(accountID, "%f", &aid)
	shareBody := map[string]interface{}{
		"account_id":  aid,
		"file_ids":    []string{"file-e2e-1", "file-e2e-2"},
		"password":    "share-pwd",
		"expire_days": 30,
	}
	w = doReq(r, "POST", "/api/v1/shares", shareBody, token)
	resp = parseResponse(t, w)
	if resp.Code != 200 {
		t.Fatalf("Step 6 - Create share failed: code %d, msg: %s", resp.Code, resp.Message)
	}
	var share map[string]interface{}
	json.Unmarshal(resp.Data, &share)
	shareID := fmt.Sprintf("%.0f", share["id"].(float64))
	if share["share_url"] == nil || share["share_url"] == "" {
		t.Fatal("Step 6 - Expected non-empty share_url")
	}

	// Step 7: 查询分享列表
	w = doReq(r, "GET", "/api/v1/shares", nil, token)
	resp = parseResponse(t, w)
	if resp.Code != 200 {
		t.Fatalf("Step 7 - List shares failed: code %d", resp.Code)
	}

	// Step 8: 查询分享详情
	w = doReq(r, "GET", "/api/v1/shares/"+shareID, nil, token)
	resp = parseResponse(t, w)
	if resp.Code != 200 {
		t.Fatalf("Step 8 - Get share failed: code %d", resp.Code)
	}

	// Step 9: 删除帐号
	w = doReq(r, "DELETE", "/api/v1/accounts/"+accountID, nil, token)
	resp = parseResponse(t, w)
	if resp.Code != 200 {
		t.Fatalf("Step 9 - Delete account failed: code %d", resp.Code)
	}

	// Step 10: 确认帐号已删除
	w = doReq(r, "GET", "/api/v1/accounts/"+accountID, nil, token)
	resp = parseResponse(t, w)
	if resp.Code != 404 {
		t.Fatalf("Step 10 - Expected 404 after delete, got %d", resp.Code)
	}
}

// TestIntegrationProviderList 查询 provider 列表
func TestIntegrationProviderList(t *testing.T) {
	r := setupIntegrationServer(t)

	w := doReq(r, "GET", "/api/v1/providers", nil, testAPIToken)
	resp := parseResponse(t, w)
	if resp.Code != 200 {
		t.Fatalf("Expected code 200, got %d", resp.Code)
	}

	var providers []map[string]interface{}
	json.Unmarshal(resp.Data, &providers)

	found := false
	for _, p := range providers {
		if p["name"] == "integration_mock" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("Expected integration_mock provider in list")
	}
}
