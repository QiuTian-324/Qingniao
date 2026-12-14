package middleware

import (
	"time"

	"github.com/gin-gonic/gin"

	"im/server/internal/cache"
	"im/server/internal/pkg/errcode"
	"im/server/internal/pkg/response"
)

// RateLimit 按 IP + 路径做简单计数限流，用于注册、验证码等易被刷的接口。
func RateLimit(c *cache.Client, limit int64, window time.Duration) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		key := "im:ratelimit:" + ctx.FullPath() + ":" + ctx.ClientIP()
		ok, err := c.Hit(ctx.Request.Context(), key, limit, window)
		if err != nil {
			// Redis 异常时不阻塞主流程
			ctx.Next()
			return
		}
		if !ok {
			response.Fail(ctx, errcode.ErrTooManyReq)
			return
		}
		ctx.Next()
	}
}
