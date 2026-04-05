package chat

import (
	"fmt"
	"sync"
)

type Hub struct {
	room         string
	historyLimit int

	register   chan *Client
	unregister chan *Client
	broadcast  chan Message
	stop       chan struct{}

	stopOnce sync.Once
	mu       sync.RWMutex
	clients  map[*Client]bool
	history  []Message
}

func NewHub(room string, historyLimit int) *Hub {
	return &Hub{
		room:         room,
		historyLimit: historyLimit,
		register:     make(chan *Client),
		unregister:   make(chan *Client),
		broadcast:    make(chan Message, 32),
		stop:         make(chan struct{}),
		clients:      make(map[*Client]bool),
		history:      make([]Message, 0, historyLimit),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case <-h.stop:
			h.closeAllClients()
			return
		case client := <-h.register:
			h.addClient(client)
		case client := <-h.unregister:
			if h.removeClient(client) {
				return
			}
		case message := <-h.broadcast:
			h.publish(message)
		}
	}
}

func (h *Hub) Register(client *Client) {
	h.register <- client
}

func (h *Hub) Unregister(client *Client) {
	h.unregister <- client
}

func (h *Hub) Broadcast(message Message) {
	h.broadcast <- message
}

func (h *Hub) Stop() {
	h.stopOnce.Do(func() {
		close(h.stop)
	})
}

func (h *Hub) Room() string {
	return h.room
}

func (h *Hub) SnapshotHistory() []Message {
	h.mu.RLock()
	defer h.mu.RUnlock()

	copied := make([]Message, len(h.history))
	copy(copied, h.history)
	return copied
}

func (h *Hub) addClient(client *Client) {
	h.mu.Lock()
	h.clients[client] = true
	history := make([]Message, len(h.history))
	copy(history, h.history)
	h.mu.Unlock()

	client.enqueue(Event{
		Type:     "history",
		Room:     h.room,
		Messages: history,
	})

	h.publish(NewSystemMessage(h.room, fmt.Sprintf("%s joined %s", client.name, h.room)))
}

func (h *Hub) removeClient(client *Client) bool {
	h.mu.Lock()
	_, ok := h.clients[client]
	shouldStop := false
	if ok {
		delete(h.clients, client)
		close(client.send)
		shouldStop = len(h.clients) == 0
	}
	h.mu.Unlock()

	if ok {
		h.publish(NewSystemMessage(h.room, fmt.Sprintf("%s left %s", client.name, h.room)))
	}
	return shouldStop
}

func (h *Hub) publish(message Message) {
	h.mu.Lock()
	h.history = append(h.history, message)
	if len(h.history) > h.historyLimit {
		h.history = h.history[len(h.history)-h.historyLimit:]
	}

	event := Event{
		Type:    "message",
		Room:    h.room,
		Message: &message,
	}

	for client := range h.clients {
		select {
		case client.send <- event:
		default:
			delete(h.clients, client)
			close(client.send)
		}
	}
	h.mu.Unlock()
}

func (h *Hub) closeAllClients() {
	h.mu.Lock()
	defer h.mu.Unlock()

	for client := range h.clients {
		close(client.send)
		delete(h.clients, client)
	}
}
