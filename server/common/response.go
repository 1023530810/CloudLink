package common

import (
	"github.com/gin-gonic/gin"
)

// Resp 统一响应结构体
type Resp[T any] struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    T      `json:"data"`
}

// SuccessResp 返回成功响应
func SuccessResp(c *gin.Context, data interface{}) {
	c.JSON(200, Resp[interface{}]{
		Code:    200,
		Message: "success",
		Data:    data,
	})
}

// ErrorResp 返回错误响应
func ErrorResp(c *gin.Context, code int, message string, data interface{}) {
	c.JSON(200, Resp[interface{}]{
		Code:    code,
		Message: message,
		Data:    data,
	})
	c.Abort()
}

// ErrorStrResp 返回错误响应（无 data）
func ErrorStrResp(c *gin.Context, code int, message string) {
	c.JSON(200, Resp[interface{}]{
		Code:    code,
		Message: message,
		Data:    nil,
	})
	c.Abort()
}
