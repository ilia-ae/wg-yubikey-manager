# wg-yubikey-manager

macOS native application for managing WireGuard VPN configurations and connections with YubiKey-based private key storage and authentication.

## Features

- **WireGuard Configuration Management** — import, create, edit, and delete WireGuard tunnel configs
- **YubiKey Integration** — store WireGuard private keys on YubiKey via PIV, authenticate connections with touch
- **Tunnel Management** — connect/disconnect WireGuard tunnels from the GUI
- **macOS Native UI** — native Cocoa interface for seamless macOS experience

## Project Structure

```
├── cmd/wg-yubikey-manager/  # Application entrypoint
├── internal/
│   ├── app/                 # Application initialization and lifecycle
│   ├── config/              # Configuration file management
│   ├── ui/                  # macOS native UI (Cocoa/Wails)
│   ├── wireguard/           # WireGuard config generation and parsing
│   ├── yubikey/             # YubiKey PIV operations
│   └── tunnel/              # WireGuard tunnel lifecycle management
├── pkg/models/              # Shared data models
└── resources/               # App icons, assets
```

## Requirements

- macOS 12+
- Go 1.21+
- YubiKey 5 series (with PIV support)
- WireGuard tools (`wireguard-go`, `wg`)

## Build

```bash
make build
```

## Run

```bash
make run
```

## License

Private — all rights reserved.
