package utils

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Response 统一响应结构
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// 响应状态码常量
const (
	CodeSuccess              = 200
	CodeBadRequest          = 400
	CodeUnauthorized        = 401
	CodeForbidden           = 403
	CodeNotFound            = 404
	CodeConflict            = 409
	CodeUnprocessableEntity = 422
	CodeInternalServerError = 500
)

// Success 成功响应
func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:    CodeSuccess,
		Message: "操作成功",
		Data:    data,
	})
}

// SuccessWithMessage 带消息的成功响应
func SuccessWithMessage(c *gin.Context, message string, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:    CodeSuccess,
		Message: message,
		Data:    data,
	})
}

// Error 错误响应
func Error(c *gin.Context, code int, message string) {
	var httpStatus int
	switch code {
	case CodeBadRequest:
		httpStatus = http.StatusBadRequest
	case CodeUnauthorized:
		httpStatus = http.StatusUnauthorized
	case CodeForbidden:
		httpStatus = http.StatusForbidden
	case CodeNotFound:
		httpStatus = http.StatusNotFound
	case CodeConflict:
		httpStatus = http.StatusConflict
	case CodeUnprocessableEntity:
		httpStatus = http.StatusUnprocessableEntity
	case CodeInternalServerError:
		httpStatus = http.StatusInternalServerError
	default:
		httpStatus = http.StatusInternalServerError
	}

	c.JSON(httpStatus, Response{
		Code:    code,
		Message: message,
	})
}

// BadRequest 400错误响应
func BadRequest(c *gin.Context, message string) {
	Error(c, CodeBadRequest, message)
}

// Unauthorized 401错误响应
func Unauthorized(c *gin.Context, message string) {
	if message == "" {
		message = "未授权访问"
	}
	Error(c, CodeUnauthorized, message)
}

// Forbidden 403错误响应
func Forbidden(c *gin.Context, message string) {
	if message == "" {
		message = "禁止访问"
	}
	Error(c, CodeForbidden, message)
}

// NotFound 404错误响应
func NotFound(c *gin.Context, message string) {
	if message == "" {
		message = "资源不存在"
	}
	Error(c, CodeNotFound, message)
}

// Conflict 409错误响应
func Conflict(c *gin.Context, message string) {
	Error(c, CodeConflict, message)
}

// UnprocessableEntity 422错误响应
func UnprocessableEntity(c *gin.Context, message string) {
	Error(c, CodeUnprocessableEntity, message)
}

// InternalServerError 500错误响应
func InternalServerError(c *gin.Context, message string) {
	if message == "" {
		message = "服务器内部错误"
	}
	Error(c, CodeInternalServerError, message)
}

// ValidationError 参数验证错误响应
func ValidationError(c *gin.Context, message string) {
	if message == "" {
		message = "参数验证失败"
	}
	Error(c, CodeUnprocessableEntity, message)
}

// AuthError 认证错误响应
func AuthError(c *gin.Context, message string) {
	if message == "" {
		message = "认证失败"
	}
	Error(c, CodeUnauthorized, message)
}

// PermissionError 权限错误响应
func PermissionError(c *gin.Context, message string) {
	if message == "" {
		message = "权限不足"
	}
	Error(c, CodeForbidden, message)
}