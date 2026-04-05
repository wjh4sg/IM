package chat

import (
	"fmt"
	"sync/atomic"
	"time"
)

var idCounter atomic.Uint64

type Message struct {
	ID      string    `json:"id"`
	Type    string    `json:"type"`
	Room    string    `json:"room"`
	Sender  string    `json:"sender"`
	Content string    `json:"content"`
	SentAt  time.Time `json:"sentAt"`
}

type Event struct {
	Type     string    `json:"type"`
	Room     string    `json:"room,omitempty"`
	Message  *Message  `json:"message,omitempty"`
	Messages []Message `json:"messages,omitempty"`
}

func NewChatMessage(room string, sender string, content string) Message {
	return Message{
		ID:      nextID(),
		Type:    "chat",
		Room:    room,
		Sender:  sender,
		Content: content,
		SentAt:  time.Now().UTC(),
	}
}

func NewSystemMessage(room string, content string) Message {
	return Message{
		ID:      nextID(),
		Type:    "system",
		Room:    room,
		Sender:  "system",
		Content: content,
		SentAt:  time.Now().UTC(),
	}
}

func nextID() string {
	return fmt.Sprintf("%d-%d", time.Now().UnixNano(), idCounter.Add(1))
}
