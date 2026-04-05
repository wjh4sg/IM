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
		t.Fatalf("期望状态码为 200，实际得到 %d", recorder.Code)
	}
	if !strings.Contains(recorder.Body.String(), "Go 即时通讯") {
		t.Fatalf("期望 HTML 中包含应用标题")
	}
}

func TestHealthEndpoint(t *testing.T) {
	server := NewServer(50)
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	recorder := httptest.NewRecorder()

	server.Handler().ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("期望状态码为 200，实际得到 %d", recorder.Code)
	}
	if strings.TrimSpace(recorder.Body.String()) != "ok" {
		t.Fatalf("期望健康检查返回 ok，实际得到 %q", recorder.Body.String())
	}
}

func TestInfoEndpoint(t *testing.T) {
	server := NewServer(50)
	req := httptest.NewRequest(http.MethodGet, "/infoz", nil)
	recorder := httptest.NewRecorder()

	server.Handler().ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("期望状态码为 200，实际得到 %d", recorder.Code)
	}
	if got := recorder.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Fatalf("期望 JSON content-type，实际得到 %q", got)
	}

	var payload struct {
		Name    string `json:"name"`
		Version string `json:"version"`
		Commit  string `json:"commit"`
		BuiltAt string `json:"builtAt"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("解析 infoz 载荷失败：%v", err)
	}

	if payload.Name != "go-im" {
		t.Fatalf("期望应用名为 go-im，实际得到 %q", payload.Name)
	}
	if payload.Version != "dev" {
		t.Fatalf("期望 version 为 dev，实际得到 %q", payload.Version)
	}
	if payload.Commit != "unknown" {
		t.Fatalf("期望 commit 为 unknown，实际得到 %q", payload.Commit)
	}
	if payload.BuiltAt != "unknown" {
		t.Fatalf("期望 builtAt 为 unknown，实际得到 %q", payload.BuiltAt)
	}
}

func TestWebSocketBroadcastFlow(t *testing.T) {
	server := httptest.NewServer(NewServer(50).Handler())
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws?name=alice&room=general"
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("连接 WebSocket 失败：%v", err)
	}
	defer conn.Close()

	if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatalf("设置读取超时失败：%v", err)
	}

	history := readEvent(t, conn)
	if history.Type != "history" {
		t.Fatalf("期望第一条事件是 history，实际得到 %q", history.Type)
	}

	join := readEvent(t, conn)
	if join.Type != "message" || join.Message == nil || join.Message.Type != "system" {
		t.Fatalf("期望收到加入房间的系统消息，实际得到 %#v", join)
	}
	if join.Message.Content != "alice 加入了 general" {
		t.Fatalf("期望收到中文加入提示，实际得到 %q", join.Message.Content)
	}

	if err := conn.WriteJSON(map[string]string{"content": "hello world"}); err != nil {
		t.Fatalf("发送消息失败：%v", err)
	}

	chatEvent := readEvent(t, conn)
	if chatEvent.Type != "message" || chatEvent.Message == nil {
		t.Fatalf("期望收到聊天消息事件，实际得到 %#v", chatEvent)
	}
	if chatEvent.Message.Content != "hello world" {
		t.Fatalf("期望消息内容正确回传，实际得到 %q", chatEvent.Message.Content)
	}
	if chatEvent.Message.Sender != "alice" {
		t.Fatalf("期望发送者为 alice，实际得到 %q", chatEvent.Message.Sender)
	}
}

func TestSanitizeRoomSupportsChinese(t *testing.T) {
	if got := sanitizeRoom(" 大厅交流区 "); got != "大厅交流区" {
		t.Fatalf("期望中文房间名能保留，实际得到 %q", got)
	}

	if got := sanitizeRoom("Team 讨论室"); got != "team讨论室" {
		t.Fatalf("期望房间名被规范化后保留中英文，实际得到 %q", got)
	}

	if got := sanitizeRoom("%%%"); got != "大厅" {
		t.Fatalf("期望无效房间名回退到默认房间，实际得到 %q", got)
	}
}

func readEvent(t *testing.T, conn *websocket.Conn) testEvent {
	t.Helper()

	var event testEvent
	if err := conn.ReadJSON(&event); err != nil {
		t.Fatalf("读取事件失败：%v", err)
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
