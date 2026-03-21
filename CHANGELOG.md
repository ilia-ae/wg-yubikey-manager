# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0] — 2026-03-21

### Added

- **YubiKey PIV Integration**
  - Store encrypted WireGuard configs on YubiKey PIV data slots (`5f0001`–`5f00ff`)
  - GPG AES-256 encryption with PIN as passphrase
  - Automatic slot registry management (slot `5fc10f`)
  - Slot discovery and auto-registry rebuild
  - Support for up to 255 tunnel configurations per YubiKey

- **WireGuard Tunnel Management**
  - Connect/disconnect tunnels with one click
  - Live connection statistics (handshake, transfer RX/TX, latency, uptime)
  - Automatic route and DNS resolver configuration
  - Config import via paste or file upload with validation
  - Multi-tunnel support with local config persistence

- **macOS Native UI**
  - Wails v2 + Svelte 4 desktop application
  - Translucent window with glassmorphism design
  - Dark and light theme support
  - Menu bar tray icon (NSStatusItem via CGO)
  - Connected/disconnected status indicators

- **Security**
  - Zero-disk-exposure key management
  - In-memory-only key decryption at connection time
  - Private key passed via stdin (never CLI arguments)
  - One-time sudoers rule installation via macOS auth dialog
  - Passwordless sudo for subsequent privileged operations

- **Build System**
  - Makefile with frontend, build, run, clean, test, lint targets
  - macOS `.app` bundle creation script (`build-app.sh`)
  - Proper `Info.plist` with bundle identifier and icon

- **Documentation**
  - Comprehensive README (English + Russian)
  - Contributing guidelines (English + Russian)
  - Security policy
  - MIT License

[1.0.0]: https://github.com/razqqm/wg-yubikey-manager/releases/tag/v1.0.0
