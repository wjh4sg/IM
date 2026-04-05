package chat

import (
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 2048
)

type inboundMessage struct {
	Content string `json:"content"`
}

type Client struct {
	hub     *Hub
	conn    *websocket.Conn
	send    chan Event
	name    string
	onClose func()
}

func NewClient(hub *Hub, conn *websocket.Conn, name string, onClose func()) *Client {
	return &Client{
		hub:     hub,
		conn:    conn,
		send:    make(chan Event, 32),
		name:    name,
		onClose: onClose,
	}
}

func (c *Client) ReadPump() {
	defer func() {
		c.hub.Unregister(c)
		if c.onClose != nil {
			c.onClose()
		}
		_ = c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(pongWait))
	})

	for {
		var inbound inboundMessage
		if err := c.conn.ReadJSON(&inbound); err != nil {
			break
		}

		content := strings.TrimSpace(inbound.Content)
		if content == "" {
			continue
		}

		c.hub.Broadcast(NewChatMessage(c.hub.Room(), c.name, content))
	}
}

func (c *Client) WritePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		_ = c.conn.Close()
	}()

	for {
		select {
		case event, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteJSON(event); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (c *Client) enqueue(event Event) {
	c.send <- event
}
