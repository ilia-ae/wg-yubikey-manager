package app

import (
	"context"
	"fmt"
	"log"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/razqqm/wg-yubikey-manager/internal/config"
	"github.com/razqqm/wg-yubikey-manager/internal/tray"
	"github.com/razqqm/wg-yubikey-manager/internal/tunnel"
	"github.com/razqqm/wg-yubikey-manager/internal/wireguard"
	"github.com/razqqm/wg-yubikey-manager/internal/yubikey"
	"github.com/razqqm/wg-yubikey-manager/pkg/models"
)

// App is the main application struct bound to Wails frontend.
type App struct {
	ctx     context.Context
	config  *config.Manager
	yubikey *yubikey.Manager
	tunnel  *tunnel.Manager
	tray    *tray.Tray
}

// New creates and initializes a new App instance.
func New() (*App, error) {
	cfg, err := config.NewManager()
	if err != nil {
		return nil, fmt.Errorf("config init: %w", err)
	}

	yk := yubikey.NewManager()
	tun := tunnel.NewManager()
	t := tray.New(cfg, tun)

	return &App{
		config:  cfg,
		yubikey: yk,
		tunnel:  tun,
		tray:    t,
	}, nil
}

// Startup is called when the Wails app starts.
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx

	// Detect if a tunnel is already running from a previous session
	a.tunnel.DetectExisting()

	// Start system tray
	a.tray.SetCallbacks(
		func() { wailsRuntime.WindowShow(a.ctx) },    // onShowWindow
		func() { _ = a.Disconnect() },                  // onDisconnect
		func() { wailsRuntime.Quit(a.ctx) },            // onQuit
	)
	go a.tray.Run()

	// Update tray with initial state
	active := a.tunnel.GetActive()
	if active != nil {
		a.tray.UpdateStatus(true, active.Name)
	}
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
		if active != nil && (active.Name == d.Name || active.Name == "unknown") {
			info.Status = "connected"
			info.Interface = active.Interface
			info.Endpoint = active.Endpoint
			info.ConnectedAt = active.ConnectedAt.Format("15:04:05")
		}
		tunnels[i] = info
	}
	return tunnels
}

// Connect connects to a tunnel by name using the provided YubiKey PIN.
func (a *App) Connect(tunnelName string, pin string) error {
	// Look up tunnel definition
	def, err := a.config.GetTunnel(tunnelName)
	if err != nil {
		return fmt.Errorf("unknown tunnel: %w", err)
	}

	// Emit connecting status
	a.emitStatus()

	// Step 1: Export and decrypt config from YubiKey
	configText, err := a.yubikey.ExportAndDecrypt(def.Tag, pin)
	if err != nil {
		return fmt.Errorf("failed to decrypt config from YubiKey: %w", err)
	}

	// Step 2: Parse WireGuard config
	cfg, err := wireguard.ParseConfig(configText)
	if err != nil {
		return fmt.Errorf("failed to parse WireGuard config: %w", err)
	}
	cfg.Name = tunnelName

	// Step 3: Establish tunnel
	if err := a.tunnel.Connect(tunnelName, cfg); err != nil {
		return fmt.Errorf("failed to connect: %w", err)
	}

	a.emitStatus()
	return nil
}

// Disconnect disconnects the active tunnel.
func (a *App) Disconnect() error {
	if err := a.tunnel.Disconnect(); err != nil {
		return err
	}
	a.emitStatus()
	return nil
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
		// Find the matching tunnel in the list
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

// AddTunnel adds a new tunnel definition.
func (a *App) AddTunnel(name string, tag string) error {
	if err := a.config.AddTunnel(name, tag); err != nil {
		return err
	}
	a.emitStatus()
	return nil
}

// RemoveTunnel removes a tunnel definition.
func (a *App) RemoveTunnel(name string) error {
	if err := a.config.RemoveTunnel(name); err != nil {
		return err
	}
	a.emitStatus()
	return nil
}

// --- YubiKey Operations (exposed to frontend) ---

// DetectYubiKey checks if a YubiKey is connected and returns its info.
func (a *App) DetectYubiKey() (*models.YubiKeyInfo, error) {
	return a.yubikey.Detect()
}

// IsYubiKeyConnected returns whether a YubiKey is detected.
func (a *App) IsYubiKeyConnected() bool {
	return a.yubikey.IsConnected()
}

// emitStatus sends the current status to the frontend and updates the tray.
func (a *App) emitStatus() {
	status := a.GetStatus()
	if a.ctx != nil {
		wailsRuntime.EventsEmit(a.ctx, "status:update", status)
	}
	if a.tray != nil {
		if status.ActiveTunnel != nil {
			a.tray.UpdateStatus(true, status.ActiveTunnel.Name)
		} else {
			a.tray.UpdateStatus(false, "")
		}
	}
}
