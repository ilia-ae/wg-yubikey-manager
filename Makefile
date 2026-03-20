.PHONY: dev build clean test lint frontend

APP_NAME := wg-yubikey-manager
BUILD_DIR := build

frontend:
	cd frontend && npm install && npm run build

build: frontend
	@mkdir -p $(BUILD_DIR)
	CGO_LDFLAGS="-framework UniformTypeIdentifiers" go build -tags production -o $(BUILD_DIR)/$(APP_NAME) ./cmd/$(APP_NAME)

run: build
	./$(BUILD_DIR)/$(APP_NAME)

clean:
	rm -rf $(BUILD_DIR)
	rm -rf frontend/dist
	rm -rf frontend/node_modules
	go clean

test:
	go test -v ./...

lint:
	golangci-lint run ./...
