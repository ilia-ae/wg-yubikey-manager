package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"github.com/razqqm/wg-yubikey-manager/frontend"
	"github.com/razqqm/wg-yubikey-manager/internal/app"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	appService, err := app.New()
	if err != nil {
		log.Fatalf("failed to initialize application: %v", err)
	}

	wailsApp := application.New(application.Options{
		Name:        "WG YubiKey Manager",
		Description: "WireGuard VPN manager with YubiKey authentication",
		Mac: application.MacOptions{
			ActivationPolicy: application.ActivationPolicyAccessory,
		},
		Services: []application.Service{
			application.NewService(appService),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(frontend.Assets),
		},
	})

	window := wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:     "WG YubiKey Manager",
		Width:     480,
		Height:    780,
		MinWidth:  400,
		MinHeight: 500,
		Hidden:    true,
		Mac: application.MacWindow{
			TitleBar:                application.MacTitleBarHiddenInset,
			Backdrop:                application.MacBackdropTranslucent,
			InvisibleTitleBarHeight: 26,
		},
	})

	// Close button hides the window instead of quitting
	window.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		window.Hide()
		e.Cancel()
	})

	appService.SetWailsApp(wailsApp)
	appService.SetWindow(window)
	appService.InitTray(wailsApp, window)

	if err := wailsApp.Run(); err != nil {
		log.Fatalf("wails error: %v", err)
	}
}
