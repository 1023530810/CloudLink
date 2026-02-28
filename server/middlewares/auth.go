package middlewares

import (
	"crypto/subtle"
	"os"
	"strings"

	"github.com/OpenListTeam/CloudLink/server/common"
	"github.com/gin-gonic/gin"
)

// Auth API Token 认证中间件
func Auth() func(c *gin.Context) {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		apiToken := os.Getenv("API_TOKEN")

		// 无 token
		if token == "" {
			common.ErrorStrResp(c, 401, "api token required")
			return
		}
		// 去掉 Bearer 前缀
		if strings.HasPrefix(token, "Bearer ") {
			token = strings.TrimPrefix(token, "Bearer ")
		}

		// 时间安全的 token 比较
		if subtle.ConstantTimeCompare([]byte(token), []byte(apiToken)) != 1 {
			common.ErrorStrResp(c, 401, "invalid api token")
			return
		}

		c.Next()
	}
}
