package tunnel

import (
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/razqqm/wg-yubikey-manager/internal/privilege"
	"github.com/razqqm/wg-yubikey-manager/pkg/models"
)

// Manager handles WireGuard tunnel lifecycle on macOS.
type Manager struct {
	active *ActiveTunnel
	mu     sync.Mutex
}

// ActiveTunnel holds info about the currently connected tunnel.
type ActiveTunnel struct {
	Name        string
	Interface   string
	Endpoint    string
	ConnectedAt time.Time
}

// NewManager creates a new tunnel manager.
func NewManager() *Manager {
	return &Manager{}
}

// Connect establishes a WireGuard tunnel using the given configuration.
// All privileged operations are batched into a single osascript call.
func (m *Manager) Connect(name string, cfg *models.WireGuardConfig) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// If there's an existing tunnel (e.g. leftover from crash), clear state
	if m.active != nil {
		m.active = nil
	}

	address := cfg.Interface.Address
	listenPort := cfg.Interface.ListenPort

	// Split address into IP and CIDR
	ipParts := strings.SplitN(address, "/", 2)
	ip := ipParts[0]
	cidr := "32"
	if len(ipParts) > 1 {
		cidr = ipParts[1]
	}

	// Build the privileged script — all steps in one osascript call (one admin prompt)
	var sb strings.Builder

	// Kill any leftover wireguard-go first
	sb.WriteString("pkill -f wireguard-go 2>/dev/null; sleep 0.3; ")

	// Step 1: Start wireguard-go
	sb.WriteString("/opt/homebrew/bin/wireguard-go utun && sleep 0.5 && ")

	// Step 2: Get the new interface name
	sb.WriteString("UTUN=$(/opt/homebrew/bin/wg show interfaces | tail -1) && ")

	// Step 3: Configure WireGuard peer — private key via stdin
	// Use printf to avoid issues with special chars in the key
	sb.WriteString(fmt.Sprintf(
		"printf '%%s' '%s' | /opt/homebrew/bin/wg set $UTUN listen-port %d private-key /dev/stdin peer %s allowed-ips '%s' endpoint %s && ",
		escapeForShell(cfg.Interface.PrivateKey),
		listenPort,
		cfg.Peer.PublicKey,
		cfg.Peer.AllowedIPs,
		cfg.Peer.Endpoint,
	))

	// Step 4: Set IP address
	sb.WriteString(fmt.Sprintf("ifconfig $UTUN inet %s/%s %s && ", ip, cidr, ip))

	// Step 5: Add routes
	allowedIPs := strings.Split(cfg.Peer.AllowedIPs, ",")
	for _, route := range allowedIPs {
		route = strings.TrimSpace(route)
		if route != "" {
			sb.WriteString(fmt.Sprintf("route -q add -inet %s -interface $UTUN 2>/dev/null; ", route))
		}
	}

	// Step 6: Set up DNS resolver
	if cfg.Interface.DNS != "" {
		sb.WriteString("mkdir -p /etc/resolver && ")
		dnsServers := strings.Split(cfg.Interface.DNS, ",")
		var nameservers []string
		for _, d := range dnsServers {
			d = strings.TrimSpace(d)
			if d != "" {
				nameservers = append(nameservers, fmt.Sprintf("nameserver %s", d))
			}
		}
		sb.WriteString(fmt.Sprintf(
			"printf '%s\\n' > /etc/resolver/%s; ",
			strings.Join(nameservers, `\n`),
			name,
		))
	}

	// Step 7: Return the interface name
	sb.WriteString("echo $UTUN")

	output, err := privilege.RunPrivileged(sb.String())
	if err != nil {
		return fmt.Errorf("connect failed: %w", err)
	}

	// Parse interface name from output (last line)
	lines := strings.Split(strings.TrimSpace(output), "\n")
	utun := lines[len(lines)-1]

	m.active = &ActiveTunnel{
		Name:        name,
		Interface:   utun,
		Endpoint:    cfg.Peer.Endpoint,
		ConnectedAt: time.Now(),
	}

	return nil
}

// Disconnect tears down the active WireGuard tunnel.
func (m *Manager) Disconnect() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	name := ""
	if m.active != nil {
		name = m.active.Name
	}

	script := "pkill -f wireguard-go 2>/dev/null; "
	if name != "" {
		script += fmt.Sprintf("rm -f /etc/resolver/%s; ", name)
	}
	// Clean up any resolver files
	script += "echo done"

	_, err := privilege.RunPrivileged(script)
	if err != nil {
		// Even if sudo fails, clear local state
		m.active = nil
		return fmt.Errorf("disconnect failed: %w", err)
	}

	m.active = nil
	return nil
}

// GetActive returns the currently active tunnel, or nil.
func (m *Manager) GetActive() *ActiveTunnel {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.active
}

// DetectExisting checks if wireguard-go is running (no sudo needed).
func (m *Manager) DetectExisting() {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Check if wireguard-go process is running — no sudo required
	out, err := exec.Command("pgrep", "-f", "wireguard-go").Output()
	if err != nil || strings.TrimSpace(string(out)) == "" {
		return
	}

	// There's a wireguard-go running. Mark as existing but don't block.
	m.active = &ActiveTunnel{
		Name:        "unknown",
		Interface:   "utun?",
		Endpoint:    "",
		ConnectedAt: time.Now(),
	}
}

// SetActive sets the active tunnel state (called after successful connect).
func (m *Manager) SetActive(name, iface, endpoint string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.active = &ActiveTunnel{
		Name:        name,
		Interface:   iface,
		Endpoint:    endpoint,
		ConnectedAt: time.Now(),
	}
}

// escapeForShell escapes single quotes in a string for safe use in shell.
func escapeForShell(s string) string {
	return strings.ReplaceAll(s, "'", "'\\''")
}
