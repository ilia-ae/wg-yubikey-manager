package yubikey

import (
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"

	"github.com/razqqm/wg-yubikey-manager/pkg/models"
)

// Manager handles YubiKey interactions via ykman CLI.
type Manager struct {
	ykmanPath string
	gpgPath   string
}

// NewManager creates a new YubiKey manager, locating required CLI tools.
func NewManager() *Manager {
	ykman, _ := exec.LookPath("ykman")
	if ykman == "" {
		ykman = "/opt/homebrew/bin/ykman"
	}
	gpg, _ := exec.LookPath("gpg")
	if gpg == "" {
		gpg = "/opt/homebrew/bin/gpg"
	}
	return &Manager{
		ykmanPath: ykman,
		gpgPath:   gpg,
	}
}

// Detect checks if a YubiKey is connected and returns its info.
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

// YkmanPath returns the path to the ykman binary.
func (m *Manager) YkmanPath() string {
	return m.ykmanPath
}

// GpgPath returns the path to the gpg binary.
func (m *Manager) GpgPath() string {
	return m.gpgPath
}

// IsConnected returns true if a YubiKey is currently detected.
func (m *Manager) IsConnected() bool {
	_, err := m.Detect()
	return err == nil
}

// ExportAndDecrypt exports an encrypted config from YubiKey PIV storage and decrypts it with GPG.
// Replicates: ykman piv objects export <tag> - -P <pin> | gpg --decrypt
func (m *Manager) ExportAndDecrypt(tag, pin string) (string, error) {
	// Step 1: export from YubiKey PIV
	exportCmd := exec.Command(m.ykmanPath, "piv", "objects", "export", tag, "-", "-P", pin)
	exportOut, err := exportCmd.Output()
	if err != nil {
		return "", fmt.Errorf("ykman export failed: %w", err)
	}

	// Step 2: decrypt with GPG using the same PIN as passphrase
	gpgCmd := exec.Command(m.gpgPath,
		"--batch",
		"--pinentry-mode", "loopback",
		"--passphrase", pin,
		"--decrypt",
		"--no-auto-check-trustdb",
	)
	gpgCmd.Stdin = strings.NewReader(string(exportOut))
	decrypted, err := gpgCmd.Output()
	if err != nil {
		return "", fmt.Errorf("gpg decrypt failed: %w", err)
	}

	return string(decrypted), nil
}
