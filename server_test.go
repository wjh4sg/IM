package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestIndexServesApplication(t *testing.T) {
	server := NewServer(50)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	recorder := httptest.NewRecorder()

	server.Handler().ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}
	if !strings.Contains(recorder.Body.String(), "Go Instant Messenger") {
		t.Fatalf("expected HTML body to contain app title")
	}
}

func TestHealthEndpoint(t *testing.T) {
	server := NewServer(50)
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	recorder := httptest.NewRecorder()

	server.Handler().ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}
	if strings.TrimSpace(recorder.Body.String()) != "ok" {
		t.Fatalf("expected health body ok, got %q", recorder.Body.String())
	}
}

func TestInfoEndpoint(t *testing.T) {
	server := NewServer(50)
	req := httptest.NewRequest(http.MethodGet, "/infoz", nil)
	recorder := httptest.NewRecorder()

	server.Handler().ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}
	if got := recorder.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Fatalf("expected json content-type, got %q", got)
	}

	var payload struct {
		Name    string `json:"name"`
		Version string `json:"version"`
		Commit  string `json:"commit"`
		BuiltAt string `json:"builtAt"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode info payload: %v", err)
	}

	if payload.Name != "go-im" {
		t.Fatalf("expected app name go-im, got %q", payload.Name)
	}
	if payload.Version != "dev" {
		t.Fatalf("expected version dev, got %q", payload.Version)
	}
	if payload.Commit != "unknown" {
		t.Fatalf("expected commit unknown, got %q", payload.Commit)
	}
	if payload.BuiltAt != "unknown" {
		t.Fatalf("expected builtAt unknown, got %q", payload.BuiltAt)
	}
}

func TestWebSocketBroadcastFlow(t *testing.T) {
	server := httptest.NewServer(NewServer(50).Handler())
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws?name=alice&room=general"
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("dial websocket: %v", err)
	}
	defer conn.Close()

	if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatalf("set read deadline: %v", err)
	}

	history := readEvent(t, conn)
	if history.Type != "history" {
		t.Fatalf("expected first event to be history, got %q", history.Type)
	}

	join := readEvent(t, conn)
	if join.Type != "message" || join.Message == nil || join.Message.Type != "system" {
		t.Fatalf("expected join system message, got %#v", join)
	}

	if err := conn.WriteJSON(map[string]string{"content": "hello world"}); err != nil {
		t.Fatalf("write message: %v", err)
	}

	chatEvent := readEvent(t, conn)
	if chatEvent.Type != "message" || chatEvent.Message == nil {
		t.Fatalf("expected chat message event, got %#v", chatEvent)
	}
	if chatEvent.Message.Content != "hello world" {
		t.Fatalf("expected message content to round-trip, got %q", chatEvent.Message.Content)
	}
	if chatEvent.Message.Sender != "alice" {
		t.Fatalf("expected sender alice, got %q", chatEvent.Message.Sender)
	}
}

func readEvent(t *testing.T, conn *websocket.Conn) testEvent {
	t.Helper()

	var event testEvent
	if err := conn.ReadJSON(&event); err != nil {
		t.Fatalf("read event: %v", err)
	}
	return event
}

type testEvent struct {
	Type    string       `json:"type"`
	Message *testMessage `json:"message"`
}

type testMessage struct {
	Type    string `json:"type"`
	Sender  string `json:"sender"`
	Content string `json:"content"`
}
