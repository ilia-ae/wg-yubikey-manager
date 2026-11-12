package app

import (
	"context"
	"fmt"
	"log"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/razqqm/wg-yubikey-manager/internal/config"
	"github.com/razqqm/wg-yubikey-manager/internal/privilege"
	"github.com/razqqm/wg-yubikey-manager/internal/tray"
	"github.com/razqqm/wg-yubikey-manager/internal/tunnel"
	"github.com/razqqm/wg-yubikey-manager/internal/wireguard"
	"github.com/razqqm/wg-yubikey-manager/internal/yubikey"
	"github.com/razqqm/wg-yubikey-manager/pkg/models"
)

type App struct {
	ctx         context.Context
	config      *config.Manager
	yubikey     *yubikey.Manager
	tunnel      *tunnel.Manager
	stats       *tunnelStats
	wailsApp    *application.App
	window      *application.WebviewWindow
	trayManager *tray.Manager
	windowReady bool
}

type tunnelStats struct {
	LastHandshake string
	TransferRx    string
	TransferTx    string
	PingMs        string
	PingTarget    string
	PublicKey     string
	PeerKey       string
	ListenPort    string
	AllowedIPs    string
	LocalIP       string
	lastUpdate    time.Time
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

// SetWailsApp stores the Wails v3 application reference.
func (a *App) SetWailsApp(app *application.App) {
	a.wailsApp = app
}

// SetWindow stores the main settings window reference.
func (a *App) SetWindow(w *application.WebviewWindow) {
	a.window = w
}

// InitTray creates the system tray with Wails v3 SystemTray API.
func (a *App) InitTray(app *application.App, window application.Window) {
	a.trayManager = tray.NewManager(app, window)
	a.trayManager.SetCallbacks(a.Connect, a.Disconnect)
}

// ServiceStartup is called by Wails v3 when the app starts (Service interface).
func (a *App) ServiceStartup(ctx context.Context, options application.ServiceOptions) error {
	a.ctx = ctx
	if err := privilege.EnsureSudoers(); err != nil {
		log.Printf("sudoers setup: %v", err)
	}
	a.detectExistingTunnel()

	go func() {
		time.Sleep(3 * time.Second)
		a.updateTrayMenu()
	}()
	return nil
}

// ServiceShutdown is called by Wails v3 when the app shuts down.
func (a *App) ServiceShutdown() error {
	log.Println("Shutting down")
	return nil
}

// detectExistingTunnel checks if wireguard-go is already running and adopts it.
func (a *App) detectExistingTunnel() {
	out, err := exec.Command("pgrep", "-f", "wireguard-go").Output()
	if err != nil || len(strings.TrimSpace(string(out))) == 0 {
		return
	}
	log.Println("detected running wireguard-go, adopting...")

	wgIfaces, err := privilege.RunSudo("/opt/homebrew/bin/wg show interfaces")
	if err != nil || strings.TrimSpace(wgIfaces) == "" {
		return
	}
	iface := strings.Fields(strings.TrimSpace(wgIfaces))[0]

	wgShow, err := privilege.RunSudo(fmt.Sprintf("/opt/homebrew/bin/wg show %s", iface))
	if err != nil {
		return
	}
	endpoint := parseField(wgShow, `endpoint:\s*([\S]+)`)

	tunnelName := "unknown"
	for _, def := range a.config.ListTunnels() {
		tunnelName = def.Name
		break
	}

	a.tunnel.SetActive(tunnelName, iface, endpoint)
	log.Printf("adopted tunnel: %s on %s (endpoint %s)", tunnelName, iface, endpoint)
}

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

// Connect: PIN dialog → ykman+gpg WITHOUT sudo → parse config → wireguard WITH sudo
func (a *App) Connect(tunnelName, pin string) error {
	def, err := a.config.GetTunnel(tunnelName)
	if err != nil {
		return fmt.Errorf("unknown tunnel: %w", err)
	}

	a.tunnel.SetActive("", "", "")
	a.stats = nil

	configText, err := a.yubikey.ExportAndDecrypt(def.Tag, pin)
	if err != nil {
		return fmt.Errorf("YubiKey decrypt failed (wrong PIN?): %w", err)
	}

	cfg, err := wireguard.ParseConfig(configText)
	if err != nil {
		return fmt.Errorf("bad WireGuard config: %w", err)
	}

	script := buildPrivilegedScript(cfg, tunnelName)
	output, err := privilege.RunSudo(script)
	if err != nil {
		return fmt.Errorf("connect failed: %w", err)
	}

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
	script := fmt.Sprintf("pkill -f '^/opt/homebrew/bin/wireguard-go' 2>/dev/null\nrm -f /etc/resolver/%s\necho done", active.Name)
	_, _ = privilege.RunSudo(script)
	a.tunnel.SetActive("", "", "")
	a.stats = nil
	go a.emitStatusDeferred()
	return nil
}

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

	ifOut, err := exec.Command("ifconfig", active.Interface).CombinedOutput()
	if err == nil {
		stats.LocalIP = parseField(string(ifOut), `inet\s+([\d.]+)`)
	}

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
func (a *App) IsYubiKeyConnected() bool                    { return a.yubikey.IsConnected() }

func (a *App) LoadFromToken(pin string) (*models.TokenInfo, error) {
	localTunnels := a.config.ListTunnels()
	info, err := a.yubikey.ScanAndBuildRegistry(pin, localTunnels)
	if err != nil {
		return nil, err
	}
	for _, def := range info.Configs {
		_ = a.config.AddTunnel(def.Name, def.Tag)
	}
	a.emitStatus()
	return info, nil
}

func (a *App) ImportConfig(pin, name, configText string) error {
	if err := wireguard.ValidateConfig(configText); err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}
	def, err := a.yubikey.ImportConfig(pin, name, configText)
	if err != nil {
		return err
	}
	_ = a.config.AddTunnel(def.Name, def.Tag)
	a.emitStatus()
	return nil
}

func (a *App) GetTokenInfo(pin string) (*models.TokenInfo, error) {
	return a.yubikey.GetTokenInfo(pin)
}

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

func (a *App) ReEncryptTunnel(pin, name string) error {
	def, err := a.config.GetTunnel(name)
	if err != nil {
		return fmt.Errorf("tunnel not found: %w", err)
	}
	return a.yubikey.ReEncryptSymmetric(def.Tag, pin)
}

func (a *App) DeleteFromToken(pin, name string) error {
	if err := a.yubikey.DeleteConfig(pin, name); err != nil {
		return err
	}
	_ = a.config.RemoveTunnel(name)
	a.emitStatus()
	return nil
}

func (a *App) updateTrayMenu() {
	if a.trayManager == nil {
		return
	}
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
	a.trayManager.UpdateMenu(items, activeName)
}

// MarkWindowReady is called from frontend when it's mounted.
func (a *App) MarkWindowReady() {
	a.windowReady = true
}

func (a *App) emitStatus() {
	a.updateTrayMenu()
	if a.wailsApp != nil && a.windowReady {
		a.wailsApp.Event.Emit("status:update", a.GetStatus())
	}
}

// buildPrivilegedScript creates a script with ONLY the commands that need root.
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

	// Kill only our own wireguard-go: a bare "pkill -f wireguard-go" also takes down
	// unrelated wireguard-go instances (other tools ship their own binary).
	sb.WriteString("pkill -f '^/opt/homebrew/bin/wireguard-go' 2>/dev/null || true\n")
	sb.WriteString("sleep 0.3\n")
	sb.WriteString("BEFORE=\" $(/opt/homebrew/bin/wg show interfaces 2>/dev/null) \"\n")
	sb.WriteString("/opt/homebrew/bin/wireguard-go utun 2>/dev/null\n")
	sb.WriteString("sleep 0.5\n")
	// "wg show interfaces" prints every interface on one line, so "tail -1" returns
	// "utun11 utun100" whenever another tunnel is already up, and every command below
	// gets a bogus interface name. Take the interface that appeared instead.
	sb.WriteString("UTUN=\"\"\n")
	sb.WriteString("for IF in $(/opt/homebrew/bin/wg show interfaces 2>/dev/null); do\n")
	sb.WriteString("  case \"$BEFORE\" in *\" $IF \"*) ;; *) UTUN=\"$IF\" ;; esac\n")
	sb.WriteString("done\n")
	sb.WriteString("if [ -z \"$UTUN\" ]; then echo 'ERR: wireguard-go created no interface'; exit 1; fi\n")

	// A fixed listen-port makes wg fail with "Address already in use" whenever another
	// WireGuard instance already holds it, and then nothing is applied at all: the
	// interface stays UP but unconfigured. The port is irrelevant for a client tunnel,
	// so fall back to an ephemeral one rather than reporting a broken tunnel as up.
	sb.WriteString(fmt.Sprintf(
		"wg_apply() { echo '%s' | /opt/homebrew/bin/wg set \"$UTUN\" $1 private-key /dev/stdin peer %s allowed-ips '%s' endpoint %s; }\n",
		escapeShell(cfg.Interface.PrivateKey),
		cfg.Peer.PublicKey,
		cfg.Peer.AllowedIPs,
		cfg.Peer.Endpoint,
	))
	sb.WriteString(fmt.Sprintf("if ! ERR=$(wg_apply \"listen-port %d\" 2>&1); then\n", listenPort))
	sb.WriteString(fmt.Sprintf("  echo \"WARN: listen-port %d unavailable ($ERR), falling back to an ephemeral port\"\n", listenPort))
	sb.WriteString("  if ! ERR=$(wg_apply \"\" 2>&1); then echo \"ERR: wg set failed: $ERR\"; exit 1; fi\n")
	sb.WriteString("fi\n")

	sb.WriteString(fmt.Sprintf("if ! ifconfig \"$UTUN\" inet %s/%s %s; then echo \"ERR: could not address $UTUN\"; exit 1; fi\n", ip, cidr, ip))

	for _, route := range strings.Split(cfg.Peer.AllowedIPs, ",") {
		route = strings.TrimSpace(route)
		if route != "" {
			sb.WriteString(fmt.Sprintf("route -q add -inet %s -interface \"$UTUN\" >/dev/null 2>&1 || echo \"WARN: route %s not added\"\n", route, route))
		}
	}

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
