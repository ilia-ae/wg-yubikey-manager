package tray

import (
	"fmt"
	"os/exec"
	"strings"
)

// AskPin shows a native macOS PIN dialog via osascript subprocess.
func AskPin(tunnelName string) string {
	script := fmt.Sprintf(
		`tell application "System Events" to return text returned of (display dialog "Enter YubiKey PIN to connect to %s:" default answer "" with hidden answer with title "WG YubiKey Manager")`,
		tunnelName,
	)
	out, err := exec.Command("osascript", "-e", script).Output()
	if err != nil {
		return "" // user cancelled or error
	}
	return strings.TrimSpace(string(out))
}

// ShowError shows a native macOS error dialog.
func ShowError(msg string) {
	script := fmt.Sprintf(
		`display dialog "%s" with title "WG YubiKey Manager" buttons {"OK"} default button "OK" with icon stop`,
		msg,
	)
	exec.Command("osascript", "-e", script).Run()
}

func friendlyError(msg string) string {
	switch {
	case strings.Contains(msg, "decrypt failed"):
		return "Wrong PIN. Please try again."
	case strings.Contains(msg, "ykman"):
		return "YubiKey not found or not responding."
	case strings.Contains(msg, "could not detect interface"):
		return "Failed to create VPN tunnel."
	default:
		return msg
	}
}
