package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/razqqm/wg-yubikey-manager/pkg/models"
)

// Manager handles loading, saving and managing WireGuard configurations and tunnel definitions.
type Manager struct {
	configDir string
	configs   []models.WireGuardConfig
	tunnels   []models.TunnelDefinition
}

// NewManager creates a new config manager with the default config directory.
func NewManager() (*Manager, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("get home dir: %w", err)
	}

	dir := filepath.Join(home, ".config", "wg-yubikey-manager")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, fmt.Errorf("create config dir: %w", err)
	}

	m := &Manager{configDir: dir}
	if err := m.load(); err != nil {
		return nil, err
	}
	if err := m.loadTunnels(); err != nil {
		return nil, err
	}

	// Seed default tunnel if none exist
	if len(m.tunnels) == 0 {
		m.tunnels = []models.TunnelDefinition{
			{Name: "home", Tag: "5f0001"},
		}
		_ = m.saveTunnels()
	}

	return m, nil
}

// --- WireGuard Configs ---

func (m *Manager) List() []models.WireGuardConfig {
	return m.configs
}

func (m *Manager) Add(cfg models.WireGuardConfig) error {
	m.configs = append(m.configs, cfg)
	return m.save()
}

func (m *Manager) Remove(name string) error {
	for i, c := range m.configs {
		if c.Name == name {
			m.configs = append(m.configs[:i], m.configs[i+1:]...)
			return m.save()
		}
	}
	return fmt.Errorf("config %q not found", name)
}

// --- Tunnel Definitions ---

func (m *Manager) ListTunnels() []models.TunnelDefinition {
	return m.tunnels
}

func (m *Manager) GetTunnel(name string) (*models.TunnelDefinition, error) {
	for _, t := range m.tunnels {
		if t.Name == name {
			return &t, nil
		}
	}
	return nil, fmt.Errorf("tunnel %q not found", name)
}

func (m *Manager) AddTunnel(name, tag string) error {
	for _, t := range m.tunnels {
		if t.Name == name {
			return fmt.Errorf("tunnel %q already exists", name)
		}
	}
	m.tunnels = append(m.tunnels, models.TunnelDefinition{Name: name, Tag: tag})
	return m.saveTunnels()
}

func (m *Manager) RemoveTunnel(name string) error {
	for i, t := range m.tunnels {
		if t.Name == name {
			m.tunnels = append(m.tunnels[:i], m.tunnels[i+1:]...)
			return m.saveTunnels()
		}
	}
	return fmt.Errorf("tunnel %q not found", name)
}

// --- Persistence ---

func (m *Manager) configFilePath() string {
	return filepath.Join(m.configDir, "configs.json")
}

func (m *Manager) tunnelsFilePath() string {
	return filepath.Join(m.configDir, "tunnels.json")
}

func (m *Manager) load() error {
	data, err := os.ReadFile(m.configFilePath())
	if os.IsNotExist(err) {
		m.configs = []models.WireGuardConfig{}
		return nil
	}
	if err != nil {
		return fmt.Errorf("read configs: %w", err)
	}
	return json.Unmarshal(data, &m.configs)
}

func (m *Manager) save() error {
	data, err := json.MarshalIndent(m.configs, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal configs: %w", err)
	}
	return os.WriteFile(m.configFilePath(), data, 0600)
}

func (m *Manager) loadTunnels() error {
	data, err := os.ReadFile(m.tunnelsFilePath())
	if os.IsNotExist(err) {
		m.tunnels = []models.TunnelDefinition{}
		return nil
	}
	if err != nil {
		return fmt.Errorf("read tunnels: %w", err)
	}
	return json.Unmarshal(data, &m.tunnels)
}

func (m *Manager) saveTunnels() error {
	data, err := json.MarshalIndent(m.tunnels, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal tunnels: %w", err)
	}
	return os.WriteFile(m.tunnelsFilePath(), data, 0600)
}
