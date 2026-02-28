package main

// @title CloudLink API
// @version 0.1.0
// @description CloudLink 是一个轻量级的多云存储聚合服务，提供统一的 API 接口来管理和访问多个云存储服务。
// @termsOfService https://github.com/OpenListTeam/CloudLink

// @contact.name API Support
// @contact.url https://github.com/OpenListTeam/CloudLink/issues

// @license.name AGPL-3.0
// @license.url https://www.gnu.org/licenses/agpl-3.0.html

// @host localhost:5247
// @BasePath /

// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name X-API-Token

import (
	"fmt"
	"log"
	"os"

	_ "github.com/OpenListTeam/CloudLink/docs"
	"github.com/OpenListTeam/CloudLink/internal/db"
	_ "github.com/OpenListTeam/CloudLink/providers/aliyun"
	_ "github.com/OpenListTeam/CloudLink/providers/baidu"
	_ "github.com/OpenListTeam/CloudLink/providers/lanzou"
	_ "github.com/OpenListTeam/CloudLink/providers/p115"
	_ "github.com/OpenListTeam/CloudLink/providers/pan123"
	_ "github.com/OpenListTeam/CloudLink/providers/quark"
	_ "github.com/OpenListTeam/CloudLink/providers/tianyi"
	"github.com/OpenListTeam/CloudLink/server"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func main() {
	// 加载 .env 文件
	_ = godotenv.Load()

	// 初始化数据库
	dbPath := os.Getenv("DATABASE_PATH")
	if dbPath == "" {
		dbPath = "cloudlink.db"
	}
	if err := db.InitDB(dbPath); err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}
	// 获取配置
	port := os.Getenv("PORT")
	if port == "" {
		port = "5247"
	}

	// 创建 Gin 引擎
	router := gin.Default()

	// 健康检查路由
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"service": "CloudLink",
		})
	})

	// API 版本路由
	router.GET("/api/v1/version", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"version": "0.1.0",
			"service": "CloudLink",
		})
	})

	// 初始化 API 路由
	server.InitRouter(router)

	// Swagger 文档路由
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	// 初始化前端静态文件服务和 SPA 路由兜底
	server.InitFrontend(router)

	// 启动服务
	addr := fmt.Sprintf(":%s", port)
	log.Printf("CloudLink 服务启动在 %s", addr)
	if err := router.Run(addr); err != nil {
		log.Fatalf("启动失败: %v", err)
	}
}
