package yubikey

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/razqqm/wg-yubikey-manager/pkg/models"
)

const registryTag = "5fc10f" // retired PIV data object for config registry

// releaseYubiKey kills scdaemon and gpg-agent to release smart card
// and clear all cached passphrases.
func releaseYubiKey() {
	if gpgconf, err := exec.LookPath("gpgconf"); err == nil {
		exec.Command(gpgconf, "--kill", "scdaemon").Run()
		exec.Command(gpgconf, "--kill", "gpg-agent").Run()
	}
}
const maxSlots = 255         // 5f0001 to 5f00ff

type Manager struct {
	ykmanPath string
	gpgPath   string
}

func NewManager() *Manager {
	ykman, _ := exec.LookPath("ykman")
	if ykman == "" {
		ykman = "/opt/homebrew/bin/ykman"
	}
	gpg, _ := exec.LookPath("gpg")
	if gpg == "" {
		gpg = "/opt/homebrew/bin/gpg"
	}
	return &Manager{ykmanPath: ykman, gpgPath: gpg}
}

func (m *Manager) Detect() (*models.YubiKeyInfo, error) {
	out, err := exec.Command(m.ykmanPath, "info").CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("ykman info failed: %w", err)
	}
	info := &models.YubiKeyInfo{}
	output := string(out)

	re := regexp.MustCompile(`Serial number:\s+(\d+)`)
	if match := re.FindStringSubmatch(output); len(match) > 1 {
		if serial, err := strconv.ParseUint(match[1], 10, 32); err == nil {
			info.Serial = uint32(serial)
		}
	}
	re = regexp.MustCompile(`Firmware version:\s+(.+)`)
	if match := re.FindStringSubmatch(output); len(match) > 1 {
		info.Version = strings.TrimSpace(match[1])
	}
	re = regexp.MustCompile(`Form factor:\s+(.+)`)
	if match := re.FindStringSubmatch(output); len(match) > 1 {
		info.FormFactor = strings.TrimSpace(match[1])
	}
	return info, nil
}

func (m *Manager) YkmanPath() string  { return m.ykmanPath }
func (m *Manager) GpgPath() string    { return m.gpgPath }
func (m *Manager) IsConnected() bool  { _, err := m.Detect(); return err == nil }

// ExportAndDecrypt exports an encrypted config from YubiKey and decrypts with GPG.
func (m *Manager) ExportAndDecrypt(tag, pin string) (string, error) {
	exportCmd := exec.Command(m.ykmanPath, "piv", "objects", "export", tag, "-", "-P", pin)
	exportOut, err := exportCmd.Output()
	if err != nil {
		return "", fmt.Errorf("ykman export failed: %w", err)
	}

	// Kill gpg-agent BEFORE decrypt to clear any cached passphrases
	releaseYubiKey()

	gpgCmd := exec.Command(m.gpgPath,
		"--batch", "--pinentry-mode", "loopback",
		"--passphrase", pin, "--decrypt",
		"--no-auto-check-trustdb", "--no-symkey-cache",
	)
	gpgCmd.Stdin = strings.NewReader(string(exportOut))
	decrypted, err := gpgCmd.Output()
	releaseYubiKey()
	if err != nil {
		return "", fmt.Errorf("gpg decrypt failed: %w", err)
	}
	return string(decrypted), nil
}

// ReEncryptSymmetric decrypts a config (any GPG encryption) and re-encrypts
// with symmetric AES256 using the PIN as passphrase. Writes back to same slot.
func (m *Manager) ReEncryptSymmetric(tag, pin string) error {
	// Step 1: Export raw encrypted blob
	exportCmd := exec.Command(m.ykmanPath, "piv", "objects", "export", tag, "-")
	exportOut, err := exportCmd.Output()
	if err != nil {
		return fmt.Errorf("ykman export failed: %w", err)
	}

	// Step 2: Decrypt (supports both asymmetric and symmetric)
	releaseYubiKey()
	gpgDecrypt := exec.Command(m.gpgPath,
		"--batch", "--pinentry-mode", "loopback",
		"--passphrase", pin, "--decrypt",
		"--no-auto-check-trustdb", "--no-symkey-cache",
	)
	gpgDecrypt.Stdin = strings.NewReader(string(exportOut))
	plaintext, err := gpgDecrypt.Output()
	releaseYubiKey()
	if err != nil {
		return fmt.Errorf("decrypt failed: %w", err)
	}

	// Step 3: Re-encrypt with symmetric AES256 using PIN
	gpgEncrypt := exec.Command(m.gpgPath,
		"--batch", "--yes", "--pinentry-mode", "loopback",
		"--passphrase", pin,
		"--symmetric", "--cipher-algo", "AES256",
		"--no-auto-check-trustdb",
	)
	gpgEncrypt.Stdin = strings.NewReader(string(plaintext))
	encrypted, err := gpgEncrypt.Output()
	releaseYubiKey()
	if err != nil {
		return fmt.Errorf("symmetric encrypt failed: %w", err)
	}

	// Step 4: Write back to YubiKey
	tmpFile, err := os.CreateTemp("", "wg-reencrypt-*.gpg")
	if err != nil {
		return fmt.Errorf("temp file: %w", err)
	}
	defer os.Remove(tmpFile.Name())
	if _, err := tmpFile.Write(encrypted); err != nil {
		tmpFile.Close()
		return fmt.Errorf("write temp: %w", err)
	}
	tmpFile.Close()

	importCmd := exec.Command(m.ykmanPath, "piv", "objects", "import", tag, tmpFile.Name(), "-P", pin)
	if out, err := importCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("ykman import failed: %s %w", string(out), err)
	}

	return nil
}

// --- Registry operations ---

// LoadRegistry reads the config registry from the YubiKey (slot 5fc10f).
func (m *Manager) LoadRegistry(pin string) ([]models.TunnelDefinition, error) {
	exportCmd := exec.Command(m.ykmanPath, "piv", "objects", "export", registryTag, "-", "-P", pin)
	out, err := exportCmd.Output()
	if err != nil {
		// Slot empty or not found — return empty list
		return []models.TunnelDefinition{}, nil
	}

	var registry []models.TunnelDefinition
	if err := json.Unmarshal(out, &registry); err != nil {
		return nil, fmt.Errorf("corrupt registry on token: %w", err)
	}
	return registry, nil
}

// SaveRegistry writes the config registry to the YubiKey (slot 5fc10f).
func (m *Manager) SaveRegistry(pin string, registry []models.TunnelDefinition) error {
	data, err := json.Marshal(registry)
	if err != nil {
		return fmt.Errorf("marshal registry: %w", err)
	}

	// Write to temp file, then import to YubiKey
	f, err := os.CreateTemp("", "wg-registry-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())

	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	f.Close()

	cmd := exec.Command(m.ykmanPath, "piv", "objects", "import", registryTag, f.Name(), "-P", pin)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("write registry to token: %w: %s", err, string(out))
	}
	return nil
}

// ScanAndBuildRegistry reads the registry from token. If empty, scans all 5f00XX slots
// to find occupied ones and builds the registry from local config + discovery.
// Everything happens with one PIN entry.
func (m *Manager) ScanAndBuildRegistry(pin string, localTunnels []models.TunnelDefinition) (*models.TokenInfo, error) {
	// Step 1: Try to read existing registry
	registry, _ := m.LoadRegistry(pin)

	// Step 2: Scan occupied slots (5f0001–5f00ff)
	occupied := m.scanOccupiedSlots(pin)

	// Step 3: Build a map of known tags from registry
	knownTags := make(map[string]bool)
	for _, r := range registry {
		knownTags[r.Tag] = true
	}

	// Step 4: Build a map of local names by tag
	localByTag := make(map[string]string)
	for _, lt := range localTunnels {
		localByTag[lt.Tag] = lt.Name
	}

	// Step 5: For each occupied slot not in registry, add it
	changed := false
	for _, tag := range occupied {
		if knownTags[tag] {
			continue
		}
		name := localByTag[tag]
		if name == "" {
			name = "tunnel_" + tag[len(tag)-2:] // e.g. "tunnel_01"
		}
		registry = append(registry, models.TunnelDefinition{Name: name, Tag: tag})
		changed = true
	}

	// Step 6: Save updated registry if changed
	if changed {
		if err := m.SaveRegistry(pin, registry); err != nil {
			// Non-fatal: registry update failed but we still have the data
			_ = err
		}
	}

	return &models.TokenInfo{
		UsedSlots:  len(registry),
		FreeSlots:  maxSlots - len(registry),
		TotalSlots: maxSlots,
		Configs:    registry,
	}, nil
}

// scanOccupiedSlots checks which 5f00XX slots have data (uses PIN for export test).
func (m *Manager) scanOccupiedSlots(pin string) []string {
	var occupied []string
	// Scan first 20 slots for speed (can be extended)
	for i := 1; i <= 20; i++ {
		tag := fmt.Sprintf("5f%04x", i)
		cmd := exec.Command(m.ykmanPath, "piv", "objects", "export", tag, "-", "-P", pin)
		if err := cmd.Run(); err == nil {
			occupied = append(occupied, tag)
		}
	}
	return occupied
}

// ImportConfig encrypts a WG config with GPG, writes it to a free PIV slot, and updates the registry.
func (m *Manager) ImportConfig(pin, name, configText string) (*models.TunnelDefinition, error) {
	// Load current registry
	registry, err := m.LoadRegistry(pin)
	if err != nil {
		return nil, err
	}

	// Check name uniqueness
	for _, r := range registry {
		if r.Name == name {
			return nil, fmt.Errorf("tunnel %q already exists on token", name)
		}
	}

	// Find free slot
	tag, err := m.findFreeSlot(pin, registry)
	if err != nil {
		return nil, err
	}

	// Encrypt config with GPG (symmetric, passphrase = PIN)
	gpgCmd := exec.Command(m.gpgPath,
		"--batch", "--yes", "--pinentry-mode", "loopback",
		"--passphrase", pin,
		"--symmetric", "--cipher-algo", "AES256",
		"--no-auto-check-trustdb",
	)
	gpgCmd.Stdin = strings.NewReader(configText)
	encrypted, err := gpgCmd.Output()
	releaseYubiKey()
	if err != nil {
		return nil, fmt.Errorf("gpg encrypt failed: %w", err)
	}

	// Write encrypted config to temp file
	f, err := os.CreateTemp("", "wg-config-*.gpg")
	if err != nil {
		return nil, err
	}
	defer os.Remove(f.Name())

	if _, err := f.Write(encrypted); err != nil {
		f.Close()
		return nil, err
	}
	f.Close()

	// Import to YubiKey PIV slot
	cmd := exec.Command(m.ykmanPath, "piv", "objects", "import", tag, f.Name(), "-P", pin)
	if out, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("write config to token slot %s: %w: %s", tag, err, string(out))
	}

	// Update registry
	def := models.TunnelDefinition{Name: name, Tag: tag, CreatedAt: time.Now().Format("2006-01-02 15:04")}
	registry = append(registry, def)
	if err := m.SaveRegistry(pin, registry); err != nil {
		return nil, fmt.Errorf("config saved to %s but registry update failed: %w", tag, err)
	}

	return &def, nil
}

// DeleteConfig removes a config from YubiKey and updates the registry.
func (m *Manager) DeleteConfig(pin, name string) error {
	registry, err := m.LoadRegistry(pin)
	if err != nil {
		return err
	}

	var newRegistry []models.TunnelDefinition
	for _, r := range registry {
		if r.Name != name {
			newRegistry = append(newRegistry, r)
		}
	}

	if len(newRegistry) == len(registry) {
		return fmt.Errorf("tunnel %q not found on token", name)
	}

	return m.SaveRegistry(pin, newRegistry)
}

// GetTokenInfo returns slot usage info.
func (m *Manager) GetTokenInfo(pin string) (*models.TokenInfo, error) {
	registry, err := m.LoadRegistry(pin)
	if err != nil {
		return nil, err
	}

	return &models.TokenInfo{
		UsedSlots:  len(registry),
		FreeSlots:  maxSlots - len(registry),
		TotalSlots: maxSlots,
		Configs:    registry,
	}, nil
}

// isSlotEmpty checks if a PIV object slot is empty on the YubiKey.
func (m *Manager) IsSlotEmpty(tag string) bool {
	cmd := exec.Command(m.ykmanPath, "piv", "objects", "export", tag, "-")
	err := cmd.Run()
	return err != nil // error = slot empty or unreadable
}

// findFreeSlot finds the first slot that is both not in registry AND physically empty on token.
func (m *Manager) findFreeSlot(pin string, registry []models.TunnelDefinition) (string, error) {
	used := make(map[string]bool)
	for _, r := range registry {
		used[r.Tag] = true
	}

	for i := 1; i <= maxSlots; i++ {
		tag := fmt.Sprintf("5f%04x", i)
		if used[tag] {
			continue
		}
		// Double-check: physically verify slot is empty on the token
		if m.IsSlotEmpty(tag) {
			return tag, nil
		}
	}
	return "", fmt.Errorf("no free slots on token")
}
