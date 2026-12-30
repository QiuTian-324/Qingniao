package router

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	v1 "im/server/internal/api/v1"
	"im/server/internal/cache"
	"im/server/internal/config"
	"im/server/internal/middleware"
	"im/server/internal/pkg/jwt"
	"im/server/internal/ws"
)

type Deps struct {
	Config *config.Config
	Log    *slog.Logger
	Auth   *v1.AuthHandler
	User   *v1.UserHandler
	Friend *v1.FriendHandler
	Chat   *v1.ChatHandler
	File   *v1.FileHandler
	Moment *v1.MomentHandler
	AI     *v1.AIHandler
	Hub    *ws.Hub
	JWT    *jwt.Manager
	Cache  *cache.Client
	DB     *gorm.DB
}

func New(d Deps) *gin.Engine {
	if d.Config.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(
		middleware.Recovery(d.Log),
		middleware.AccessLog(d.Log),
		middleware.CORS(d.Config.Server.AllowOrigins, d.Config.Server.Mode == "debug"),
	)

	r.GET("/health", func(c *gin.Context) {
		status := http.StatusOK
		checks := gin.H{}

		if sqlDB, err := d.DB.DB(); err != nil {
			status = http.StatusServiceUnavailable
			checks["mysql"] = "down"
		} else if err := sqlDB.PingContext(c.Request.Context()); err != nil {
			status = http.StatusServiceUnavailable
			checks["mysql"] = "down"
		} else {
			checks["mysql"] = "up"
		}

		if err := d.Cache.Ping(c.Request.Context()); err != nil {
			status = http.StatusServiceUnavailable
			checks["redis"] = "down"
		} else {
			checks["redis"] = "up"
		}

		state := "ok"
		if status != http.StatusOK {
			state = "degraded"
		}
		c.JSON(status, gin.H{"status": state, "checks": checks, "time": time.Now().Format(time.RFC3339)})
	})

	api := r.Group("/api/v1")

	// 文件以 SHA-256 内容哈希寻址，哈希本身即访问凭据，便于 <img>/<audio> 直接引用
	api.GET("/files/:hash/thumb", d.File.Thumb)
	api.GET("/files/:hash", d.File.Download)

	// 免登录接口
	pub := api.Group("/auth")
	{
		pub.GET("/captcha", middleware.RateLimit(d.Cache, 20, time.Minute), d.Auth.Captcha)
		pub.POST("/register", middleware.RateLimit(d.Cache, 5, 10*time.Minute), d.Auth.Register)
		pub.POST("/login", middleware.RateLimit(d.Cache, 20, 10*time.Minute), d.Auth.Login)
		pub.POST("/refresh", d.Auth.Refresh)
		pub.GET("/username-available", d.Auth.UsernameAvailable)
	}

	// WebSocket：token 走 query，内部自行校验
	r.GET("/api/v1/ws", d.Hub.ServeWS)

	// 需登录接口
	auth := api.Group("")
	auth.Use(middleware.Auth(d.JWT, d.Cache))
	{
		auth.POST("/auth/logout", d.Auth.Logout)

		auth.GET("/users/me", d.User.Me)
		auth.PUT("/users/me", d.User.UpdateProfile)
		auth.PUT("/users/me/password", d.User.ChangePassword)
		auth.GET("/users/search", d.User.Search)
		auth.GET("/users/card/:uid", d.User.Card)

		auth.GET("/friends", d.Friend.List)
		auth.GET("/friends/blocks", d.Friend.ListBlocked)
		auth.POST("/friends/batch-accept", d.Friend.BatchAccept)
		auth.PUT("/friends/group", d.Friend.MoveFriends)
		auth.POST("/friends/:uid/block", d.Friend.Block)
		auth.POST("/friends/:uid/unblock", d.Friend.Unblock)
		auth.PUT("/friends/:uid", d.Friend.Update)
		auth.DELETE("/friends/:uid", d.Friend.Remove)

		auth.GET("/friend-groups", d.Friend.ListGroups)
		auth.POST("/friend-groups", d.Friend.CreateGroup)
		auth.PUT("/friend-groups/:name", d.Friend.RenameGroup)
		auth.DELETE("/friend-groups/:name", d.Friend.DeleteGroup)

		auth.POST("/friend-requests", d.Friend.CreateRequest)
		auth.GET("/friend-requests", d.Friend.ListRequests)
		auth.GET("/friend-requests/unread", d.Friend.Unread)
		auth.POST("/friend-requests/:id/accept", d.Friend.Accept)
		auth.POST("/friend-requests/:id/reject", d.Friend.Reject)
		auth.POST("/friend-requests/:id/cancel", d.Friend.Cancel)

		// 会话与消息（P1/P2）
		auth.POST("/conversations", d.Chat.CreateDirect)
		auth.POST("/conversations/group", d.Chat.CreateGroup)
		auth.GET("/conversations", d.Chat.ListConversations)
		auth.GET("/conversations/:id", d.Chat.GetConversation)
		auth.PUT("/conversations/:id", d.Chat.UpdateConversation)
		auth.GET("/conversations/:id/members", d.Chat.ListMembers)
		auth.POST("/conversations/:id/members", d.Chat.InviteMembers)
		auth.DELETE("/conversations/:id/members/:uid", d.Chat.RemoveMember)
		auth.PUT("/conversations/:id/members/:uid", d.Chat.UpdateMemberRole)
		auth.GET("/conversations/:id/messages", d.Chat.ListMessages)
		auth.POST("/conversations/:id/messages", d.Chat.SendMessage)
		auth.POST("/conversations/:id/read", d.Chat.MarkRead)
		auth.GET("/messages/search", d.Chat.SearchMessages)
		auth.POST("/messages/:id/recall", d.Chat.Recall)
		auth.DELETE("/messages/:id", d.Chat.DeleteMessage)
		auth.POST("/messages/:id/forward", d.Chat.Forward)

		// 文件（P2）
		auth.POST("/files/check", d.File.Check)
		auth.POST("/files/upload", d.File.Upload)

		// 朋友圈（P4）
		auth.GET("/moments", d.Moment.List)
		auth.POST("/moments", d.Moment.Create)
		auth.GET("/moments/:id", d.Moment.Get)
		auth.DELETE("/moments/:id", d.Moment.Delete)
		auth.POST("/moments/:id/like", d.Moment.Like)
		auth.DELETE("/moments/:id/like", d.Moment.Unlike)
		auth.POST("/moments/:id/comments", d.Moment.CreateComment)
		auth.DELETE("/moments/:id/comments/:cid", d.Moment.DeleteComment)

		// AI 助手
		ai := auth.Group("/ai")
		ai.Use(middleware.RateLimit(d.Cache, 120, time.Minute))
		{
			ai.GET("/models", d.AI.Models)
			ai.GET("/conversations", d.AI.ListConversations)
			ai.GET("/conversations/:id", d.AI.GetConversation)
			ai.PUT("/conversations/:id", d.AI.UpdateConversation)
			ai.DELETE("/conversations/:id", d.AI.DeleteConversation)
			ai.POST("/chat", d.AI.Chat)
			ai.POST("/images", d.AI.GenerateImage)
		}
	}

	return r
}
