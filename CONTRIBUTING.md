# Contributing to WG YubiKey Manager

Thank you for your interest in contributing! This document provides guidelines and best practices for contributing to the project.

[**English**](CONTRIBUTING.md) | [**Русский**](CONTRIBUTING_RU.md)

---

## Table of Contents

- [Code of Conduct](#code-of-conduct)
- [Getting Started](#getting-started)
- [Development Setup](#development-setup)
- [Making Changes](#making-changes)
- [Commit Guidelines](#commit-guidelines)
- [Pull Request Process](#pull-request-process)
- [Code Style](#code-style)
- [Testing](#testing)
- [Security](#security)
- [Reporting Issues](#reporting-issues)

---

## Code of Conduct

This project follows the [Contributor Covenant](https://www.contributor-covenant.org/) code of conduct. By participating, you are expected to uphold this code. Please report unacceptable behavior to the maintainers.

---

## Getting Started

1. **Fork** the repository on GitHub
2. **Clone** your fork locally:
   ```bash
   git clone https://github.com/<your-username>/wg-yubikey-manager.git
   cd wg-yubikey-manager
   ```
3. **Add upstream** remote:
   ```bash
   git remote add upstream https://github.com/razqqm/wg-yubikey-manager.git
   ```

---

## Development Setup

### Prerequisites

```bash
# Install all dependencies
brew install go node ykman gnupg wireguard-go wireguard-tools
go install github.com/wailsapp/wails/v2/cmd/wails@latest
```

### Running in Development Mode

```bash
wails dev
```

This starts the app with hot-reload for both Go backend and Svelte frontend.

### Building

```bash
make build          # Full build (frontend + binary)
make frontend       # Frontend only
./build-app.sh      # macOS .app bundle
```

### Linting & Testing

```bash
make lint           # Run golangci-lint
make test           # Run Go tests
```

---

## Making Changes

### Branch Naming

Use descriptive branch names with prefixes:

| Prefix | Purpose | Example |
|---|---|---|
| `feature/` | New features | `feature/multi-yubikey-support` |
| `fix/` | Bug fixes | `fix/dns-resolver-cleanup` |
| `refactor/` | Code refactoring | `refactor/tunnel-state-machine` |
| `docs/` | Documentation | `docs/api-reference` |
| `security/` | Security fixes | `security/pin-memory-clearing` |

### Workflow

1. Create a branch from `main`:
   ```bash
   git checkout -b feature/my-feature
   ```
2. Make your changes
3. Test thoroughly (especially with a physical YubiKey if touching crypto/PIV code)
4. Commit with conventional commit messages
5. Push to your fork:
   ```bash
   git push origin feature/my-feature
   ```
6. Open a Pull Request

---

## Commit Guidelines

This project follows [Conventional Commits](https://www.conventionalcommits.org/):

```
<type>(<scope>): <description>

[optional body]

[optional footer]
```

### Types

| Type | Description |
|---|---|
| `feat` | New feature |
| `fix` | Bug fix |
| `docs` | Documentation changes |
| `style` | Formatting, no code change |
| `refactor` | Code restructuring |
| `test` | Adding/modifying tests |
| `chore` | Build, CI, dependencies |
| `security` | Security improvements |

### Scopes

| Scope | Package |
|---|---|
| `app` | `internal/app/` |
| `yubikey` | `internal/yubikey/` |
| `wireguard` | `internal/wireguard/` |
| `tunnel` | `internal/tunnel/` |
| `config` | `internal/config/` |
| `privilege` | `internal/privilege/` |
| `tray` | `internal/tray/` |
| `frontend` | `frontend/` |
| `models` | `pkg/models/` |

### Examples

```
feat(yubikey): add support for multiple YubiKeys
fix(tunnel): clean up DNS resolver on disconnect failure
docs: update installation instructions for macOS 15
security(privilege): scope sudoers rule to specific binaries
refactor(app): extract stats collection to separate goroutine
```

---

## Pull Request Process

1. **Update documentation** if your change affects user-facing behavior
2. **Ensure `make lint` passes** with no warnings
3. **Ensure `make test` passes** all tests
4. **Fill out the PR template** with a clear description
5. **Link related issues** using `Closes #123` or `Fixes #123`
6. **Request review** from at least one maintainer
7. **Address review feedback** promptly

### PR Checklist

- [ ] Code compiles without errors (`make build`)
- [ ] Linter passes (`make lint`)
- [ ] Tests pass (`make test`)
- [ ] Documentation updated (if applicable)
- [ ] Commit messages follow conventional commits
- [ ] No sensitive data (keys, PINs, configs) in commits
- [ ] Security considerations addressed (if touching crypto/privilege code)

---

## Code Style

### Go

- Follow the [Effective Go](https://go.dev/doc/effective_go) guidelines
- Use `gofmt` / `goimports` for formatting
- Keep functions focused and small
- Use meaningful variable names
- Handle errors explicitly — don't ignore them
- Use `internal/` packages for non-public code
- Use `pkg/` for shared data models

### Svelte / JavaScript

- Use Svelte 4 component syntax
- Prefer `const` and `let` over `var`
- Use async/await for Wails bindings
- Keep components focused on a single responsibility
- Use CSS variables from `style.css` for theming

### Project Conventions

- **No external runtime dependencies** beyond what's in `go.mod` / `package.json`
- **CLI tools** (`ykman`, `gpg`, `wg`, `wireguard-go`) are called via `exec.Command`
- **Thread safety**: use `sync.Mutex` for shared state (see `tunnel/manager.go`)
- **Events**: use `wailsRuntime.EventsEmit` for backend → frontend communication

---

## Testing

### Running Tests

```bash
make test                    # All tests
go test -v ./internal/...    # Internal packages only
go test -v ./pkg/...         # Models only
go test -race ./...          # Race condition detection
```

### Testing with YubiKey

Some tests may require a physical YubiKey. These are tagged:

```bash
go test -tags yubikey ./internal/yubikey/...
```

> **Warning**: YubiKey tests write to PIV slots. Use a dedicated test YubiKey, not your production one.

### What to Test

- Config parsing and validation (INI format)
- Tunnel state transitions
- Registry serialization/deserialization
- Error handling for missing dependencies
- Edge cases (empty configs, max slots, network timeouts)

---

## Security

**Security is critical** in this project. If you're touching code related to:

- **Cryptography** (`internal/yubikey/`)
- **Privilege escalation** (`internal/privilege/`)
- **Key handling** (`internal/app/app.go` — Connect flow)
- **PIN processing** (frontend PinDialog, backend decrypt)

Please follow these rules:

1. **Never log or print** PINs, private keys, or decrypted config content
2. **Clear sensitive data** from memory as soon as it's no longer needed
3. **Use stdin** for passing secrets to child processes (never CLI args)
4. **Validate all inputs** at system boundaries
5. **Scope privileges** to the minimum required commands

For security vulnerabilities, see [SECURITY.md](SECURITY.md).

---

## Reporting Issues

### Bug Reports

Please include:

1. **macOS version** and hardware (Intel/Apple Silicon)
2. **YubiKey model** and firmware version
3. **Steps to reproduce** the issue
4. **Expected vs actual behavior**
5. **Logs** (if available)

### Feature Requests

Describe:

1. **The problem** you're trying to solve
2. **Proposed solution** (if you have one)
3. **Alternatives** you've considered

---

## Questions?

Open a [Discussion](https://github.com/razqqm/wg-yubikey-manager/discussions) for general questions, ideas, or feedback.

---

Thank you for contributing! 🎉
