package app

import (
	"fmt"

	"github.com/razqqm/wg-yubikey-manager/internal/config"
	"github.com/razqqm/wg-yubikey-manager/internal/tunnel"
	"github.com/razqqm/wg-yubikey-manager/internal/yubikey"
)

// App is the main application struct that ties all components together.
type App struct {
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

// Run starts the application UI and event loop.
func (a *App) Run() error {
	// TODO: start native macOS UI
	return nil
}
