package v1

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"im/server/internal/dto"
	"im/server/internal/pkg/errcode"
	"im/server/internal/pkg/response"
	"im/server/internal/service"
)

type ChatHandler struct {
	svc *service.ChatService
}

func NewChatHandler(svc *service.ChatService) *ChatHandler { return &ChatHandler{svc: svc} }

func parseID(c *gin.Context, name string) (uint64, bool) {
	id, err := strconv.ParseUint(c.Param(name), 10, 64)
	if err != nil || id == 0 {
		response.Fail(c, errcode.ErrParam.WithMsg(name+" 无效"))
		return 0, false
	}
	return id, true
}

// POST /conversations {toUid}
func (h *ChatHandler) CreateDirect(c *gin.Context) {
	var req dto.CreateDirectReq
	if !response.Bind(c, &req) {
		return
	}
	me := service.MustUser(c)
	resp, err := h.svc.CreateDirect(c.Request.Context(), me, req.ToUID)
	if err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, resp)
}

// GET /conversations
func (h *ChatHandler) ListConversations(c *gin.Context) {
	resp, err := h.svc.ListConversations(c.Request.Context(), service.MustUser(c).ID)
	if err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, resp)
}

// GET /conversations/:id
func (h *ChatHandler) GetConversation(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	resp, err := h.svc.GetConversation(c.Request.Context(), service.MustUser(c).ID, id)
	if err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, resp)
}

// PUT /conversations/:id
func (h *ChatHandler) UpdateConversation(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	var req dto.UpdateConversationReq
	if !response.Bind(c, &req) {
		return
	}
	resp, err := h.svc.UpdateConversation(c.Request.Context(), service.MustUser(c), id, &req)
	if err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, resp)
}

// GET /conversations/:id/messages
func (h *ChatHandler) ListMessages(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	var q dto.MessageQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		response.Fail(c, errcode.ErrParam.WithMsg("查询参数有误"))
		return
	}
	resp, err := h.svc.ListMessages(c.Request.Context(), service.MustUser(c).ID, id, q)
	if err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, resp)
}

// POST /conversations/:id/messages
func (h *ChatHandler) SendMessage(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	var req dto.SendMessageReq
	if !response.Bind(c, &req) {
		return
	}
	resp, err := h.svc.SendMessage(c.Request.Context(), service.MustUser(c), id, &req)
	if err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, resp)
}

// POST /conversations/:id/read
func (h *ChatHandler) MarkRead(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	var req dto.ReadReq
	if !response.Bind(c, &req) {
		return
	}
	if err := h.svc.MarkRead(c.Request.Context(), service.MustUser(c), id, req.LastReadSeq); err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, gin.H{"conversationId": id, "lastReadSeq": req.LastReadSeq})
}

// GET /messages/search?conversationId=&keyword=
func (h *ChatHandler) SearchMessages(c *gin.Context) {
	var q dto.MessageSearchQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		response.Fail(c, errcode.ErrParam.WithMsg("查询参数有误"))
		return
	}
	resp, err := h.svc.SearchMessages(c.Request.Context(), service.MustUser(c).ID, q)
	if err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, resp)
}

// POST /messages/:id/recall
func (h *ChatHandler) Recall(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	if err := h.svc.Recall(c.Request.Context(), service.MustUser(c), id); err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, gin.H{"messageId": id})
}

// DELETE /messages/:id
func (h *ChatHandler) DeleteMessage(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	if err := h.svc.DeleteMessage(c.Request.Context(), service.MustUser(c).ID, id); err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, gin.H{"messageId": id})
}

// POST /messages/:id/forward
func (h *ChatHandler) Forward(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	var req dto.ForwardReq
	if !response.Bind(c, &req) {
		return
	}
	resp, err := h.svc.Forward(c.Request.Context(), service.MustUser(c), id, req.ConversationIDs)
	if err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, resp)
}

// POST /conversations/group
func (h *ChatHandler) CreateGroup(c *gin.Context) {
	var req dto.CreateConversationGroupReq
	if !response.Bind(c, &req) {
		return
	}
	resp, err := h.svc.CreateGroup(c.Request.Context(), service.MustUser(c), &req)
	if err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, resp)
}

// GET /conversations/:id/members
func (h *ChatHandler) ListMembers(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	resp, err := h.svc.ListMembers(c.Request.Context(), service.MustUser(c).ID, id)
	if err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, resp)
}

// POST /conversations/:id/members
func (h *ChatHandler) InviteMembers(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	var req dto.InviteMembersReq
	if !response.Bind(c, &req) {
		return
	}
	resp, err := h.svc.InviteMembers(c.Request.Context(), service.MustUser(c), id, &req)
	if err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, resp)
}

// DELETE /conversations/:id/members/:uid （含自己退群）
func (h *ChatHandler) RemoveMember(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	if err := h.svc.RemoveMember(c.Request.Context(), service.MustUser(c), id, c.Param("uid")); err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, gin.H{"conversationId": id, "uid": c.Param("uid")})
}

// PUT /conversations/:id/members/:uid
func (h *ChatHandler) UpdateMemberRole(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	var req dto.UpdateMemberReq
	if !response.Bind(c, &req) {
		return
	}
	if err := h.svc.UpdateMemberRole(c.Request.Context(), service.MustUser(c), id, c.Param("uid"), req.Role); err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, gin.H{"conversationId": id, "uid": c.Param("uid"), "role": req.Role})
}
