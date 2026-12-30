package v1

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"im/server/internal/dto"
	"im/server/internal/pkg/errcode"
	"im/server/internal/pkg/response"
	"im/server/internal/service"
)

type AIHandler struct {
	svc *service.AIService
}

func NewAIHandler(svc *service.AIService) *AIHandler { return &AIHandler{svc: svc} }

// GET /ai/models
func (h *AIHandler) Models(c *gin.Context) {
	resp, err := h.svc.Models(c.Request.Context())
	if err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, resp)
}

// GET /ai/conversations
func (h *AIHandler) ListConversations(c *gin.Context) {
	resp, err := h.svc.ListConversations(c.Request.Context(), service.MustUser(c))
	if err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, resp)
}

// GET /ai/conversations/:id
func (h *AIHandler) GetConversation(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	resp, err := h.svc.GetConversation(c.Request.Context(), service.MustUser(c), id)
	if err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, resp)
}

// PUT /ai/conversations/:id
func (h *AIHandler) UpdateConversation(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	var req dto.UpdateAIConversationReq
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

// DELETE /ai/conversations/:id
func (h *AIHandler) DeleteConversation(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	if err := h.svc.DeleteConversation(c.Request.Context(), service.MustUser(c), id); err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, gin.H{"conversationId": id})
}

// POST /ai/chat 以 SSE（text/event-stream）流式返回。
// 出错且尚未开始输出时按普通 JSON 错误返回；开始输出后错误通过 error 事件下发。
func (h *AIHandler) Chat(c *gin.Context) {
	var req dto.CreateAIChatReq
	if !response.Bind(c, &req) {
		return
	}
	user := service.MustUser(c)

	rc := http.NewResponseController(c.Writer)
	started := false

	emit := func(ev dto.AIChatEvent) error {
		if !started {
			c.Header("Content-Type", "text/event-stream; charset=utf-8")
			c.Header("Cache-Control", "no-cache, no-transform")
			c.Header("Connection", "keep-alive")
			c.Header("X-Accel-Buffering", "no")
			c.Status(http.StatusOK)
			started = true
			// 长连接必须放宽写超时，否则默认 15s 的 WriteTimeout 会切断 SSE
			_ = rc.SetWriteDeadline(time.Now().Add(15 * time.Minute))
		}
		b, err := json.Marshal(ev)
		if err != nil {
			return err
		}
		if _, err := c.Writer.Write([]byte("data: " + string(b) + "\n\n")); err != nil {
			return err
		}
		if err := rc.Flush(); err != nil {
			return err
		}
		_ = rc.SetWriteDeadline(time.Now().Add(15 * time.Minute))
		return nil
	}

	if err := h.svc.Chat(c.Request.Context(), user, &req, emit); err != nil {
		if !started {
			response.FailErr(c, err)
			return
		}
		// 已进入 SSE 流：错误必须作为事件下发，否则前端会停在空白气泡上
		msg := "AI 服务暂时不可用，请稍后重试"
		var be *errcode.Error
		if errors.As(err, &be) {
			msg = be.Msg
		}
		_ = emit(dto.AIChatEvent{Type: "error", Error: msg})
		return
	}
	if !started {
		response.Fail(c, errcode.ErrAIUpstream)
	}
}

// POST /ai/images 文生图（同步返回，最长约 3 分钟）。
func (h *AIHandler) GenerateImage(c *gin.Context) {
	var req dto.GenerateAIImageReq
	if !response.Bind(c, &req) {
		return
	}
	// 生图耗时较长，放宽本次请求的写超时
	_ = http.NewResponseController(c.Writer).SetWriteDeadline(time.Now().Add(4 * time.Minute))

	resp, err := h.svc.GenerateImage(c.Request.Context(), service.MustUser(c), &req)
	if err != nil {
		response.FailErr(c, err)
		return
	}
	response.OK(c, resp)
}
