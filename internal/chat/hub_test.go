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
		t.Fatalf("expected system join message, got %#v", join)
	}

	hub.Broadcast(NewChatMessage("general", "alice", "hello"))

	message := expectEventType(t, client.send, "message")
	if message.Message == nil || message.Message.Content != "hello" {
		t.Fatalf("expected hello broadcast, got %#v", message)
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
		t.Fatalf("expected history messages for new client")
	}

	found := false
	for _, message := range history.Messages {
		if message.Content == "hello from history" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected chat message in history, got %#v", history.Messages)
	}
}

func TestManagerRecreatesHubAfterLastClientLeaves(t *testing.T) {
	manager := NewManager(10)

	first := manager.Hub("general")
	manager.LeaveRoom("general", first)

	second := manager.Hub("general")
	if first == second {
		t.Fatalf("expected a fresh hub after room cleanup")
	}

	manager.LeaveRoom("general", second)
}

func expectEventType(t *testing.T, stream <-chan Event, expected string) Event {
	t.Helper()

	select {
	case event := <-stream:
		if event.Type != expected {
			t.Fatalf("expected event %q, got %#v", expected, event)
		}
		return event
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for %q event", expected)
		return Event{}
	}
}
