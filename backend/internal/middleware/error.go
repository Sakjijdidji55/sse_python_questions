package middleware

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"sysu-question-platform/pkg/utils"
)

// ErrorHandlerMiddleware 全局错误处理中间件
func ErrorHandlerMiddleware() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, err interface{}) {
		// 记录错误日志
		log.Printf("Panic recovered: %v", err)
		
		// 返回500错误
		if !c.IsAborted() {
			utils.InternalServerError(c, "服务器内部错误")
		}
		
		c.AbortWithStatus(http.StatusInternalServerError)
	})
}

// NotFoundHandler 404处理
func NotFoundHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		utils.NotFound(c, "接口不存在")
	}
}

// MethodNotAllowedHandler 405处理
func MethodNotAllowedHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		utils.Error(c, http.StatusMethodNotAllowed, "请求方法不允许")
	}
}