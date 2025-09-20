package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"sysu-question-platform/internal/config"
	"sysu-question-platform/internal/middleware"
	"sysu-question-platform/internal/router"
	"sysu-question-platform/pkg/database"
)

func main() {
	// 加载配置
	if err := config.LoadConfig(); err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 初始化数据库
	if err := database.InitDB(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.CloseDB()

	// 启动速率限制清理任务
	middleware.StartRateLimitCleanup()

	// 创建上传目录
	if err := config.AppConfig.Upload.CreateUploadDir(); err != nil {
		log.Printf("Failed to create upload directory: %v", err)
	}

	// 设置路由
	r := router.SetupRouter()

	// 创建HTTP服务器
	server := &http.Server{
		Addr:           config.AppConfig.Server.GetServerAddr(),
		Handler:        r,
		ReadTimeout:    config.AppConfig.Server.Timeout,
		WriteTimeout:   config.AppConfig.Server.Timeout,
		IdleTimeout:    time.Second * 60,
		MaxHeaderBytes: 1 << 20, // 1MB
	}

	// 在goroutine中启动服务器
	go func() {
		log.Printf("Server starting on %s", server.Addr)
		log.Printf("Environment: %s", config.AppConfig.Server.Mode)
		
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// 优雅关闭
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	// 设置关闭超时
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}