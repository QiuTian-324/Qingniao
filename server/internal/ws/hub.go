package ws

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"

	"im/server/internal/cache"
	"im/server/internal/pkg/errcode"
	"im/server/internal/pkg/jwt"
	"im/server/internal/pkg/response"
)

// Event 统一的推送帧。
type Event struct {
	Type string `json:"type"`
	Data any    `json:"data"`
	TS   int64  `json:"ts"`
}

type Hub struct {
	mu      sync.RWMutex
	clients map[string]map[*Client]struct{} // uid -> 多端连接集合（多端消息漫游）

	cache    *cache.Client
	tm       *jwt.Manager
	log      *slog.Logger
	upgrader websocket.Upgrader
}

func NewHub(c *cache.Client, tm *jwt.Manager, log *slog.Logger) *Hub {
	return &Hub{
		clients: make(map[string]map[*Client]struct{}),
		cache:   c,
		tm:      tm,
		log:     log,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  4096,
			WriteBufferSize: 4096,
			CheckOrigin:     func(r *http.Request) bool { return true }, // 桌面端无固定 Origin
		},
	}
}

func (h *Hub) register(c *Client) {
	h.mu.Lock()
	set, ok := h.clients[c.uid]
	if !ok {
		set = make(map[*Client]struct{})
		h.clients[c.uid] = set
	}
	set[c] = struct{}{}
	h.mu.Unlock()
}

func (h *Hub) unregister(c *Client) {
	h.mu.Lock()
	offline := false
	if set, ok := h.clients[c.uid]; ok {
		delete(set, c)
		if len(set) == 0 {
			delete(h.clients, c.uid)
			offline = true
		}
	}
	h.mu.Unlock()
	// 只有最后一端断开才置离线，避免多端互相顶掉在线状态
	if offline {
		h.cache.SetOffline(context.Background(), c.uid)
	}
}

// Push 向指定用户单播；用户不在线时静默丢弃（离线消息由 P1 的消息表补齐）。
func (h *Hub) Push(uid, event string, data any) {
	if uid == "" {
		return
	}
	payload, err := json.Marshal(Event{Type: event, Data: data, TS: time.Now().UnixMilli()})
	if err != nil {
		h.log.Error("marshal ws event failed", "err", err, "event", event)
		return
	}

	h.mu.RLock()
	set := h.clients[uid]
	targets := make([]*Client, 0, len(set))
	for c := range set {
		targets = append(targets, c)
	}
	h.mu.RUnlock()
	for _, c := range targets {
		select {
		case c.send <- payload:
		default:
			// 发送缓冲满，说明该端处理不过来，主动断开等待重连
			h.log.Warn("ws send buffer full, closing", "uid", uid)
			c.close()
		}
	}
}

// ServeWS GET /ws?token=xxx
func (h *Hub) ServeWS(ctx *gin.Context) {
	token := ctx.Query("token")
	if token == "" {
		auth := ctx.GetHeader("Authorization")
		token = strings.TrimSpace(strings.TrimPrefix(auth, "Bearer"))
	}
	if token == "" {
		response.Fail(ctx, errcode.ErrUnauthorized)
		return
	}

	claims, err := h.tm.Parse(token, jwt.TypeAccess)
	if err != nil {
		response.Fail(ctx, errcode.ErrUnauthorized)
		return
	}
	if h.cache.IsAccessBlacklisted(ctx.Request.Context(), claims.ID) {
		response.Fail(ctx, errcode.ErrUnauthorized)
		return
	}

	conn, err := h.upgrader.Upgrade(ctx.Writer, ctx.Request, nil)
	if err != nil {
		h.log.Warn("ws upgrade failed", "err", err)
		return
	}

	c := &Client{
		hub:  h,
		conn: conn,
		uid:  claims.UID,
		send: make(chan []byte, 64),
	}
	h.register(c)
	_ = h.cache.SetOnline(context.Background(), claims.UID, claims.ID)

	c.sendJSON(Event{Type: "connected", Data: gin.H{"uid": claims.UID, "serverTime": time.Now().UnixMilli()}})

	go c.writePump()
	c.readPump()
}
