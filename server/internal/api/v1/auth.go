package v1

import (
	"github.com/gin-gonic/gin"

	"im/server/internal/dto"
	"im/server/internal/pkg/response"
	"im/server/internal/service"
)

type AuthHandler struct {
	svc *service.AuthService
}

func NewAuthHandler(svc *service.AuthService) *AuthHandler { return &AuthHandler{svc: svc} }

// Captcha GET /auth/captcha
func (h *AuthHandler) Captcha(c *gin.Context) {
	data, err := h.svc.Captcha()
	if err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, data)
}

// Register POST /auth/register
func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterReq
	if !response.Bind(c, &req) {
		return
	}
	data, err := h.svc.Register(c.Request.Context(), &req)
	if err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, data)
}

// Login POST /auth/login
func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginReq
	if !response.Bind(c, &req) {
		return
	}
	data, err := h.svc.Login(c.Request.Context(), &req)
	if err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, data)
}

// Refresh POST /auth/refresh
func (h *AuthHandler) Refresh(c *gin.Context) {
	var req dto.RefreshReq
	if !response.Bind(c, &req) {
		return
	}
	data, err := h.svc.Refresh(c.Request.Context(), &req)
	if err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, data)
}

// Logout POST /auth/logout
func (h *AuthHandler) Logout(c *gin.Context) {
	cu := service.MustUser(c)
	h.svc.Logout(c.Request.Context(), cu)
	response.OK(c, nil)
}

// UsernameAvailable GET /auth/username-available?username=
func (h *AuthHandler) UsernameAvailable(c *gin.Context) {
	username := c.Query("username")
	response.OK(c, h.svc.CheckUsername(c.Request.Context(), username))
}
