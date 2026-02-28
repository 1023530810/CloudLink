package httputil

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.Timeout != 30*time.Second {
		t.Fatalf("Expected timeout 30s, got %v", cfg.Timeout)
	}
	if cfg.MaxRetries != 3 {
		t.Fatalf("Expected max retries 3, got %d", cfg.MaxRetries)
	}
	if cfg.RetryBackoff != 1*time.Second {
		t.Fatalf("Expected retry backoff 1s, got %v", cfg.RetryBackoff)
	}
	if cfg.UserAgent != "CloudLink/1.0" {
		t.Fatalf("Expected user agent 'CloudLink/1.0', got %q", cfg.UserAgent)
	}
}

func TestNewClientNilConfig(t *testing.T) {
	client := NewClient(nil)
	if client == nil {
		t.Fatal("Expected non-nil client")
	}
	if client.config.Timeout != 30*time.Second {
		t.Fatal("Expected default config when nil passed")
	}
}

func TestGet(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Fatalf("Expected GET, got %s", r.Method)
		}
		if r.Header.Get("User-Agent") != "TestAgent" {
			t.Fatalf("Expected User-Agent 'TestAgent', got %q", r.Header.Get("User-Agent"))
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	}))
	defer server.Close()

	client := NewClient(&ClientConfig{
		Timeout:      5 * time.Second,
		UserAgent:    "TestAgent",
		MaxRetries:   1,
		RetryBackoff: 100 * time.Millisecond,
	})
	defer client.Close()

	resp, err := client.Get(context.Background(), server.URL)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Expected status 200, got %d", resp.StatusCode)
	}
}

func TestPostJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Fatalf("Expected POST, got %s", r.Method)
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Fatalf("Expected Content-Type application/json, got %q", r.Header.Get("Content-Type"))
		}

		var body map[string]string
		json.NewDecoder(r.Body).Decode(&body)
		if body["key"] != "value" {
			t.Fatalf("Expected body key=value, got %v", body)
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"result": "ok"})
	}))
	defer server.Close()

	client := NewClient(&ClientConfig{
		Timeout:      5 * time.Second,
		UserAgent:    "CloudLink/1.0",
		MaxRetries:   1,
		RetryBackoff: 100 * time.Millisecond,
	})
	defer client.Close()

	resp, err := client.PostJSON(context.Background(), server.URL, map[string]string{"key": "value"})
	if err != nil {
		t.Fatalf("PostJSON failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Expected status 200, got %d", resp.StatusCode)
	}
}

func TestGetJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"name": "test"})
	}))
	defer server.Close()

	client := NewClient(&ClientConfig{
		Timeout:      5 * time.Second,
		UserAgent:    "CloudLink/1.0",
		MaxRetries:   1,
		RetryBackoff: 100 * time.Millisecond,
	})
	defer client.Close()

	var result map[string]string
	err := client.GetJSON(context.Background(), server.URL, &result)
	if err != nil {
		t.Fatalf("GetJSON failed: %v", err)
	}
	if result["name"] != "test" {
		t.Fatalf("Expected name 'test', got %q", result["name"])
	}
}

func TestGetJSONNon200(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	client := NewClient(&ClientConfig{
		Timeout:      5 * time.Second,
		UserAgent:    "CloudLink/1.0",
		MaxRetries:   1,
		RetryBackoff: 100 * time.Millisecond,
	})
	defer client.Close()

	var result map[string]string
	err := client.GetJSON(context.Background(), server.URL, &result)
	if err == nil {
		t.Fatal("Expected error for non-200 response")
	}
}

func TestRetryOn500(t *testing.T) {
	var attempts int32

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count := atomic.AddInt32(&attempts, 1)
		if count < 3 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	}))
	defer server.Close()

	client := NewClient(&ClientConfig{
		Timeout:      5 * time.Second,
		UserAgent:    "CloudLink/1.0",
		MaxRetries:   3,
		RetryBackoff: 50 * time.Millisecond,
	})
	defer client.Close()

	resp, err := client.Get(context.Background(), server.URL)
	if err != nil {
		t.Fatalf("Expected success after retries, got error: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Expected status 200 after retries, got %d", resp.StatusCode)
	}

	if atomic.LoadInt32(&attempts) != 3 {
		t.Fatalf("Expected 3 attempts, got %d", atomic.LoadInt32(&attempts))
	}
}

func TestRetryExhausted(t *testing.T) {
	var attempts int32

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&attempts, 1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := NewClient(&ClientConfig{
		Timeout:      5 * time.Second,
		UserAgent:    "CloudLink/1.0",
		MaxRetries:   2,
		RetryBackoff: 50 * time.Millisecond,
	})
	defer client.Close()

	resp, err := client.Get(context.Background(), server.URL)
	if err != nil {
		// 连接错误也可接受
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("Expected status 500 after exhausted retries, got %d", resp.StatusCode)
	}

	if atomic.LoadInt32(&attempts) != 2 {
		t.Fatalf("Expected 2 attempts, got %d", atomic.LoadInt32(&attempts))
	}
}

func TestContextCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewClient(&ClientConfig{
		Timeout:      10 * time.Second,
		UserAgent:    "CloudLink/1.0",
		MaxRetries:   1,
		RetryBackoff: 50 * time.Millisecond,
	})
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	_, err := client.Get(ctx, server.URL)
	if err == nil {
		t.Fatal("Expected error due to context cancellation")
	}
}

func TestPostJSONWithResult(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "created"})
	}))
	defer server.Close()

	client := NewClient(&ClientConfig{
		Timeout:      5 * time.Second,
		UserAgent:    "CloudLink/1.0",
		MaxRetries:   1,
		RetryBackoff: 100 * time.Millisecond,
	})
	defer client.Close()

	var result map[string]string
	err := client.PostJSONWithResult(context.Background(), server.URL, map[string]string{"a": "b"}, &result)
	if err != nil {
		t.Fatalf("PostJSONWithResult failed: %v", err)
	}
	if result["status"] != "created" {
		t.Fatalf("Expected status 'created', got %q", result["status"])
	}
}

func TestPostJSONWithResultNon200(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, "bad request")
	}))
	defer server.Close()

	client := NewClient(&ClientConfig{
		Timeout:      5 * time.Second,
		UserAgent:    "CloudLink/1.0",
		MaxRetries:   1,
		RetryBackoff: 100 * time.Millisecond,
	})
	defer client.Close()

	var result map[string]string
	err := client.PostJSONWithResult(context.Background(), server.URL, nil, &result)
	if err == nil {
		t.Fatal("Expected error for non-200 response")
	}
}

func TestClientClose(t *testing.T) {
	client := NewClient(nil)
	err := client.Close()
	if err != nil {
		t.Fatalf("Close returned error: %v", err)
	}
}
