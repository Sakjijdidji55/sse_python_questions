package middleware

import (
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"sysu-question-platform/pkg/utils"
)

// 简单的内存存储的速率限制器
type RateLimiter struct {
	requests map[string][]time.Time
	mutex    sync.RWMutex
	limit    int
	window   time.Duration
}

// NewRateLimiter 创建速率限制器
func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		requests: make(map[string][]time.Time),
		limit:    limit,
		window:   window,
	}
}

// Allow 检查是否允许请求
func (rl *RateLimiter) Allow(key string) bool {
	rl.mutex.Lock()
	defer rl.mutex.Unlock()

	now := time.Now()
	windowStart := now.Add(-rl.window)

	// 获取该key的请求记录
	requests, exists := rl.requests[key]
	if !exists {
		requests = make([]time.Time, 0)
	}

	// 清理过期的请求记录
	var validRequests []time.Time
	for _, reqTime := range requests {
		if reqTime.After(windowStart) {
			validRequests = append(validRequests, reqTime)
		}
	}

	// 检查是否超过限制
	if len(validRequests) >= rl.limit {
		rl.requests[key] = validRequests
		return false
	}

	// 添加当前请求
	validRequests = append(validRequests, now)
	rl.requests[key] = validRequests
	return true
}

var (
	// 全局速率限制器
	globalLimiter = NewRateLimiter(100, time.Minute)     // 每分钟100次请求
	submitLimiter = NewRateLimiter(10, time.Minute)      // 提交限制：每分钟10次
	emailLimiter  = NewRateLimiter(5, time.Minute)       // 邮件限制：每分钟5次
)

// RateLimitMiddleware 通用速率限制中间件
func RateLimitMiddleware(limiter *RateLimiter, keyFunc func(*gin.Context) string) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := keyFunc(c)
		if !limiter.Allow(key) {
			utils.Error(c, 429, "请求过于频繁，请稍后再试")
			c.Abort()
			return
		}
		c.Next()
	}
}

// GlobalRateLimit 全局速率限制
func GlobalRateLimit() gin.HandlerFunc {
	return RateLimitMiddleware(globalLimiter, func(c *gin.Context) string {
		return c.ClientIP()
	})
}

// SubmissionRateLimit 提交速率限制
func SubmissionRateLimit() gin.HandlerFunc {
	return RateLimitMiddleware(submitLimiter, func(c *gin.Context) string {
		userID, exists := c.Get("user_id")
		if exists {
			return fmt.Sprintf("user_%v", userID)
		}
		return c.ClientIP()
	})
}

// EmailRateLimit 邮件发送速率限制
func EmailRateLimit() gin.HandlerFunc {
	return RateLimitMiddleware(emailLimiter, func(c *gin.Context) string {
		// 优先使用邮箱作为key
		var request struct {
			Email string `json:"email"`
		}
		if err := c.ShouldBindJSON(&request); err == nil && request.Email != "" {
			return fmt.Sprintf("email_%s", request.Email)
		}
		return c.ClientIP()
	})
}

// UserActionRateLimit 用户操作速率限制
func UserActionRateLimit(limit int, window time.Duration) gin.HandlerFunc {
	limiter := NewRateLimiter(limit, window)
	return RateLimitMiddleware(limiter, func(c *gin.Context) string {
		userID, exists := c.Get("user_id")
		if exists {
			return fmt.Sprintf("user_action_%v", userID)
		}
		return c.ClientIP()
	})
}

// IPRateLimit IP速率限制
func IPRateLimit(limit int, window time.Duration) gin.HandlerFunc {
	limiter := NewRateLimiter(limit, window)
	return RateLimitMiddleware(limiter, func(c *gin.Context) string {
		return c.ClientIP()
	})
}

// 清理过期记录的定时任务
func (rl *RateLimiter) cleanup() {
	ticker := time.NewTicker(time.Minute)
	go func() {
		for range ticker.C {
			rl.mutex.Lock()
			now := time.Now()
			windowStart := now.Add(-rl.window)

			for key, requests := range rl.requests {
				var validRequests []time.Time
				for _, reqTime := range requests {
					if reqTime.After(windowStart) {
						validRequests = append(validRequests, reqTime)
					}
				}
				
				if len(validRequests) == 0 {
					delete(rl.requests, key)
				} else {
					rl.requests[key] = validRequests
				}
			}
			rl.mutex.Unlock()
		}
	}()
}

// StartCleanup 启动清理任务
func StartRateLimitCleanup() {
	globalLimiter.cleanup()
	submitLimiter.cleanup()
	emailLimiter.cleanup()
}