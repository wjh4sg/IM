package chat

import "sync"

type Manager struct {
	mu           sync.Mutex
	hubs         map[string]*roomEntry
	historyLimit int
}

type roomEntry struct {
	hub  *Hub
	refs int
}

func NewManager(historyLimit int) *Manager {
	return &Manager{
		hubs:         make(map[string]*roomEntry),
		historyLimit: historyLimit,
	}
}

func (m *Manager) Hub(room string) *Hub {
	m.mu.Lock()
	defer m.mu.Unlock()

	entry, ok := m.hubs[room]
	if ok {
		entry.refs++
		return entry.hub
	}

	hub := NewHub(room, m.historyLimit)
	m.hubs[room] = &roomEntry{
		hub:  hub,
		refs: 1,
	}
	go hub.Run()
	return hub
}

func (m *Manager) LeaveRoom(room string, hub *Hub) {
	m.mu.Lock()
	defer m.mu.Unlock()

	entry, ok := m.hubs[room]
	if !ok || entry.hub != hub {
		return
	}

	entry.refs--
	if entry.refs > 0 {
		return
	}

	delete(m.hubs, room)
	hub.Stop()
}
