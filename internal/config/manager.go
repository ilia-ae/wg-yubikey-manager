package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/razqqm/wg-yubikey-manager/pkg/models"
)

// Manager handles loading, saving and managing WireGuard configurations.
type Manager struct {
	configDir string
	configs   []models.WireGuardConfig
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
	return m, nil
}

// List returns all stored WireGuard configurations.
func (m *Manager) List() []models.WireGuardConfig {
	return m.configs
}

// Add adds a new WireGuard configuration.
func (m *Manager) Add(cfg models.WireGuardConfig) error {
	m.configs = append(m.configs, cfg)
	return m.save()
}

// Remove removes a WireGuard configuration by name.
func (m *Manager) Remove(name string) error {
	for i, c := range m.configs {
		if c.Name == name {
			m.configs = append(m.configs[:i], m.configs[i+1:]...)
			return m.save()
		}
	}
	return fmt.Errorf("config %q not found", name)
}

func (m *Manager) configFilePath() string {
	return filepath.Join(m.configDir, "configs.json")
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
