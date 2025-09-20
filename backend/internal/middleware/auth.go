package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"sysu-question-platform/internal/model"
	"sysu-question-platform/pkg/database"
	"sysu-question-platform/pkg/utils"
)

// AuthMiddleware JWT认证中间件
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := extractToken(c)
		if token == "" {
			utils.Unauthorized(c, "缺少认证token")
			c.Abort()
			return
		}

		claims, err := utils.ParseToken(token)
		if err != nil {
			utils.Unauthorized(c, "无效的token")
			c.Abort()
			return
		}

		// 验证用户是否存在且状态正常
		var user model.User
		if err := database.GetDB().First(&user, claims.UserID).Error; err != nil {
			utils.Unauthorized(c, "用户不存在")
			c.Abort()
			return
		}

		if !user.IsActive() {
			utils.Unauthorized(c, "用户账户已被禁用")
			c.Abort()
			return
		}

		// 将用户信息存储到上下文中
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("role", claims.Role)
		c.Set("user", user)

		c.Next()
	}
}

// OptionalAuthMiddleware 可选的JWT认证中间件
func OptionalAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := extractToken(c)
		if token != "" {
			claims, err := utils.ParseToken(token)
			if err == nil {
				var user model.User
				if database.GetDB().First(&user, claims.UserID).Error == nil && user.IsActive() {
					c.Set("user_id", claims.UserID)
					c.Set("username", claims.Username)
					c.Set("role", claims.Role)
					c.Set("user", user)
					c.Set("is_authenticated", true)
				}
			}
		}
		
		if _, exists := c.Get("is_authenticated"); !exists {
			c.Set("is_authenticated", false)
		}

		c.Next()
	}
}

// RequireRole 角色权限中间件
func RequireRole(roles ...model.UserRole) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, exists := c.Get("user")
		if !exists {
			utils.Unauthorized(c, "请先登录")
			c.Abort()
			return
		}

		userModel, ok := user.(model.User)
		if !ok {
			utils.InternalServerError(c, "用户信息获取失败")
			c.Abort()
			return
		}

		hasPermission := false
		for _, role := range roles {
			if userModel.Role == role {
				hasPermission = true
				break
			}
		}

		if !hasPermission {
			utils.Forbidden(c, "权限不足")
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequireAdmin 管理员权限中间件
func RequireAdmin() gin.HandlerFunc {
	return RequireRole(model.RoleAdmin)
}

// RequireTeacher 教师权限中间件
func RequireTeacher() gin.HandlerFunc {
	return RequireRole(model.RoleTeacher, model.RoleAdmin)
}

// extractToken 从请求中提取token
func extractToken(c *gin.Context) string {
	// 从Authorization头部获取token
	authHeader := c.GetHeader("Authorization")
	if authHeader != "" {
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) == 2 && parts[0] == "Bearer" {
			return parts[1]
		}
	}

	// 从查询参数获取token
	if token := c.Query("token"); token != "" {
		return token
	}

	// 从Cookie获取token
	if token, err := c.Cookie("token"); err == nil && token != "" {
		return token
	}

	return ""
}

// GetCurrentUser 获取当前用户
func GetCurrentUser(c *gin.Context) (*model.User, bool) {
	user, exists := c.Get("user")
	if !exists {
		return nil, false
	}

	userModel, ok := user.(model.User)
	if !ok {
		return nil, false
	}

	return &userModel, true
}

// GetCurrentUserID 获取当前用户ID
func GetCurrentUserID(c *gin.Context) (uint, bool) {
	userID, exists := c.Get("user_id")
	if !exists {
		return 0, false
	}

	id, ok := userID.(uint)
	if !ok {
		return 0, false
	}

	return id, true
}

// IsAuthenticated 检查是否已认证
func IsAuthenticated(c *gin.Context) bool {
	authenticated, exists := c.Get("is_authenticated")
	if !exists {
		return false
	}

	isAuth, ok := authenticated.(bool)
	return ok && isAuth
}