package app

import (
	"context"
	"fmt"
	"log"
	"strings"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/razqqm/wg-yubikey-manager/internal/config"
	"github.com/razqqm/wg-yubikey-manager/internal/privilege"
	"github.com/razqqm/wg-yubikey-manager/internal/tunnel"
	"github.com/razqqm/wg-yubikey-manager/internal/yubikey"
	"github.com/razqqm/wg-yubikey-manager/pkg/models"
)

// App is the main application struct bound to Wails frontend.
type App struct {
	ctx     context.Context
	config  *config.Manager
	yubikey *yubikey.Manager
	tunnel  *tunnel.Manager
}

// New creates and initializes a new App instance.
func New() (*App, error) {
	cfg, err := config.NewManager()
	if err != nil {
		return nil, fmt.Errorf("config init: %w", err)
	}

	yk := yubikey.NewManager()
	tun := tunnel.NewManager()

	return &App{
		config:  cfg,
		yubikey: yk,
		tunnel:  tun,
	}, nil
}

// Startup is called when the Wails app starts.
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
}

// Shutdown is called when the Wails app exits.
func (a *App) Shutdown(ctx context.Context) {
	log.Println("Application shutting down")
}

// --- Tunnel Operations (exposed to frontend) ---

// GetTunnels returns all configured tunnels with their current status.
func (a *App) GetTunnels() []models.TunnelInfo {
	defs := a.config.ListTunnels()
	active := a.tunnel.GetActive()

	tunnels := make([]models.TunnelInfo, len(defs))
	for i, d := range defs {
		info := models.TunnelInfo{
			Name:   d.Name,
			Tag:    d.Tag,
			Status: "disconnected",
		}
		if active != nil && active.Name == d.Name {
			info.Status = "connected"
			info.Interface = active.Interface
			info.Endpoint = active.Endpoint
			info.ConnectedAt = active.ConnectedAt.Format("15:04:05")
		}
		tunnels[i] = info
	}
	return tunnels
}

// Connect does everything in ONE osascript call:
// ykman export → gpg decrypt → parse config → wireguard-go → wg set → routes → DNS.
// Only ONE macOS admin password prompt. YubiKey PIN is passed inside the script.
func (a *App) Connect(tunnelName string, pin string) error {
	def, err := a.config.GetTunnel(tunnelName)
	if err != nil {
		return fmt.Errorf("unknown tunnel: %w", err)
	}

	a.emitStatus()

	// Build a single shell script that does EVERYTHING
	script := buildConnectScript(def.Tag, pin, tunnelName, a.yubikey.YkmanPath(), a.yubikey.GpgPath())

	output, err := privilege.RunPrivileged(script)
	if err != nil {
		return fmt.Errorf("connect failed: %w", err)
	}

	// Parse the result — last line should be "OK:<utun>:<endpoint>"
	lines := strings.Split(strings.TrimSpace(output), "\n")
	lastLine := lines[len(lines)-1]

	parts := strings.SplitN(lastLine, ":", 3)
	if len(parts) < 2 || parts[0] != "OK" {
		return fmt.Errorf("unexpected output: %s", lastLine)
	}

	utun := parts[1]
	endpoint := ""
	if len(parts) > 2 {
		endpoint = parts[2]
	}

	a.tunnel.SetActive(tunnelName, utun, endpoint)
	a.emitStatus()
	return nil
}

// Disconnect disconnects the active tunnel.
func (a *App) Disconnect() error {
	err := a.tunnel.Disconnect()
	a.emitStatus()
	return err
}

// GetStatus returns the full application status.
func (a *App) GetStatus() models.AppStatus {
	tunnels := a.GetTunnels()
	active := a.tunnel.GetActive()

	status := models.AppStatus{
		YubiKeyConnected: a.yubikey.IsConnected(),
		Tunnels:          tunnels,
	}

	if active != nil {
		for _, t := range tunnels {
			if t.Status == "connected" {
				status.ActiveTunnel = &t
				break
			}
		}
	}

	return status
}

// --- Config Operations (exposed to frontend) ---

func (a *App) AddTunnel(name string, tag string) error {
	if err := a.config.AddTunnel(name, tag); err != nil {
		return err
	}
	a.emitStatus()
	return nil
}

func (a *App) RemoveTunnel(name string) error {
	if err := a.config.RemoveTunnel(name); err != nil {
		return err
	}
	a.emitStatus()
	return nil
}

// --- YubiKey Operations (exposed to frontend) ---

func (a *App) DetectYubiKey() (*models.YubiKeyInfo, error) {
	return a.yubikey.Detect()
}

func (a *App) IsYubiKeyConnected() bool {
	return a.yubikey.IsConnected()
}

// emitStatus sends the current status to the frontend.
func (a *App) emitStatus() {
	if a.ctx != nil {
		wailsRuntime.EventsEmit(a.ctx, "status:update", a.GetStatus())
	}
}

// buildConnectScript creates a single shell script that does the entire connect flow.
// Runs as one osascript call = one admin password prompt.
func buildConnectScript(tag, pin, tunnelName, ykmanPath, gpgPath string) string {
	escapedPin := escapeForShell(pin)

	var sb strings.Builder

	// Kill any leftover wireguard-go
	sb.WriteString("pkill -f wireguard-go 2>/dev/null; sleep 0.3; ")

	// Step 1: Export from YubiKey + decrypt with GPG (all in one pipeline)
	sb.WriteString(fmt.Sprintf(
		"CONFIG=$(%s piv objects export %s - -P '%s' 2>/dev/null | %s --batch --pinentry-mode loopback --passphrase '%s' --decrypt --no-auto-check-trustdb 2>/dev/null) && ",
		ykmanPath, tag, escapedPin, gpgPath, escapedPin,
	))

	// Verify config was decrypted
	sb.WriteString("[ -n \"$CONFIG\" ] || { echo 'FAIL:decrypt'; exit 1; } && ")

	// Step 2: Parse config fields
	sb.WriteString("PRIVKEY=$(echo \"$CONFIG\" | grep PrivateKey | cut -d= -f2- | tr -d ' ') && ")
	sb.WriteString("ADDRESS=$(echo \"$CONFIG\" | grep Address | cut -d= -f2- | tr -d ' ') && ")
	sb.WriteString("DNS=$(echo \"$CONFIG\" | grep DNS | cut -d= -f2- | tr -d ' ') && ")
	sb.WriteString("LISTEN=$(echo \"$CONFIG\" | grep ListenPort | cut -d= -f2- | tr -d ' ') && ")
	sb.WriteString("PEER_PUBKEY=$(echo \"$CONFIG\" | grep PublicKey | cut -d= -f2- | tr -d ' ') && ")
	sb.WriteString("ALLOWED=$(echo \"$CONFIG\" | grep AllowedIPs | cut -d= -f2- | tr -d ' ') && ")
	sb.WriteString("ENDPOINT=$(echo \"$CONFIG\" | grep Endpoint | cut -d= -f2- | tr -d ' ') && ")

	// Step 3: Start wireguard-go
	sb.WriteString("/opt/homebrew/bin/wireguard-go utun && sleep 0.5 && ")

	// Step 4: Get interface name
	sb.WriteString("UTUN=$(/opt/homebrew/bin/wg show interfaces | tail -1) && ")

	// Step 5: Configure WireGuard
	sb.WriteString("echo \"$PRIVKEY\" | /opt/homebrew/bin/wg set $UTUN listen-port ${LISTEN:-0} private-key /dev/stdin peer $PEER_PUBKEY allowed-ips \"$ALLOWED\" endpoint $ENDPOINT && ")

	// Step 6: Set IP address
	sb.WriteString("IP=$(echo $ADDRESS | cut -d/ -f1) && ")
	sb.WriteString("CIDR=$(echo $ADDRESS | cut -d/ -f2) && ")
	sb.WriteString("ifconfig $UTUN inet $IP/$CIDR $IP && ")

	// Step 7: Add routes
	sb.WriteString("IFS=, read -r ROUTE_LIST <<< \"$ALLOWED\" && ")
	sb.WriteString("for R in $ROUTE_LIST; do route -q add -inet $(echo $R | tr -d ' ') -interface $UTUN 2>/dev/null; done; ")

	// Step 8: DNS
	sb.WriteString("if [ -n \"$DNS\" ]; then ")
	sb.WriteString("mkdir -p /etc/resolver && ")
	sb.WriteString(fmt.Sprintf(
		"IFS=, read -r DNS_LIST <<< \"$DNS\" && for D in $DNS_LIST; do echo \"nameserver $(echo $D | tr -d ' ')\"; done > /etc/resolver/%s; ",
		tunnelName,
	))
	sb.WriteString("fi; ")

	// Step 9: Output result
	sb.WriteString("echo \"OK:$UTUN:$ENDPOINT\"")

	return sb.String()
}

func escapeForShell(s string) string {
	return strings.ReplaceAll(s, "'", "'\\''")
}
