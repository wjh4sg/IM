package main

import (
	_ "embed"
	"encoding/json"
	"log"
	"net"
	"net/http"
	"net/url"
	"strings"

	"go-im/internal/buildinfo"
	"go-im/internal/chat"

	"github.com/gorilla/websocket"
)

//go:embed web/index.html
var indexHTML []byte

type Server struct {
	manager  *chat.Manager
	upgrader websocket.Upgrader
}

func NewServer(historyLimit int) *Server {
	return &Server{
		manager: chat.NewManager(historyLimit),
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin: func(r *http.Request) bool {
				return sameOrigin(r)
			},
		},
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handleIndex)
	mux.HandleFunc("/healthz", s.handleHealth)
	mux.HandleFunc("/infoz", s.handleInfo)
	mux.HandleFunc("/ws", s.handleWebSocket)
	return mux
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(indexHTML)
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}

func (s *Server) handleInfo(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := json.NewEncoder(w).Encode(buildinfo.Current()); err != nil {
		http.Error(w, "encode build info", http.StatusInternalServerError)
	}
}

func (s *Server) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	name := sanitizeName(r.URL.Query().Get("name"), "Guest")
	room := sanitizeRoom(r.URL.Query().Get("room"))

	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("websocket upgrade failed: %v", err)
		return
	}

	hub := s.manager.Hub(room)
	client := chat.NewClient(hub, conn, name, func() {
		s.manager.LeaveRoom(room, hub)
	})

	go client.WritePump()
	hub.Register(client)
	client.ReadPump()
}

func sanitizeName(value string, fallback string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return fallback
	}

	var b strings.Builder
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z':
			b.WriteRune(r)
		case r >= 'A' && r <= 'Z':
			b.WriteRune(r)
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == '-' || r == '_' || r == ' ':
			b.WriteRune(r)
		case r > 127:
			b.WriteRune(r)
		}
	}

	cleaned := strings.TrimSpace(b.String())
	if cleaned == "" {
		return fallback
	}
	if len([]rune(cleaned)) > 24 {
		return string([]rune(cleaned)[:24])
	}
	return cleaned
}

func sanitizeRoom(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	if value == "" {
		return "general"
	}

	var b strings.Builder
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z':
			b.WriteRune(r)
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == '-' || r == '_':
			b.WriteRune(r)
		}
	}

	room := b.String()
	if room == "" {
		return "general"
	}
	return room
}

func sameOrigin(r *http.Request) bool {
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	if origin == "" {
		return true
	}

	parsed, err := url.Parse(origin)
	if err != nil {
		return false
	}

	return sameHostPort(parsed.Host, r.Host)
}

func sameHostPort(left string, right string) bool {
	leftHost, leftPort := splitHostPort(left)
	rightHost, rightPort := splitHostPort(right)
	return strings.EqualFold(leftHost, rightHost) && leftPort == rightPort
}

func splitHostPort(value string) (string, string) {
	host, port, err := net.SplitHostPort(value)
	if err == nil {
		return host, port
	}

	defaultPort := "80"
	if strings.Contains(value, ":443") {
		defaultPort = "443"
	}
	return value, defaultPort
}
