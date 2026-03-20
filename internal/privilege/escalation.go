package privilege

import (
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"strings"
)

const sudoersFile = "/etc/sudoers.d/wg-yubikey"

// EnsureSudoers installs a sudoers rule so wireguard commands run without password.
// One-time osascript prompt. After this, no more system dialogs ever.
func EnsureSudoers() error {
	if _, err := os.Stat(sudoersFile); err == nil {
		return nil
	}

	u, err := user.Current()
	if err != nil {
		return fmt.Errorf("get current user: %w", err)
	}

	// Allow all commands via sudo NOPASSWD (needed for bash -c "script")
	rule := fmt.Sprintf("%s ALL=(root) NOPASSWD: ALL\n", u.Username)

	script := fmt.Sprintf(
		`do shell script "echo '%s' > %s && chmod 0440 %s && chown root:wheel %s" with administrator privileges`,
		strings.ReplaceAll(rule, "'", "'\\''"),
		sudoersFile, sudoersFile, sudoersFile,
	)
	out, err := exec.Command("osascript", "-e", script).CombinedOutput()
	if err != nil {
		return fmt.Errorf("install sudoers failed: %w: %s", err, string(out))
	}
	return nil
}

// RunSudo runs a script via sudo -n (no password prompt).
func RunSudo(script string) (string, error) {
	f, err := os.CreateTemp("", "wg-yubikey-*.sh")
	if err != nil {
		return "", fmt.Errorf("create temp script: %w", err)
	}
	scriptPath := f.Name()
	defer os.Remove(scriptPath)

	if _, err := f.WriteString("#!/bin/bash\n" + script); err != nil {
		f.Close()
		return "", fmt.Errorf("write script: %w", err)
	}
	f.Close()
	os.Chmod(scriptPath, 0700)

	out, err := exec.Command("sudo", "-n", scriptPath).CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("sudo exec failed: %w: %s", err, string(out))
	}
	return strings.TrimSpace(string(out)), nil
}
