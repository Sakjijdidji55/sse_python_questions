package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"sysu-question-platform/internal/config"
	"sysu-question-platform/internal/handler"
	"sysu-question-platform/internal/middleware"
)

// SetupRouter 设置路由
func SetupRouter() *gin.Engine {
	// 设置Gin模式
	gin.SetMode(config.AppConfig.Server.Mode)

	r := gin.New()

	// 添加中间件
	r.Use(middleware.LoggerMiddleware())
	r.Use(middleware.ErrorHandlerMiddleware())
	r.Use(middleware.RequestIDMiddleware())
	r.Use(middleware.CORSMiddleware())
	r.Use(middleware.GlobalRateLimit())

	// 404和405处理
	r.NoRoute(middleware.NotFoundHandler())
	r.NoMethod(middleware.MethodNotAllowedHandler())

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
			"message": "服务正常运行",
		})
	})

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	// 静态文件服务
	r.Static("/static", "./static")
	r.StaticFile("/favicon.ico", "./static/favicon.ico")

	// 创建处理器实例
	authHandler := handler.NewAuthHandler()
	userHandler := handler.NewUserHandler()
	questionHandler := handler.NewQuestionHandler()

	// API路由组
	api := r.Group("/api")
	{
		// v1版本API
		v1 := api.Group("/v1")
		{
			// 认证相关路由（不需要认证）
			auth := v1.Group("/auth")
			{
				auth.POST("/register", authHandler.Register)
				auth.POST("/login", authHandler.Login)
				auth.POST("/send-verification-code", middleware.EmailRateLimit(), authHandler.SendVerificationCode)
				auth.POST("/reset-password", authHandler.ResetPassword)
			}

			// 需要认证的认证路由
			authProtected := v1.Group("/auth")
			authProtected.Use(middleware.AuthMiddleware())
			{
				authProtected.POST("/logout", authHandler.Logout)
				authProtected.POST("/change-password", authHandler.ChangePassword)
			}

			// 用户相关路由
			users := v1.Group("/users")
			{
				users.GET("/ranking", userHandler.GetUserRanking)
				users.GET("/:id/profile", userHandler.GetProfile)
				users.GET("/:id/avatar", userHandler.GetUserAvatar)
			}

			// 需要认证的用户路由
			usersProtected := v1.Group("/users")
			usersProtected.Use(middleware.AuthMiddleware())
			{
				usersProtected.PUT("/:id/profile", userHandler.UpdateProfile)
				usersProtected.GET("/:id/submissions", userHandler.GetUserSubmissions)
				usersProtected.GET("/user_info", userHandler.GetUserInfo)
			}

			// 题目相关路由（可选认证）
			questions := v1.Group("/questions")
			questions.Use(middleware.OptionalAuthMiddleware())
			{
				questions.POST("/", questionHandler.GetQuestions)  // 支持POST方式获取题目列表
				questions.GET("/", questionHandler.GetQuestions)   // 支持GET方式获取题目列表
				questions.GET("/:id", questionHandler.GetQuestion)
			}

			// 需要认证的题目路由
			questionsProtected := v1.Group("/questions")
			questionsProtected.Use(middleware.AuthMiddleware())
			{
				// 教师和管理员权限
				questionsProtected.POST("/create", middleware.RequireTeacher(), questionHandler.CreateQuestion)
				questionsProtected.PUT("/:id", middleware.RequireTeacher(), questionHandler.UpdateQuestion)
				questionsProtected.DELETE("/:id", middleware.RequireTeacher(), questionHandler.DeleteQuestion)
			}

			// 标签相关路由
			tags := v1.Group("/tags")
			{
				tags.GET("/", func(c *gin.Context) {
					// 获取所有标签
					c.JSON(http.StatusOK, gin.H{
						"code": 200,
						"data": []gin.H{
							{"id": 1, "name": "array", "display_name": "数组", "color": "#10B981"},
							{"id": 2, "name": "string", "display_name": "字符串", "color": "#3B82F6"},
							{"id": 3, "name": "dp", "display_name": "动态规划", "color": "#8B5CF6"},
							{"id": 4, "name": "tree", "display_name": "树", "color": "#F59E0B"},
							{"id": 5, "name": "graph", "display_name": "图论", "color": "#EF4444"},
							{"id": 6, "name": "union", "display_name": "并查集", "color": "#06B6D4"},
							{"id": 7, "name": "hash", "display_name": "哈希表", "color": "#84CC16"},
							{"id": 8, "name": "stack", "display_name": "栈", "color": "#F97316"},
							{"id": 9, "name": "queue", "display_name": "队列", "color": "#EC4899"},
							{"id": 10, "name": "dfs", "display_name": "深度优先搜索", "color": "#6366F1"},
							{"id": 11, "name": "bfs", "display_name": "广度优先搜索", "color": "#14B8A6"},
							{"id": 12, "name": "binary", "display_name": "二分查找", "color": "#A855F7"},
							{"id": 13, "name": "sort", "display_name": "排序", "color": "#D946EF"},
							{"id": 14, "name": "greedy", "display_name": "贪心", "color": "#22C55E"},
							{"id": 15, "name": "backtrack", "display_name": "回溯", "color": "#F43F5E"},
						},
					})
				})
			}

			// 兼容旧API的路由
			v1.GET("/check_login", middleware.OptionalAuthMiddleware(), authHandler.CheckLogin)
			v1.POST("/Getquestion", middleware.OptionalAuthMiddleware(), questionHandler.GetQuestions)
			v1.GET("/avatar/:id", userHandler.GetUserAvatar)
			v1.GET("/user_info", middleware.AuthMiddleware(), userHandler.GetUserInfo)
			v1.POST("/logout", middleware.AuthMiddleware(), authHandler.Logout)
			v1.POST("/VerificateCode", middleware.EmailRateLimit(), authHandler.SendVerificationCode)
		}

		// 兼容旧版本路由
		api.GET("/check_login", middleware.OptionalAuthMiddleware(), authHandler.CheckLogin)
		api.POST("/v1/Getquestion", middleware.OptionalAuthMiddleware(), questionHandler.GetQuestions)
		api.GET("/v1/avatar/:id", userHandler.GetUserAvatar)
		api.GET("/v1/user_info", middleware.AuthMiddleware(), userHandler.GetUserInfo)
		api.POST("/v1/logout", middleware.AuthMiddleware(), authHandler.Logout)
		api.POST("/v1/VerificateCode", middleware.EmailRateLimit(), authHandler.SendVerificationCode)
	}

	return r
}

// CORSPreflightHandler 处理CORS预检请求
func CORSPreflightHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method == "OPTIONS" {
			c.Header("Access-Control-Allow-Origin", "*")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization")
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}