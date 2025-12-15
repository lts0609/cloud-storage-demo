package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Response 统一响应结构
type Response struct {
	// Code 响应码（0表示成功）
	Code int `json:"code"`

	// Message 响应消息
	Message string `json:"message"`

	// Data 响应数据
	Data interface{} `json:"data,omitempty"`
}

// SuccessResponse 成功响应
//
// 参数:
//   - c: Gin上下文
//   - data: 响应数据
func SuccessResponse(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
		Data:    data,
	})
}

// ErrorResponse 错误响应
//
// 参数:
//   - c: Gin上下文
//   - statusCode: HTTP状态码
//   - code: 业务错误码
//   - message: 错误消息
func ErrorResponse(c *gin.Context, statusCode int, code string, message string) {
	c.JSON(statusCode, Response{
		Code:    -1,
		Message: code + ": " + message,
		Data:    nil,
	})
}
