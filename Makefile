.PHONY: build run clean test lint

APP_NAME := wg-yubikey-manager
BUILD_DIR := build

build:
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(APP_NAME) ./cmd/$(APP_NAME)

run: build
	./$(BUILD_DIR)/$(APP_NAME)

clean:
	rm -rf $(BUILD_DIR)
	go clean

test:
	go test -v ./...

lint:
	golangci-lint run ./...
