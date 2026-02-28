package handles

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/OpenListTeam/CloudLink/server/middlewares"
	"github.com/gin-gonic/gin"
)

func setupShareRouter(t *testing.T) *gin.Engine {
	t.Helper()
	// setupTestEnv 已在 account_test.go 中定义，会初始化 DB 和 mock provider
	setupTestEnv(t)

	// 追加 share 路由（setupTestEnv 已注册 account 路由，这里补充 share）
	// 由于 setupTestEnv 返回的 router 没有 share 路由，需要重建
	router := gin.New()
	api := router.Group("/api/v1")
	api.Use(middlewares.Auth())
	{
		api.POST("/accounts", CreateAccount)
		api.GET("/accounts", ListAccounts)
		api.GET("/accounts/:id", GetAccount)
		api.PUT("/accounts/:id", UpdateAccount)
		api.DELETE("/accounts/:id", DeleteAccount)
		api.POST("/shares", CreateShare)
		api.GET("/shares", ListShares)
		api.GET("/shares/:id", GetShare)
	}
	return router
}

// createTestAccount 创建测试帐号并返回 ID
func createTestAccount(t *testing.T, r *gin.Engine) string {
	t.Helper()
	body := map[string]interface{}{
		"provider_type": "mock",
		"name":          "share-test-account",
		"credentials":   map[string]string{"cookie": "test-cookie"},
	}
	w := doRequest(r, "POST", "/api/v1/accounts", body)
	resp := parseResp(t, w)
	if resp.Code != 200 {
		t.Fatalf("Failed to create test account: %s", resp.Message)
	}
	var account map[string]interface{}
	json.Unmarshal(resp.Data, &account)
	return fmt.Sprintf("%.0f", account["id"].(float64))
}

func TestCreateShare(t *testing.T) {
	r := setupShareRouter(t)
	accountID := createTestAccount(t, r)

	var aid float64
	fmt.Sscanf(accountID, "%f", &aid)

	body := map[string]interface{}{
		"account_id":  aid,
		"file_ids":    []string{"file1", "file2"},
		"password":    "1234",
		"expire_days": 7,
	}

	w := doRequest(r, "POST", "/api/v1/shares", body)
	resp := parseResp(t, w)

	if resp.Code != 200 {
		t.Fatalf("Expected code 200, got %d: %s", resp.Code, resp.Message)
	}

	var share map[string]interface{}
	if err := json.Unmarshal(resp.Data, &share); err != nil {
		t.Fatalf("Failed to parse share data: %v", err)
	}
	if share["share_url"] == nil || share["share_url"] == "" {
		t.Fatal("Expected non-empty share_url")
	}
}

func TestCreateShareAccountNotFound(t *testing.T) {
	r := setupShareRouter(t)

	body := map[string]interface{}{
		"account_id": 99999,
		"file_ids":   []string{"file1"},
	}

	w := doRequest(r, "POST", "/api/v1/shares", body)
	resp := parseResp(t, w)

	if resp.Code != 404 {
		t.Fatalf("Expected code 404, got %d: %s", resp.Code, resp.Message)
	}
}

func TestCreateShareMissingFields(t *testing.T) {
	r := setupShareRouter(t)

	// 缺少 file_ids
	body := map[string]interface{}{
		"account_id": 1,
	}

	w := doRequest(r, "POST", "/api/v1/shares", body)
	resp := parseResp(t, w)

	if resp.Code != 400 {
		t.Fatalf("Expected code 400, got %d", resp.Code)
	}
}

func TestListShares(t *testing.T) {
	r := setupShareRouter(t)
	accountID := createTestAccount(t, r)

	var aid float64
	fmt.Sscanf(accountID, "%f", &aid)

	// 创建两个分享
	for i := 0; i < 2; i++ {
		body := map[string]interface{}{
			"account_id": aid,
			"file_ids":   []string{fmt.Sprintf("file-%d", i)},
		}
		doRequest(r, "POST", "/api/v1/shares", body)
	}

	w := doRequest(r, "GET", "/api/v1/shares", nil)
	resp := parseResp(t, w)

	if resp.Code != 200 {
		t.Fatalf("Expected code 200, got %d", resp.Code)
	}

	var data map[string]interface{}
	if err := json.Unmarshal(resp.Data, &data); err != nil {
		t.Fatalf("Failed to parse shares list: %v", err)
	}

	items, ok := data["items"].([]interface{})
	if !ok {
		t.Fatal("Expected 'items' array in response")
	}
	if len(items) < 2 {
		t.Fatalf("Expected at least 2 shares, got %d", len(items))
	}
}

func TestGetShare(t *testing.T) {
	r := setupShareRouter(t)
	accountID := createTestAccount(t, r)

	var aid float64
	fmt.Sscanf(accountID, "%f", &aid)

	// 创建分享
	body := map[string]interface{}{
		"account_id": aid,
		"file_ids":   []string{"file-get"},
	}
	w := doRequest(r, "POST", "/api/v1/shares", body)
	resp := parseResp(t, w)
	var share map[string]interface{}
	json.Unmarshal(resp.Data, &share)
	shareID := fmt.Sprintf("%.0f", share["id"].(float64))

	// 获取分享
	w = doRequest(r, "GET", "/api/v1/shares/"+shareID, nil)
	resp = parseResp(t, w)

	if resp.Code != 200 {
		t.Fatalf("Expected code 200, got %d", resp.Code)
	}
}

func TestGetShareNotFound(t *testing.T) {
	r := setupShareRouter(t)

	w := doRequest(r, "GET", "/api/v1/shares/99999", nil)
	resp := parseResp(t, w)

	if resp.Code != 404 {
		t.Fatalf("Expected code 404, got %d", resp.Code)
	}
}

func TestGetShareInvalidID(t *testing.T) {
	r := setupShareRouter(t)

	w := doRequest(r, "GET", "/api/v1/shares/abc", nil)
	resp := parseResp(t, w)

	if resp.Code != 400 {
		t.Fatalf("Expected code 400, got %d", resp.Code)
	}
}

func TestListSharesWithFilter(t *testing.T) {
	r := setupShareRouter(t)
	accountID := createTestAccount(t, r)

	var aid float64
	fmt.Sscanf(accountID, "%f", &aid)

	body := map[string]interface{}{
		"account_id": aid,
		"file_ids":   []string{"filter-file"},
	}
	doRequest(r, "POST", "/api/v1/shares", body)

	// 按 provider_type 筛选
	req := httptest.NewRequest("GET", "/api/v1/shares?provider_type=mock", nil)
	req.Header.Set("Authorization", "test-token-for-handles")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	resp := parseResp(t, w)
	if resp.Code != 200 {
		t.Fatalf("Expected code 200, got %d", resp.Code)
	}
}
