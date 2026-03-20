package tunnel

import (
	"sync"
	"time"
)

type Manager struct {
	active *ActiveTunnel
	mu     sync.Mutex
}

type ActiveTunnel struct {
	Name        string
	Interface   string
	Endpoint    string
	ConnectedAt time.Time
}

func NewManager() *Manager {
	return &Manager{}
}

func (m *Manager) SetActive(name, iface, endpoint string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if name == "" {
		m.active = nil
		return
	}
	m.active = &ActiveTunnel{
		Name:        name,
		Interface:   iface,
		Endpoint:    endpoint,
		ConnectedAt: time.Now(),
	}
}

func (m *Manager) GetActive() *ActiveTunnel {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.active
}
