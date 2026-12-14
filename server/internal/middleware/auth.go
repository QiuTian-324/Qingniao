package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"

	"im/server/internal/cache"
	"im/server/internal/pkg/errcode"
	"im/server/internal/pkg/jwt"
	"im/server/internal/pkg/response"
	"im/server/internal/service"
)

// Auth 校验 access token，并把身份写入 gin.Context。
func Auth(tm *jwt.Manager, c *cache.Client) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		header := ctx.GetHeader("Authorization")
		if header == "" {
			response.Fail(ctx, errcode.ErrUnauthorized)
			return
		}
		token := strings.TrimSpace(strings.TrimPrefix(header, "Bearer"))
		if token == "" {
			response.Fail(ctx, errcode.ErrUnauthorized)
			return
		}

		claims, err := tm.Parse(token, jwt.TypeAccess)
		if err != nil {
			response.Fail(ctx, errcode.ErrUnauthorized)
			return
		}
		// 主动登出后 access 立即失效
		if c.IsAccessBlacklisted(ctx.Request.Context(), claims.ID) {
			response.Fail(ctx, errcode.ErrUnauthorized)
			return
		}

		ctx.Set(service.CtxUserID, claims.UserID)
		ctx.Set(service.CtxUID, claims.UID)
		ctx.Set(service.CtxJTI, claims.ID)
		ctx.Next()
	}
}
