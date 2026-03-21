.PHONY: dev build clean test lint frontend install uninstall

APP_NAME := wg-yubikey-manager
BUILD_DIR := build
APP_BUNDLE := $(BUILD_DIR)/WG YubiKey Manager.app
INSTALL_DIR := /Applications/WG YubiKey Manager.app
LAUNCH_AGENT := ~/Library/LaunchAgents/ae.ilia.wg-yubikey-manager.plist
BUNDLE_ID := ae.ilia.wg-yubikey-manager

frontend:
	cd frontend && npm install && npm run build

build: frontend
	@mkdir -p "$(APP_BUNDLE)/Contents/MacOS"
	@mkdir -p "$(APP_BUNDLE)/Contents/Resources"
	CGO_LDFLAGS="-framework UniformTypeIdentifiers" go build -tags production -o "$(APP_BUNDLE)/Contents/MacOS/$(APP_NAME)" ./cmd/$(APP_NAME)
	@cp -f resources/appicon.icns "$(APP_BUNDLE)/Contents/Resources/" 2>/dev/null || true
	@echo "Built: $(APP_BUNDLE)"

run: build
	"$(APP_BUNDLE)/Contents/MacOS/$(APP_NAME)"

install: build
	@echo "Installing to /Applications..."
	@rm -rf "$(INSTALL_DIR)"
	@cp -R "$(APP_BUNDLE)" "$(INSTALL_DIR)"
	@echo "Creating LaunchAgent for autostart..."
	@mkdir -p ~/Library/LaunchAgents
	@cat > $(LAUNCH_AGENT) <<'PLIST'
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>ae.ilia.wg-yubikey-manager</string>
    <key>Program</key>
    <string>/Applications/WG YubiKey Manager.app/Contents/MacOS/wg-yubikey-manager</string>
    <key>RunAtLoad</key>
    <true/>
    <key>KeepAlive</key>
    <false/>
    <key>ProcessType</key>
    <string>Interactive</string>
</dict>
</plist>
PLIST
	@launchctl unload $(LAUNCH_AGENT) 2>/dev/null || true
	@launchctl load $(LAUNCH_AGENT)
	@echo "Installed and autostart enabled."

uninstall:
	@echo "Removing..."
	@launchctl unload $(LAUNCH_AGENT) 2>/dev/null || true
	@rm -f $(LAUNCH_AGENT)
	@rm -rf "$(INSTALL_DIR)"
	@echo "Uninstalled."

clean:
	rm -rf $(BUILD_DIR)
	rm -rf frontend/dist
	rm -rf frontend/node_modules
	go clean

test:
	go test -v ./...

lint:
	golangci-lint run ./...
