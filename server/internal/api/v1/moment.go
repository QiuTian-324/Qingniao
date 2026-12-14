package v1

import (
	"github.com/gin-gonic/gin"

	"im/server/internal/dto"
	"im/server/internal/pkg/errcode"
	"im/server/internal/pkg/response"
	"im/server/internal/service"
)

type MomentHandler struct {
	svc *service.MomentService
}

func NewMomentHandler(svc *service.MomentService) *MomentHandler { return &MomentHandler{svc: svc} }

// GET /moments?page=&pageSize=&uid=  （uid 为空为好友动态流）
func (h *MomentHandler) List(c *gin.Context) {
	var q dto.MomentQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		response.Fail(c, errcode.ErrParam.WithMsg("查询参数有误"))
		return
	}
	resp, err := h.svc.List(c.Request.Context(), service.MustUser(c).ID, q)
	if err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, resp)
}

// GET /moments/:id
func (h *MomentHandler) Get(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	resp, err := h.svc.Get(c.Request.Context(), service.MustUser(c).ID, id)
	if err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, resp)
}

// POST /moments
func (h *MomentHandler) Create(c *gin.Context) {
	var req dto.CreateMomentReq
	if !response.Bind(c, &req) {
		return
	}
	resp, err := h.svc.Create(c.Request.Context(), service.MustUser(c), &req)
	if err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, resp)
}

// DELETE /moments/:id
func (h *MomentHandler) Delete(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	if err := h.svc.Delete(c.Request.Context(), service.MustUser(c), id); err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, gin.H{"momentId": id})
}

// POST /moments/:id/like
func (h *MomentHandler) Like(c *gin.Context) { h.toggleLike(c, true) }

// DELETE /moments/:id/like
func (h *MomentHandler) Unlike(c *gin.Context) { h.toggleLike(c, false) }

func (h *MomentHandler) toggleLike(c *gin.Context, like bool) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	resp, err := h.svc.SetLike(c.Request.Context(), service.MustUser(c), id, like)
	if err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, resp)
}

// POST /moments/:id/comments
func (h *MomentHandler) CreateComment(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	var req dto.CreateCommentReq
	if !response.Bind(c, &req) {
		return
	}
	resp, err := h.svc.Comment(c.Request.Context(), service.MustUser(c), id, &req)
	if err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, resp)
}

// DELETE /moments/:id/comments/:cid
func (h *MomentHandler) DeleteComment(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	cid, ok := parseID(c, "cid")
	if !ok {
		return
	}
	if err := h.svc.DeleteComment(c.Request.Context(), service.MustUser(c), id, cid); err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, gin.H{"momentId": id, "commentId": cid})
}
