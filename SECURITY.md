# Security Policy

## Supported Versions

| Version | Supported |
|---|---|
| 1.0.x | ✅ Yes |

## Reporting a Vulnerability

**Do NOT open a public issue for security vulnerabilities.**

If you discover a security vulnerability in WG YubiKey Manager, please report it responsibly:

1. **Email**: Send details to the maintainer via GitHub private message or the email listed in the repository
2. **Encrypt**: If possible, encrypt your report using GPG
3. **Include**:
   - Description of the vulnerability
   - Steps to reproduce
   - Potential impact
   - Suggested fix (if any)

### Response Timeline

| Action | Timeframe |
|---|---|
| Acknowledgment | 48 hours |
| Initial assessment | 1 week |
| Fix development | 2 weeks |
| Security advisory | With fix release |

## Security Architecture

### Key Storage

WG YubiKey Manager stores WireGuard private keys exclusively on YubiKey hardware tokens using PIV data slots. Keys are encrypted with GPG (AES-256 symmetric, PIN as passphrase) before being written to the token.

**Private keys NEVER**:
- Touch the filesystem
- Persist in application memory beyond tunnel setup
- Appear in logs, debug output, or error messages
- Get passed as command-line arguments to child processes

### Privilege Model

The application requires elevated privileges for:
- `wireguard-go` — creating TUN interfaces
- `wg` — configuring WireGuard peers
- `route` — adding network routes
- Writing to `/etc/resolver/` — DNS configuration

Privilege escalation is handled via:
1. One-time sudoers rule installation (`/etc/sudoers.d/wg-yubikey`) using `osascript` (native macOS auth dialog)
2. Subsequent privileged commands use `sudo -n` (no password prompt)

### Cryptographic Operations

| Operation | Tool | Algorithm |
|---|---|---|
| Config encryption | GPG | AES-256 (symmetric) |
| PIN as passphrase | GPG | — |
| Key transport | stdin pipe | — |
| TLS (WireGuard) | wireguard-go | Noise protocol (Curve25519, ChaCha20, Poly1305) |

### Attack Surface

| Component | Risk | Mitigation |
|---|---|---|
| YubiKey PIV slots | Physical access | PIN protection + retry lockout |
| Sudoers rule | Over-permissive | Rule scoped to specific commands |
| `exec.Command` calls | Command injection | No user input in command strings |
| WireGuard config parsing | Malformed input | Validation before processing |
| Frontend-backend bridge | XSS / injection | Wails sanitization + no eval |
| DNS resolver files | Symlink attacks | Direct write to /etc/resolver/ |

### Best Practices for Contributors

1. **Secrets in memory**: Clear sensitive byte slices after use
2. **Process execution**: Always use `exec.Command` with explicit args, never shell interpolation with user data
3. **PIN handling**: Accept via secure input, pass through function args, never log
4. **Error messages**: Never include keys, PINs, or config content in error strings
5. **File permissions**: Set restrictive permissions (0600) on config files
6. **Dependencies**: Minimize external dependencies; audit before adding

## Known Limitations

- The sudoers rule grants broad `NOPASSWD: ALL` access. Consider scoping to specific binaries in production deployments.
- GPG symmetric encryption (AES-256 with PIN) is used rather than YubiKey's built-in PIV encryption due to data object size constraints.
- Config files in `~/.config/wg-yubikey-manager/` contain tunnel name-to-slot mappings (no secrets), but should still be user-readable only.

## Dependencies

The Go backend has a single direct dependency:
- `github.com/wailsapp/wails/v2` — actively maintained, security-conscious framework

External CLI tools are expected to be installed via Homebrew and kept up to date:
- `ykman`, `gpg`, `wireguard-go`, `wg`
