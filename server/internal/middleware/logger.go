package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"

	"im/server/internal/pkg/response"
)

func newTraceID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "trace-unknown"
	}
	return hex.EncodeToString(b)
}

// AccessLog 生成 traceID、记录耗时，并把慢请求标出来。
func AccessLog(log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		traceID := c.GetHeader("X-Trace-Id")
		if traceID == "" {
			traceID = newTraceID()
		}
		c.Set(response.CtxTraceID, traceID)
		c.Header("X-Trace-Id", traceID)

		c.Next()

		cost := time.Since(start)
		attrs := []any{
			"traceId", traceID,
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"cost", cost.String(),
			"ip", c.ClientIP(),
		}
		switch {
		case c.Writer.Status() >= 500:
			log.Error("request failed", attrs...)
		case cost > 500*time.Millisecond:
			log.Warn("slow request", attrs...)
		default:
			log.Info("request", attrs...)
		}
	}
}

// Recovery 统一兜底 panic，返回标准错误体而不是空连接。
func Recovery(log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				log.Error("panic recovered", "panic", r, "path", c.Request.URL.Path)
				c.AbortWithStatusJSON(500, gin.H{
					"code":    50000,
					"message": "服务器开小差了，请稍后再试",
					"traceId": c.GetString(response.CtxTraceID),
				})
			}
		}()
		c.Next()
	}
}
