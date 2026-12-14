package ws

import (
	"context"
	"encoding/json"
	"time"

	"github.com/gorilla/websocket"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 90 * time.Second
	pingPeriod     = 30 * time.Second
	maxMessageSize = 1 << 20 // 1MB
)

type Client struct {
	hub  *Hub
	conn *websocket.Conn
	uid  string
	send chan []byte
}

func (c *Client) sendJSON(e Event) {
	payload, err := json.Marshal(e)
	if err != nil {
		return
	}
	select {
	case c.send <- payload:
	default:
	}
}

func (c *Client) close() {
	_ = c.conn.Close()
}

// readPump 负责收客户端消息、处理心跳、连接断开后清理状态。
func (c *Client) readPump() {
	defer func() {
		c.hub.unregister(c)
		_ = c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		// 每次心跳都续期在线状态，避免 TTL 过期误判离线
		_ = c.hub.cache.SetOnline(context.Background(), c.uid, "")
		return c.conn.SetReadDeadline(time.Now().Add(pongWait))
	})

	for {
		_, msg, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				c.hub.log.Debug("ws read closed", "uid", c.uid, "err", err)
			}
			return
		}

		var e Event
		if err := json.Unmarshal(msg, &e); err != nil {
			continue
		}
		switch e.Type {
		case "ping":
			c.sendJSON(Event{Type: "pong", Data: nil, TS: time.Now().UnixMilli()})
		case "pong":
			_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
		}
	}
}

// writePump 是唯一写协程，避免并发写 WebSocket。
func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		_ = c.conn.Close()
	}()

	for {
		select {
		case msg, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
			_ = c.hub.cache.SetOnline(context.Background(), c.uid, "")
		}
	}
}
