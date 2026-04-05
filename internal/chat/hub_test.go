package chat

import (
	"testing"
	"time"
)

func TestHubBroadcastsMessagesToConnectedClients(t *testing.T) {
	hub := NewHub("general", 10)
	go hub.Run()

	client := &Client{
		hub:  hub,
		send: make(chan Event, 8),
		name: "alice",
	}

	hub.Register(client)

	expectEventType(t, client.send, "history")
	join := expectEventType(t, client.send, "message")
	if join.Message == nil || join.Message.Type != "system" {
		t.Fatalf("期望收到系统加入消息，实际得到 %#v", join)
	}
	if join.Message.Content != "alice 加入了 general" {
		t.Fatalf("期望收到中文加入提示，实际得到 %q", join.Message.Content)
	}

	hub.Broadcast(NewChatMessage("general", "alice", "hello"))

	message := expectEventType(t, client.send, "message")
	if message.Message == nil || message.Message.Content != "hello" {
		t.Fatalf("期望收到 hello 广播，实际得到 %#v", message)
	}
}

func TestHubSendsHistoryToNewClients(t *testing.T) {
	hub := NewHub("general", 10)
	go hub.Run()

	first := &Client{
		hub:  hub,
		send: make(chan Event, 8),
		name: "alice",
	}
	hub.Register(first)
	expectEventType(t, first.send, "history")
	expectEventType(t, first.send, "message")

	hub.Broadcast(NewChatMessage("general", "alice", "hello from history"))
	expectEventType(t, first.send, "message")

	second := &Client{
		hub:  hub,
		send: make(chan Event, 8),
		name: "bob",
	}
	hub.Register(second)

	history := expectEventType(t, second.send, "history")
	if len(history.Messages) == 0 {
		t.Fatalf("期望新客户端拿到历史消息")
	}

	found := false
	for _, message := range history.Messages {
		if message.Content == "hello from history" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("期望历史消息中包含聊天内容，实际得到 %#v", history.Messages)
	}
}

func TestManagerRecreatesHubAfterLastClientLeaves(t *testing.T) {
	manager := NewManager(10)

	first := manager.Hub("general")
	manager.LeaveRoom("general", first)

	second := manager.Hub("general")
	if first == second {
		t.Fatalf("期望房间清理后重新创建新的 hub")
	}

	manager.LeaveRoom("general", second)
}

func expectEventType(t *testing.T, stream <-chan Event, expected string) Event {
	t.Helper()

	select {
	case event := <-stream:
		if event.Type != expected {
			t.Fatalf("期望事件类型为 %q，实际得到 %#v", expected, event)
		}
		return event
	case <-time.After(2 * time.Second):
		t.Fatalf("等待 %q 事件超时", expected)
		return Event{}
	}
}
