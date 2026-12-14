package v1

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"im/server/internal/dto"
	"im/server/internal/pkg/errcode"
	"im/server/internal/pkg/response"
	"im/server/internal/service"
)

type FriendHandler struct {
	svc *service.FriendService
}

func NewFriendHandler(svc *service.FriendService) *FriendHandler { return &FriendHandler{svc: svc} }

// List GET /friends
func (h *FriendHandler) List(c *gin.Context) {
	cu := service.MustUser(c)
	data, err := h.svc.List(c.Request.Context(), cu.ID)
	if err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, data)
}

// Update PUT /friends/:uid
func (h *FriendHandler) Update(c *gin.Context) {
	var req dto.UpdateFriendReq
	if !response.Bind(c, &req) {
		return
	}
	cu := service.MustUser(c)
	if err := h.svc.Update(c.Request.Context(), cu.ID, c.Param("uid"), &req); err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, nil)
}

// Remove DELETE /friends/:uid
func (h *FriendHandler) Remove(c *gin.Context) {
	cu := service.MustUser(c)
	if err := h.svc.Remove(c.Request.Context(), cu.ID, c.Param("uid")); err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, nil)
}

// CreateRequest POST /friend-requests
func (h *FriendHandler) CreateRequest(c *gin.Context) {
	var req dto.CreateFriendReq
	if !response.Bind(c, &req) {
		return
	}
	cu := service.MustUser(c)
	data, err := h.svc.CreateRequest(c.Request.Context(), cu.ID, cu.UID, &req)
	if err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, data)
}

// ListRequests GET /friend-requests?type=received&status=0&page=1&pageSize=20
func (h *FriendHandler) ListRequests(c *gin.Context) {
	var q dto.FriendRequestQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		response.Fail(c, errcode.ErrParam.WithMsg("查询参数格式有误"))
		return
	}
	cu := service.MustUser(c)
	data, err := h.svc.ListRequests(c.Request.Context(), cu.ID, q)
	if err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, data)
}

// Unread GET /friend-requests/unread
func (h *FriendHandler) Unread(c *gin.Context) {
	cu := service.MustUser(c)
	response.OK(c, h.svc.Unread(c.Request.Context(), cu.UID, cu.ID))
}

// Accept POST /friend-requests/:id/accept
func (h *FriendHandler) Accept(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	var req dto.AcceptFriendReq
	// 允许空 body
	if c.Request.ContentLength > 0 {
		if !response.Bind(c, &req) {
			return
		}
	}
	cu := service.MustUser(c)
	data, err := h.svc.Accept(c.Request.Context(), cu.ID, cu.UID, id, &req)
	if err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, data)
}

// Reject POST /friend-requests/:id/reject
func (h *FriendHandler) Reject(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	cu := service.MustUser(c)
	if err := h.svc.Reject(c.Request.Context(), cu.ID, id); err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, nil)
}

// Cancel POST /friend-requests/:id/cancel
func (h *FriendHandler) Cancel(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	cu := service.MustUser(c)
	if err := h.svc.Cancel(c.Request.Context(), cu.ID, id); err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, nil)
}

// ListGroups GET /friend-groups
func (h *FriendHandler) ListGroups(c *gin.Context) {
	cu := service.MustUser(c)
	data, err := h.svc.ListGroups(c.Request.Context(), cu.ID)
	if err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, data)
}

// CreateGroup POST /friend-groups
func (h *FriendHandler) CreateGroup(c *gin.Context) {
	var req dto.CreateGroupReq
	if !response.Bind(c, &req) {
		return
	}
	cu := service.MustUser(c)
	data, err := h.svc.CreateGroup(c.Request.Context(), cu.ID, req.Name)
	if err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, data)
}

// RenameGroup PUT /friend-groups/:name
func (h *FriendHandler) RenameGroup(c *gin.Context) {
	var req dto.RenameGroupReq
	if !response.Bind(c, &req) {
		return
	}
	cu := service.MustUser(c)
	if err := h.svc.RenameGroup(c.Request.Context(), cu.ID, c.Param("name"), req.NewName); err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, nil)
}

// DeleteGroup DELETE /friend-groups/:name
func (h *FriendHandler) DeleteGroup(c *gin.Context) {
	cu := service.MustUser(c)
	if err := h.svc.DeleteGroup(c.Request.Context(), cu.ID, c.Param("name")); err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, nil)
}

// MoveFriends PUT /friends/group
func (h *FriendHandler) MoveFriends(c *gin.Context) {
	var req dto.MoveFriendsReq
	if !response.Bind(c, &req) {
		return
	}
	cu := service.MustUser(c)
	data, err := h.svc.MoveFriends(c.Request.Context(), cu.ID, req.UIDs, req.GroupName)
	if err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, data)
}

// ListBlocked GET /friends/blocks
func (h *FriendHandler) ListBlocked(c *gin.Context) {
	cu := service.MustUser(c)
	data, err := h.svc.ListBlocked(c.Request.Context(), cu.ID)
	if err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, data)
}

// Block POST /friends/:uid/block
func (h *FriendHandler) Block(c *gin.Context) {
	cu := service.MustUser(c)
	if err := h.svc.Block(c.Request.Context(), cu.ID, cu.UID, c.Param("uid")); err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, nil)
}

// Unblock POST /friends/:uid/unblock
func (h *FriendHandler) Unblock(c *gin.Context) {
	cu := service.MustUser(c)
	if err := h.svc.Unblock(c.Request.Context(), cu.ID, cu.UID, c.Param("uid")); err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, nil)
}

// BatchAccept POST /friends/batch-accept
func (h *FriendHandler) BatchAccept(c *gin.Context) {
	var req dto.BatchAcceptReq
	if !response.Bind(c, &req) {
		return
	}
	cu := service.MustUser(c)
	data, err := h.svc.BatchAccept(c.Request.Context(), cu.ID, cu.UID, req.IDs)
	if err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, data)
}

func parseIDParam(c *gin.Context) (uint64, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		response.Fail(c, errcode.ErrParam.WithMsg("申请 ID 不合法"))
		return 0, false
	}
	return id, true
}
