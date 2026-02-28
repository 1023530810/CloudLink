package httputil

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"time"
)

// ClientConfig HTTP 客户端配置
type ClientConfig struct {
	Timeout      time.Duration
	UserAgent    string
	ProxyURL     string
	MaxRetries   int
	RetryBackoff time.Duration
}

// DefaultConfig 默认配置
func DefaultConfig() *ClientConfig {
	return &ClientConfig{
		Timeout:      30 * time.Second,
		UserAgent:    "CloudLink/1.0",
		MaxRetries:   3,
		RetryBackoff: 1 * time.Second,
	}
}

// Client HTTP 客户端包装
type Client struct {
	client *http.Client
	config *ClientConfig
}

// NewClient 创建新的 HTTP 客户端
func NewClient(cfg *ClientConfig) *Client {
	if cfg == nil {
		cfg = DefaultConfig()
	}

	// 创建 Cookie Jar
	jar, _ := cookiejar.New(nil)

	// 创建传输层
	transport := &http.Transport{
		Dial: (&net.Dialer{
			Timeout:   cfg.Timeout,
			KeepAlive: 30 * time.Second,
		}).Dial,
		TLSHandshakeTimeout: cfg.Timeout,
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 10,
	}

	// 配置代理
	if cfg.ProxyURL != "" {
		if proxyURL, err := url.Parse(cfg.ProxyURL); err == nil {
			transport.Proxy = http.ProxyURL(proxyURL)
		}
	} else if proxyURL := os.Getenv("HTTP_PROXY"); proxyURL != "" {
		if u, err := url.Parse(proxyURL); err == nil {
			transport.Proxy = http.ProxyURL(u)
		}
	}

	httpClient := &http.Client{
		Timeout:   cfg.Timeout,
		Transport: transport,
		Jar:       jar,
	}

	return &Client{
		client: httpClient,
		config: cfg,
	}
}

// Do 执行 HTTP 请求，带重试机制
func (c *Client) Do(ctx context.Context, req *http.Request) (*http.Response, error) {
	var resp *http.Response
	var err error

	for attempt := 0; attempt < c.config.MaxRetries; attempt++ {
		resp, err = c.client.Do(req.WithContext(ctx))
		if err == nil && resp.StatusCode < 500 {
			return resp, nil
		}

		if attempt < c.config.MaxRetries-1 {
			backoff := c.config.RetryBackoff * time.Duration(1<<uint(attempt))
			select {
			case <-time.After(backoff):
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}
	}

	return resp, err
}

// Get 发送 GET 请求
func (c *Client) Get(ctx context.Context, url string) (*http.Response, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", c.config.UserAgent)
	return c.Do(ctx, req)
}

// Post 发送 POST 请求
func (c *Client) Post(ctx context.Context, url string, contentType string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequest("POST", url, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", c.config.UserAgent)
	req.Header.Set("Content-Type", contentType)
	return c.Do(ctx, req)
}

// PostJSON 发送 JSON POST 请求
func (c *Client) PostJSON(ctx context.Context, url string, data interface{}) (*http.Response, error) {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	return c.Post(ctx, url, "application/json", bytes.NewReader(jsonData))
}

// GetJSON 发送 GET 请求并解析 JSON 响应
func (c *Client) GetJSON(ctx context.Context, url string, result interface{}) error {
	resp, err := c.Get(ctx, url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("http status %d", resp.StatusCode)
	}

	return json.NewDecoder(resp.Body).Decode(result)
}

// PostJSONWithResult 发送 JSON POST 请求并解析 JSON 响应
func (c *Client) PostJSONWithResult(ctx context.Context, url string, data interface{}, result interface{}) error {
	resp, err := c.PostJSON(ctx, url, data)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("http status %d: %s", resp.StatusCode, string(body))
	}

	return json.NewDecoder(resp.Body).Decode(result)
}

// SetHeader 设置请求头
func (c *Client) SetHeader(key, value string) {
	// 这个方法用于全局设置，但 http.Client 不支持全局头
	// 建议在每个请求中单独设置
}

// Close 关闭客户端
func (c *Client) Close() error {
	c.client.CloseIdleConnections()
	return nil
}
