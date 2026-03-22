package tray

import (
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// TunnelMenuItem represents a tunnel in the tray menu.
type TunnelMenuItem struct {
	Name      string
	Connected bool
	Iface     string
	Endpoint  string
	LocalIP   string
	Uptime    string
	Ping      string
	Handshake string
	Transfer  string
	CreatedAt string
}

// ConnectFunc is called when user clicks Connect in tray menu.
type ConnectFunc func(name, pin string) error

// DisconnectFunc is called when user clicks Disconnect.
type DisconnectFunc func() error

// Manager manages the system tray and its menu.
type Manager struct {
	app          *application.App
	systray      *application.SystemTray
	window       application.Window
	connectFn    ConnectFunc
	disconnectFn DisconnectFunc
}

// NewManager creates a new tray Manager with Wails v3 SystemTray.
func NewManager(app *application.App, window application.Window) *Manager {
	m := &Manager{app: app, window: window}

	tray := app.SystemTray.New()
	tray.SetLabel("◻")

	// Initial menu
	menu := app.NewMenu()
	menu.Add("Disconnected").SetEnabled(false)
	menu.AddSeparator()
	menu.Add("Settings...").SetAccelerator(",").OnClick(func(ctx *application.Context) {
		m.ShowSettings()
	})
	menu.Add("Quit").SetAccelerator("q").OnClick(func(ctx *application.Context) {
		app.Quit()
	})
	tray.SetMenu(menu)

	m.systray = tray
	return m
}

// SetCallbacks sets the Go functions that tray menu actions will invoke.
func (m *Manager) SetCallbacks(onConnect ConnectFunc, onDisconnect DisconnectFunc) {
	m.connectFn = onConnect
	m.disconnectFn = onDisconnect
}

// ShowSettings shows the settings window.
func (m *Manager) ShowSettings() {
	if m.window != nil {
		m.window.Show()
		m.window.Focus()
	}
}

// UpdateMenu rebuilds the tray menu with current tunnel state.
func (m *Manager) UpdateMenu(tunnels []TunnelMenuItem, activeName string) {
	menu := m.app.NewMenu()

	if activeName != "" {
		m.systray.SetLabel("◼")
	} else {
		m.systray.SetLabel("◻")
	}

	if len(tunnels) > 0 {
		for _, t := range tunnels {
			if t.Connected {
				// Connected tunnel — Disconnect action
				title := fmt.Sprintf("◼ %s  —  Disconnect", t.Name)
				menu.Add(title).OnClick(func(ctx *application.Context) {
					if m.disconnectFn != nil {
						go func() {
							_ = m.disconnectFn()
						}()
					}
				})

				// Detail rows (disabled, informational)
				if t.LocalIP != "" || t.Iface != "" {
					menu.Add(fmt.Sprintf("    %s • %s", t.LocalIP, t.Iface)).SetEnabled(false)
				}
				if t.Endpoint != "" {
					menu.Add(fmt.Sprintf("    %s", t.Endpoint)).SetEnabled(false)
				}
				if t.Ping != "" || t.Uptime != "" {
					line := "    "
					if t.Ping != "" {
						line += "Ping: " + t.Ping
					}
					if t.Ping != "" && t.Uptime != "" {
						line += " • "
					}
					if t.Uptime != "" {
						line += "Uptime: " + t.Uptime
					}
					menu.Add(line).SetEnabled(false)
				}
				if t.Handshake != "" || t.Transfer != "" {
					line := "    "
					if t.Handshake != "" {
						line += "HS: " + t.Handshake
					}
					if t.Handshake != "" && t.Transfer != "" {
						line += " • "
					}
					if t.Transfer != "" {
						line += t.Transfer
					}
					menu.Add(line).SetEnabled(false)
				}

				// Tooltip
				m.systray.SetTooltip(fmt.Sprintf("%s on %s\n%s", t.Name, t.Iface, t.Endpoint))

			} else {
				// Disconnected tunnel — Connect action
				name := t.Name // capture for closure
				title := fmt.Sprintf("◻ %s  —  Connect", name)
				menu.Add(title).OnClick(func(ctx *application.Context) {
					go func() {
						pin := AskPin(name)
						if pin == "" {
							return
						}
						if m.connectFn != nil {
							if err := m.connectFn(name, pin); err != nil {
								ShowError(friendlyError(err.Error()))
							}
						}
					}()
				})
			}
		}
	} else {
		menu.Add("No tunnels").SetEnabled(false)
	}

	if activeName == "" {
		m.systray.SetTooltip("WG YubiKey Manager — Disconnected")
	}

	menu.AddSeparator()
	menu.Add("Settings...").SetAccelerator(",").OnClick(func(ctx *application.Context) {
		m.ShowSettings()
	})
	menu.Add("Quit").SetAccelerator("q").OnClick(func(ctx *application.Context) {
		m.app.Quit()
	})

	m.systray.SetMenu(menu)
}
