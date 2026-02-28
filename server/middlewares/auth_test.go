package middlewares

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.TestMode)
}

type respBody struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func setupAuthRouter() *gin.Engine {
	r := gin.New()
	r.Use(Auth())
	r.GET("/test", func(c *gin.Context) {
		c.JSON(200, gin.H{"code": 200, "message": "ok"})
	})
	return r
}

func TestAuthValidToken(t *testing.T) {
	os.Setenv("API_TOKEN", "test-secret-token")
	defer os.Unsetenv("API_TOKEN")

	r := setupAuthRouter()

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "test-secret-token")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d", w.Code)
	}

	var body respBody
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}
	if body.Code != 200 {
		t.Fatalf("Expected code 200, got %d", body.Code)
	}
}

func TestAuthMissingToken(t *testing.T) {
	os.Setenv("API_TOKEN", "test-secret-token")
	defer os.Unsetenv("API_TOKEN")

	r := setupAuthRouter()

	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	var body respBody
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}
	if body.Code != 401 {
		t.Fatalf("Expected code 401, got %d", body.Code)
	}
	if body.Message != "api token required" {
		t.Fatalf("Expected message 'api token required', got %q", body.Message)
	}
}

func TestAuthInvalidToken(t *testing.T) {
	os.Setenv("API_TOKEN", "correct-token")
	defer os.Unsetenv("API_TOKEN")

	r := setupAuthRouter()

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "wrong-token")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	var body respBody
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}
	if body.Code != 401 {
		t.Fatalf("Expected code 401, got %d", body.Code)
	}
	if body.Message != "invalid api token" {
		t.Fatalf("Expected message 'invalid api token', got %q", body.Message)
	}
}

func TestAuthEmptyServerToken(t *testing.T) {
	os.Unsetenv("API_TOKEN")

	r := setupAuthRouter()

	// 即使客户端发送空 token，也应该被拒绝（空 == 空 但 token=="" 先被拦截）
	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	var body respBody
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}
	if body.Code != 401 {
		t.Fatalf("Expected code 401, got %d", body.Code)
	}
}

func TestAuthTimingSafe(t *testing.T) {
	os.Setenv("API_TOKEN", "real-token-value")
	defer os.Unsetenv("API_TOKEN")

	r := setupAuthRouter()

	// 长度不同的 token 也应被拒绝
	tokens := []string{"r", "real", "real-token", "real-token-value-extra", "REAL-TOKEN-VALUE"}
	for _, tok := range tokens {
		req := httptest.NewRequest("GET", "/test", nil)
		req.Header.Set("Authorization", tok)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		var body respBody
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatalf("Failed to parse response for token %q: %v", tok, err)
		}
		if body.Code != 401 {
			t.Fatalf("Token %q should be rejected, got code %d", tok, body.Code)
		}
	}
}

func TestAuthBearerToken(t *testing.T) {
	os.Setenv("API_TOKEN", "test-secret-token")
	defer os.Unsetenv("API_TOKEN")
	
	r := setupAuthRouter()
	
	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "Bearer test-secret-token")
	w := httptest.NewRecorder()
	
	r.ServeHTTP(w, req)
	
	if w.Code != http.StatusOK {
		t.Fatalf("Expected status 200 for Bearer token, got %d", w.Code)
	}
	
	var body respBody
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}
	if body.Code != 200 {
		t.Fatalf("Expected code 200 for Bearer token, got %d", body.Code)
	}
}
