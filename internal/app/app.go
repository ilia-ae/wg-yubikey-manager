package app

import (
	"context"
	"fmt"
	"log"
	"os/exec"
	"regexp"
	"strings"
	"time"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/razqqm/wg-yubikey-manager/internal/config"
	"github.com/razqqm/wg-yubikey-manager/internal/privilege"
	"github.com/razqqm/wg-yubikey-manager/internal/tray"
	"github.com/razqqm/wg-yubikey-manager/internal/tunnel"
	"github.com/razqqm/wg-yubikey-manager/internal/wireguard"
	"github.com/razqqm/wg-yubikey-manager/internal/yubikey"
	"github.com/razqqm/wg-yubikey-manager/pkg/models"
)

type App struct {
	ctx          context.Context
	config       *config.Manager
	yubikey      *yubikey.Manager
	tunnel       *tunnel.Manager
	stats        *tunnelStats
	windowReady  bool
}

type tunnelStats struct {
	LastHandshake string
	TransferRx    string
	TransferTx    string
	PingMs        string
	PingTarget    string
	PublicKey      string
	PeerKey        string
	ListenPort     string
	AllowedIPs     string
	LocalIP        string
	lastUpdate     time.Time
}

func New() (*App, error) {
	cfg, err := config.NewManager()
	if err != nil {
		return nil, fmt.Errorf("config init: %w", err)
	}
	return &App{
		config:  cfg,
		yubikey: yubikey.NewManager(),
		tunnel:  tunnel.NewManager(),
	}, nil
}

func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
	if err := privilege.EnsureSudoers(); err != nil {
		log.Printf("sudoers setup: %v", err)
	}
	a.detectExistingTunnel()
	tray.SetCallbacks(a.Connect, a.Disconnect)
	tray.SetShowWindow(func() {
		wailsRuntime.WindowShow(a.ctx)
	})
	tray.Init()
	go func() {
		time.Sleep(3 * time.Second)
		a.updateTrayMenu()
	}()
}

// detectExistingTunnel checks if wireguard-go is already running and adopts it.
func (a *App) detectExistingTunnel() {
	// Check if wireguard-go is running
	out, err := exec.Command("pgrep", "-f", "wireguard-go").Output()
	if err != nil || len(strings.TrimSpace(string(out))) == 0 {
		return
	}
	log.Println("detected running wireguard-go, adopting...")

	// Get interface name
	wgIfaces, err := privilege.RunSudo("/opt/homebrew/bin/wg show interfaces")
	if err != nil || strings.TrimSpace(wgIfaces) == "" {
		return
	}
	iface := strings.Fields(strings.TrimSpace(wgIfaces))[0]

	// Get endpoint from wg show
	wgShow, err := privilege.RunSudo(fmt.Sprintf("/opt/homebrew/bin/wg show %s", iface))
	if err != nil {
		return
	}
	endpoint := parseField(wgShow, `endpoint:\s*([\S]+)`)

	// Try to match endpoint to a known tunnel
	tunnelName := "unknown"
	for _, def := range a.config.ListTunnels() {
		// We can't easily check the config without decrypting, so match by checking
		// if there's only one tunnel defined — use that name
		tunnelName = def.Name
		break
	}

	a.tunnel.SetActive(tunnelName, iface, endpoint)
	log.Printf("adopted tunnel: %s on %s (endpoint %s)", tunnelName, iface, endpoint)
}

func (a *App) Shutdown(ctx context.Context) { log.Println("Shutting down") }

func (a *App) GetTunnels() []models.TunnelInfo {
	defs := a.config.ListTunnels()
	active := a.tunnel.GetActive()

	tunnels := make([]models.TunnelInfo, len(defs))
	for i, d := range defs {
		info := models.TunnelInfo{Name: d.Name, Tag: d.Tag, Status: "disconnected"}
		if active != nil && active.Name == d.Name {
			info.Status = "connected"
			info.Interface = active.Interface
			info.Endpoint = active.Endpoint
			info.ConnectedAt = active.ConnectedAt.Format("15:04:05")
			info.Uptime = formatDuration(time.Since(active.ConnectedAt))
			if a.stats != nil {
				info.LastHandshake = a.stats.LastHandshake
				info.TransferRx = a.stats.TransferRx
				info.TransferTx = a.stats.TransferTx
				info.PingMs = a.stats.PingMs
				info.PingTarget = a.stats.PingTarget
				info.PublicKey = a.stats.PublicKey
				info.PeerKey = a.stats.PeerKey
				info.ListenPort = a.stats.ListenPort
				info.AllowedIPs = a.stats.AllowedIPs
				info.LocalIP = a.stats.LocalIP
			}
		}
		tunnels[i] = info
	}
	return tunnels
}

// Connect: PIN dialog → ykman+gpg WITHOUT sudo → parse config → wireguard WITH sudo (one system prompt)
func (a *App) Connect(tunnelName, pin string) error {
	def, err := a.config.GetTunnel(tunnelName)
	if err != nil {
		return fmt.Errorf("unknown tunnel: %w", err)
	}

	// Clear any stale active tunnel state
	a.tunnel.SetActive("", "", "")
	a.stats = nil

	// STEP 1: Decrypt config from YubiKey — NO SUDO, runs as current user
	configText, err := a.yubikey.ExportAndDecrypt(def.Tag, pin)
	if err != nil {
		return fmt.Errorf("YubiKey decrypt failed (wrong PIN?): %w", err)
	}

	// STEP 2: Parse WireGuard config in Go
	cfg, err := wireguard.ParseConfig(configText)
	if err != nil {
		return fmt.Errorf("bad WireGuard config: %w", err)
	}

	// STEP 3: Build privileged script with ONLY wireguard commands — this triggers ONE system auth dialog
	script := buildPrivilegedScript(cfg, tunnelName)
	output, err := privilege.RunSudo(script)
	if err != nil {
		return fmt.Errorf("connect failed: %w", err)
	}

	// Find "OK:" marker in output
	var utun, endpoint string
	for _, part := range strings.Fields(output) {
		if strings.HasPrefix(part, "OK:") {
			pieces := strings.SplitN(part, ":", 3)
			if len(pieces) >= 2 {
				utun = pieces[1]
			}
			if len(pieces) >= 3 {
				endpoint = pieces[2]
			}
			break
		}
	}
	if utun == "" {
		return fmt.Errorf("could not detect interface: %s", output)
	}

	a.tunnel.SetActive(tunnelName, utun, endpoint)
	a.stats = nil
	go a.refreshStats()
	go a.emitStatusDeferred()
	return nil
}

func (a *App) Disconnect() error {
	active := a.tunnel.GetActive()
	if active == nil {
		return nil
	}
	script := fmt.Sprintf("pkill -f wireguard-go 2>/dev/null\nrm -f /etc/resolver/%s\necho done", active.Name)
	_, _ = privilege.RunSudo(script)
	a.tunnel.SetActive("", "", "")
	a.stats = nil
	go a.emitStatusDeferred()
	return nil
}

// emitStatusDeferred waits briefly then updates tray from a clean goroutine.
func (a *App) emitStatusDeferred() {
	time.Sleep(500 * time.Millisecond)
	a.emitStatus()
}

func (a *App) GetStatus() models.AppStatus {
	active := a.tunnel.GetActive()
	if active != nil && active.Name != "" {
		if a.stats == nil || time.Since(a.stats.lastUpdate) > 8*time.Second {
			go a.refreshStats()
		}
	}
	tunnels := a.GetTunnels()
	status := models.AppStatus{YubiKeyConnected: a.yubikey.IsConnected(), Tunnels: tunnels}
	if active != nil && active.Name != "" {
		for _, t := range tunnels {
			if t.Status == "connected" {
				status.ActiveTunnel = &t
				break
			}
		}
	}
	return status
}

func (a *App) refreshStats() {
	active := a.tunnel.GetActive()
	if active == nil || active.Interface == "" {
		return
	}
	stats := &tunnelStats{lastUpdate: time.Now()}

	// wg show — sudo works without password now
	wgOut, err := privilege.RunSudo(
		fmt.Sprintf("/opt/homebrew/bin/wg show %s", active.Interface),
	)
	if err == nil {
		stats.LastHandshake = parseField(wgOut, `latest handshake:\s*(.+)`)
		stats.TransferRx, stats.TransferTx = parseTransfer(wgOut)
		stats.PublicKey = parseField(wgOut, `public key:\s*(.+)`)
		stats.PeerKey = parseField(wgOut, `peer:\s*(.+)`)
		stats.ListenPort = parseField(wgOut, `listening port:\s*(\d+)`)
		stats.AllowedIPs = parseField(wgOut, `allowed ips:\s*(.+)`)
	}

	// ifconfig — get local tunnel IP
	ifOut, err := exec.Command("ifconfig", active.Interface).CombinedOutput()
	if err == nil {
		stats.LocalIP = parseField(string(ifOut), `inet\s+([\d.]+)`)
	}

	// Ping through tunnel — gateway is usually .1 of the allowed subnet
	if stats.AllowedIPs != "" {
		gateway := guessGateway(stats.AllowedIPs)
		if gateway != "" {
			pingOut, err := exec.Command("ping", "-c", "1", "-t", "2", gateway).CombinedOutput()
			if err == nil {
				stats.PingMs = parsePingAvg(string(pingOut))
				stats.PingTarget = gateway
			} else {
				stats.PingMs = "timeout"
				stats.PingTarget = gateway
			}
		}
	}

	a.stats = stats
}

func parseField(text, pattern string) string {
	re := regexp.MustCompile(pattern)
	if m := re.FindStringSubmatch(text); len(m) > 1 {
		return strings.TrimSpace(m[1])
	}
	return ""
}

func parseTransfer(text string) (rx, tx string) {
	re := regexp.MustCompile(`transfer:\s*([\d.]+\s*\S+)\s*received,\s*([\d.]+\s*\S+)\s*sent`)
	if m := re.FindStringSubmatch(text); len(m) > 2 {
		return m[1], m[2]
	}
	return "", ""
}

func parsePingAvg(output string) string {
	re := regexp.MustCompile(`time[=<]\s*([\d.]+)\s*ms`)
	if m := re.FindStringSubmatch(output); len(m) > 1 {
		return m[1] + " ms"
	}
	return ""
}

// guessGateway derives gateway IP from allowed IPs (e.g. 10.180.5.0/24 → 10.180.5.1)
func guessGateway(allowedIPs string) string {
	first := strings.Split(allowedIPs, ",")[0]
	first = strings.TrimSpace(first)
	ip := strings.Split(first, "/")[0]
	parts := strings.Split(ip, ".")
	if len(parts) == 4 {
		parts[3] = "1"
		return strings.Join(parts, ".")
	}
	return ""
}

func formatDuration(d time.Duration) string {
	d = d.Round(time.Second)
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	s := int(d.Seconds()) % 60
	if h > 0 {
		return fmt.Sprintf("%dh %dm %ds", h, m, s)
	}
	if m > 0 {
		return fmt.Sprintf("%dm %ds", m, s)
	}
	return fmt.Sprintf("%ds", s)
}

func (a *App) AddTunnel(name, tag string) error {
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

func (a *App) DetectYubiKey() (*models.YubiKeyInfo, error) { return a.yubikey.Detect() }
func (a *App) IsYubiKeyConnected() bool                     { return a.yubikey.IsConnected() }

// --- Token operations (registry + import) ---

// LoadFromToken scans the YubiKey: reads registry, discovers occupied slots,
// auto-builds registry if empty, syncs to local config. One PIN, one call.
func (a *App) LoadFromToken(pin string) (*models.TokenInfo, error) {
	localTunnels := a.config.ListTunnels()

	info, err := a.yubikey.ScanAndBuildRegistry(pin, localTunnels)
	if err != nil {
		return nil, err
	}

	// Sync discovered configs to local config
	for _, def := range info.Configs {
		_ = a.config.AddTunnel(def.Name, def.Tag)
	}

	a.emitStatus()
	return info, nil
}

// ImportConfig validates and imports a WG config to the YubiKey token.
func (a *App) ImportConfig(pin, name, configText string) error {
	// Validate config
	if err := wireguard.ValidateConfig(configText); err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}

	// Import to YubiKey
	def, err := a.yubikey.ImportConfig(pin, name, configText)
	if err != nil {
		return err
	}

	// Add to local config
	_ = a.config.AddTunnel(def.Name, def.Tag)

	a.emitStatus()
	return nil
}

// GetTokenInfo returns slot usage info from YubiKey.
func (a *App) GetTokenInfo(pin string) (*models.TokenInfo, error) {
	return a.yubikey.GetTokenInfo(pin)
}

// GetNextFreeSlot returns the next free slot tag for display in the import dialog.
func (a *App) GetNextFreeSlot(pin string) (string, error) {
	registry, _ := a.yubikey.LoadRegistry(pin)
	used := make(map[string]bool)
	for _, r := range registry {
		used[r.Tag] = true
	}
	for i := 1; i <= 255; i++ {
		tag := fmt.Sprintf("5f%04x", i)
		if !used[tag] && a.yubikey.IsSlotEmpty(tag) {
			return tag, nil
		}
	}
	return "", fmt.Errorf("no free slots")
}

// ReEncryptTunnel re-encrypts a tunnel config with symmetric encryption using PIN.
func (a *App) ReEncryptTunnel(pin, name string) error {
	def, err := a.config.GetTunnel(name)
	if err != nil {
		return fmt.Errorf("tunnel not found: %w", err)
	}
	return a.yubikey.ReEncryptSymmetric(def.Tag, pin)
}

// DeleteFromToken removes a config from YubiKey and local config.
func (a *App) DeleteFromToken(pin, name string) error {
	if err := a.yubikey.DeleteConfig(pin, name); err != nil {
		return err
	}
	_ = a.config.RemoveTunnel(name)
	a.emitStatus()
	return nil
}

func (a *App) updateTrayMenu() {
	defs := a.config.ListTunnels()
	active := a.tunnel.GetActive()
	var items []tray.TunnelMenuItem
	activeName := ""
	for _, d := range defs {
		item := tray.TunnelMenuItem{Name: d.Name, CreatedAt: d.CreatedAt}
		if active != nil && active.Name == d.Name {
			item.Connected = true
			item.Iface = active.Interface
			item.Endpoint = active.Endpoint
			activeName = d.Name
			item.Uptime = formatDuration(time.Since(active.ConnectedAt))
			if a.stats != nil {
				item.LocalIP = a.stats.LocalIP
				item.Ping = a.stats.PingMs
				item.Handshake = a.stats.LastHandshake
				if a.stats.TransferRx != "" || a.stats.TransferTx != "" {
					item.Transfer = fmt.Sprintf("↓%s ↑%s", a.stats.TransferRx, a.stats.TransferTx)
				}
			}
		}
		items = append(items, item)
	}
	tray.UpdateMenu(items, activeName)
}

// MarkWindowReady is called from frontend when it's mounted.
func (a *App) MarkWindowReady() {
	a.windowReady = true
}

func (a *App) emitStatus() {
	a.updateTrayMenu()
	if a.ctx != nil && a.windowReady {
		status := a.GetStatus()
		wailsRuntime.EventsEmit(a.ctx, "status:update", status)
	}
}

// buildPrivilegedScript creates a script with ONLY the commands that need root.
// ykman + gpg are NOT here — they already ran as current user.
func buildPrivilegedScript(cfg *models.WireGuardConfig, tunnelName string) string {
	address := cfg.Interface.Address
	parts := strings.SplitN(address, "/", 2)
	ip := parts[0]
	cidr := "32"
	if len(parts) > 1 {
		cidr = parts[1]
	}
	listenPort := cfg.Interface.ListenPort

	var sb strings.Builder

	sb.WriteString("pkill -f wireguard-go 2>/dev/null || true\n")
	sb.WriteString("sleep 0.3\n")
	sb.WriteString("/opt/homebrew/bin/wireguard-go utun 2>/dev/null\n")
	sb.WriteString("sleep 0.5\n")
	sb.WriteString("UTUN=$(/opt/homebrew/bin/wg show interfaces | tail -1)\n")

	// wg set — private key via stdin
	sb.WriteString(fmt.Sprintf(
		"echo '%s' | /opt/homebrew/bin/wg set \"$UTUN\" listen-port %d private-key /dev/stdin peer %s allowed-ips '%s' endpoint %s\n",
		escapeShell(cfg.Interface.PrivateKey),
		listenPort,
		cfg.Peer.PublicKey,
		cfg.Peer.AllowedIPs,
		cfg.Peer.Endpoint,
	))

	sb.WriteString(fmt.Sprintf("ifconfig \"$UTUN\" inet %s/%s %s\n", ip, cidr, ip))

	// Routes
	for _, route := range strings.Split(cfg.Peer.AllowedIPs, ",") {
		route = strings.TrimSpace(route)
		if route != "" {
			sb.WriteString(fmt.Sprintf("route -q add -inet %s -interface \"$UTUN\" >/dev/null 2>&1 || true\n", route))
		}
	}

	// DNS
	if cfg.Interface.DNS != "" {
		sb.WriteString("mkdir -p /etc/resolver\n")
		var ns []string
		for _, d := range strings.Split(cfg.Interface.DNS, ",") {
			d = strings.TrimSpace(d)
			if d != "" {
				ns = append(ns, "nameserver "+d)
			}
		}
		sb.WriteString(fmt.Sprintf("printf '%s\\n' > /etc/resolver/%s\n", strings.Join(ns, "\\n"), tunnelName))
	}

	sb.WriteString(fmt.Sprintf("echo 'OK:'\"$UTUN\"':%s'\n", cfg.Peer.Endpoint))

	return sb.String()
}

func escapeShell(s string) string {
	return strings.ReplaceAll(s, "'", "'\\''")
}
