package v1

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"im/server/internal/dto"
	"im/server/internal/pkg/errcode"
	"im/server/internal/pkg/response"
	"im/server/internal/service"
)

type UserHandler struct {
	svc *service.UserService
}

func NewUserHandler(svc *service.UserService) *UserHandler { return &UserHandler{svc: svc} }

// Me GET /users/me
func (h *UserHandler) Me(c *gin.Context) {
	cu := service.MustUser(c)
	data, err := h.svc.Me(c.Request.Context(), cu.ID)
	if err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, data)
}

// UpdateProfile PUT /users/me
func (h *UserHandler) UpdateProfile(c *gin.Context) {
	var req dto.UpdateProfileReq
	if !response.Bind(c, &req) {
		return
	}
	cu := service.MustUser(c)
	data, err := h.svc.UpdateProfile(c.Request.Context(), cu.ID, &req)
	if err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, data)
}

// ChangePassword PUT /users/me/password
func (h *UserHandler) ChangePassword(c *gin.Context) {
	var req dto.ChangePasswordReq
	if !response.Bind(c, &req) {
		return
	}
	cu := service.MustUser(c)
	if err := h.svc.ChangePassword(c.Request.Context(), cu.ID, cu.UID, &req); err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, nil)
}

// Search GET /users/search?keyword=&limit=
func (h *UserHandler) Search(c *gin.Context) {
	cu := service.MustUser(c)
	keyword := c.Query("keyword")
	limit := 10
	if v := c.Query("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			limit = n
		}
	}
	if limit <= 0 || limit > 50 {
		limit = 10
	}
	data, err := h.svc.Search(c.Request.Context(), cu.ID, keyword, limit)
	if err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, data)
}

// Card GET /users/:uid
func (h *UserHandler) Card(c *gin.Context) {
	uid := c.Param("uid")
	if uid == "" {
		response.Fail(c, errcode.ErrParam.WithMsg("用户标识不能为空"))
		return
	}
	cu := service.MustUser(c)
	data, err := h.svc.Card(c.Request.Context(), cu.ID, uid)
	if err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, data)
}
