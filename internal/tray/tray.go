package tray

import (
	"github.com/razqqm/wg-yubikey-manager/internal/config"
	"github.com/razqqm/wg-yubikey-manager/internal/tunnel"

	"fyne.io/systray"
)

// Tray manages the macOS menu bar icon and menu.
type Tray struct {
	config *config.Manager
	tunnel *tunnel.Manager

	// Callbacks
	onShowWindow func()
	onDisconnect func()
	onQuit       func()

	statusItem     *systray.MenuItem
	disconnectItem *systray.MenuItem
	tunnelItems    []*systray.MenuItem
}

// New creates a new Tray instance.
func New(cfg *config.Manager, tun *tunnel.Manager) *Tray {
	return &Tray{
		config: cfg,
		tunnel: tun,
	}
}

// SetCallbacks sets the callback functions for tray actions.
func (t *Tray) SetCallbacks(onShowWindow, onDisconnect, onQuit func()) {
	t.onShowWindow = onShowWindow
	t.onDisconnect = onDisconnect
	t.onQuit = onQuit
}

// Run starts the system tray. Call this from a goroutine.
func (t *Tray) Run() {
	systray.Run(t.onReady, t.onExit)
}

func (t *Tray) onReady() {
	systray.SetIcon(iconDisconnected)
	systray.SetTooltip("WG YubiKey Manager")

	t.statusItem = systray.AddMenuItem("Disconnected", "Current status")
	t.statusItem.Disable()

	systray.AddSeparator()

	// Tunnel items
	tunnels := t.config.ListTunnels()
	for _, def := range tunnels {
		item := systray.AddMenuItem("Connect: "+def.Name, "Connect to "+def.Name)
		t.tunnelItems = append(t.tunnelItems, item)

		go func(menuItem *systray.MenuItem) {
			for range menuItem.ClickedCh {
				if t.onShowWindow != nil {
					t.onShowWindow()
				}
			}
		}(item)
	}

	systray.AddSeparator()

	t.disconnectItem = systray.AddMenuItem("Disconnect", "Disconnect active tunnel")
	t.disconnectItem.Disable()

	systray.AddSeparator()

	showItem := systray.AddMenuItem("Open Manager...", "Show main window")
	quitItem := systray.AddMenuItem("Quit", "Quit application")

	go func() {
		for {
			select {
			case <-t.disconnectItem.ClickedCh:
				if t.onDisconnect != nil {
					t.onDisconnect()
				}
			case <-showItem.ClickedCh:
				if t.onShowWindow != nil {
					t.onShowWindow()
				}
			case <-quitItem.ClickedCh:
				if t.onQuit != nil {
					t.onQuit()
				}
			}
		}
	}()
}

func (t *Tray) onExit() {}

// UpdateStatus updates the tray icon and menu based on connection state.
func (t *Tray) UpdateStatus(connected bool, tunnelName string) {
	if t.statusItem == nil {
		return
	}

	if connected {
		systray.SetIcon(iconConnected)
		t.statusItem.SetTitle("Connected: " + tunnelName)
		t.disconnectItem.Enable()
		for _, item := range t.tunnelItems {
			item.Disable()
		}
	} else {
		systray.SetIcon(iconDisconnected)
		t.statusItem.SetTitle("Disconnected")
		t.disconnectItem.Disable()
		for _, item := range t.tunnelItems {
			item.Enable()
		}
	}
}
