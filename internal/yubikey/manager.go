package yubikey

import (
	"fmt"
)

// Manager handles YubiKey interactions for key storage and authentication.
type Manager struct {
	connected bool
}

// NewManager creates a new YubiKey manager.
func NewManager() *Manager {
	return &Manager{}
}

// Detect checks if a YubiKey is connected.
func (m *Manager) Detect() error {
	// TODO: use piv-go or equivalent to detect YubiKey
	return fmt.Errorf("not implemented")
}

// IsConnected returns whether a YubiKey is currently detected.
func (m *Manager) IsConnected() bool {
	return m.connected
}

// StorePrivateKey stores a WireGuard private key on the YubiKey.
func (m *Manager) StorePrivateKey(slot uint32, privateKey []byte) error {
	// TODO: implement PIV key storage
	return fmt.Errorf("not implemented")
}

// RetrievePrivateKey retrieves a WireGuard private key from the YubiKey.
func (m *Manager) RetrievePrivateKey(slot uint32, pin string) ([]byte, error) {
	// TODO: implement PIV key retrieval
	return nil, fmt.Errorf("not implemented")
}

// ListSlots lists used key slots on the YubiKey.
func (m *Manager) ListSlots() ([]uint32, error) {
	// TODO: implement slot listing
	return nil, fmt.Errorf("not implemented")
}
