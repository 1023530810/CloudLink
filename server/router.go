package server

import (
	"io/fs"
	"net/http"
	"strings"

	"github.com/OpenListTeam/CloudLink/server/handles"
	"github.com/OpenListTeam/CloudLink/server/middlewares"
	"github.com/OpenListTeam/CloudLink/web"
	"github.com/gin-gonic/gin"
)

// InitRouter 初始化路由
func InitRouter(e *gin.Engine) {
	// API v1 路由组，挂载认证中间件
	apiV1 := e.Group("/api/v1")
	apiV1.Use(middlewares.Auth())
	{
		// 帐号管理
		apiV1.POST("/accounts", handles.CreateAccount)
		apiV1.GET("/accounts", handles.ListAccounts)
		apiV1.GET("/accounts/:id", handles.GetAccount)
		apiV1.PUT("/accounts/:id", handles.UpdateAccount)
		apiV1.DELETE("/accounts/:id", handles.DeleteAccount)
		apiV1.POST("/accounts/:id/test", handles.TestConnection)

		// Provider 列表
		apiV1.GET("/providers", handles.ListProviders)

		// 分享管理
		apiV1.POST("/shares", handles.CreateShare)
		apiV1.GET("/shares", handles.ListShares)
		apiV1.GET("/shares/:id", handles.GetShare)
		// 扫码登录
		apiV1.POST("/accounts/qr/start", handles.StartQRLogin)
		apiV1.GET("/accounts/qr/status/:session_id", handles.QRLoginStatus)
	}
}

// InitFrontend 初始化前端静态文件服务和 SPA 路由兜底
func InitFrontend(e *gin.Engine) {
	distFS, err := web.DistFS()
	if err != nil {
		return
	}

	// 静态文件服务
	fileServer := http.FileServer(http.FS(distFS))

	// NoRoute 处理：非 API/Swagger 路径返回前端 SPA
	e.NoRoute(func(c *gin.Context) {
		path := c.Request.URL.Path

		// API 和 Swagger 路径不走前端兜底
		if strings.HasPrefix(path, "/api/") || strings.HasPrefix(path, "/swagger/") {
			c.JSON(404, gin.H{"error": "not found"})
			return
		}

		// 尝试提供静态文件
		if file, err := distFS.Open(strings.TrimPrefix(path, "/")); err == nil {
			file.Close()
			fileServer.ServeHTTP(c.Writer, c.Request)
			return
		}

		// SPA 兜底：返回 index.html
		indexFile, err := fs.ReadFile(distFS, "index.html")
		if err != nil {
			c.JSON(500, gin.H{"error": "frontend not available"})
			return
		}
		c.Data(http.StatusOK, "text/html; charset=utf-8", indexFile)
	})
}
