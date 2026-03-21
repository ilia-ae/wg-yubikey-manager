.PHONY: dev build clean test lint frontend install uninstall

APP_NAME := wg-yubikey-manager
BUILD_DIR := build

frontend:
	cd frontend && npm install && npm run build

build: frontend
	@mkdir -p "$(BUILD_DIR)/WG YubiKey Manager.app/Contents/MacOS"
	@mkdir -p "$(BUILD_DIR)/WG YubiKey Manager.app/Contents/Resources"
	CGO_LDFLAGS="-framework UniformTypeIdentifiers" go build -tags production -o "$(BUILD_DIR)/WG YubiKey Manager.app/Contents/MacOS/$(APP_NAME)" ./cmd/$(APP_NAME)
	@cp -f resources/appicon.icns "$(BUILD_DIR)/WG YubiKey Manager.app/Contents/Resources/" 2>/dev/null || true
	@echo "Built: $(BUILD_DIR)/WG YubiKey Manager.app"

run: build
	"$(BUILD_DIR)/WG YubiKey Manager.app/Contents/MacOS/$(APP_NAME)"

install: build
	@chmod +x scripts/install.sh
	@bash scripts/install.sh

uninstall:
	@launchctl unload ~/Library/LaunchAgents/ae.ilia.wg-yubikey-manager.plist 2>/dev/null || true
	@rm -f ~/Library/LaunchAgents/ae.ilia.wg-yubikey-manager.plist
	@rm -rf "/Applications/WG YubiKey Manager.app"
	@echo "Uninstalled."

clean:
	rm -rf $(BUILD_DIR)
	rm -rf frontend/dist
	go clean

test:
	go test -v ./...

lint:
	golangci-lint run ./...
