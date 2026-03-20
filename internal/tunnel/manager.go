package tunnel

import (
	"fmt"

	"github.com/razqqm/wg-yubikey-manager/pkg/models"
)

// Status represents the current state of a WireGuard tunnel.
type Status int

const (
	StatusDisconnected Status = iota
	StatusConnecting
	StatusConnected
	StatusError
)

// Manager handles WireGuard tunnel lifecycle on macOS.
type Manager struct {
	activeTunnels map[string]Status
}

// NewManager creates a new tunnel manager.
func NewManager() *Manager {
	return &Manager{
		activeTunnels: make(map[string]Status),
	}
}

// Connect establishes a WireGuard tunnel using the given configuration.
func (m *Manager) Connect(cfg models.WireGuardConfig) error {
	// TODO: use wireguard-go or Network Extension to establish tunnel
	m.activeTunnels[cfg.Name] = StatusConnecting
	return fmt.Errorf("not implemented")
}

// Disconnect tears down an active WireGuard tunnel.
func (m *Manager) Disconnect(name string) error {
	if _, ok := m.activeTunnels[name]; !ok {
		return fmt.Errorf("tunnel %q not active", name)
	}
	// TODO: tear down tunnel
	delete(m.activeTunnels, name)
	return nil
}

// GetStatus returns the status of a tunnel by name.
func (m *Manager) GetStatus(name string) Status {
	if s, ok := m.activeTunnels[name]; ok {
		return s
	}
	return StatusDisconnected
}

// ListActive returns names of all active tunnels.
func (m *Manager) ListActive() []string {
	names := make([]string, 0, len(m.activeTunnels))
	for name := range m.activeTunnels {
		names = append(names, name)
	}
	return names
}
