package wireguard

import (
	"bufio"
	"bytes"
	"fmt"
	"strconv"
	"strings"
	"text/template"

	"github.com/razqqm/wg-yubikey-manager/pkg/models"
)

const configTemplate = `[Interface]
PrivateKey = {{ .Interface.PrivateKey }}
Address = {{ .Interface.Address }}
DNS = {{ .Interface.DNS }}

[Peer]
PublicKey = {{ .Peer.PublicKey }}
Endpoint = {{ .Peer.Endpoint }}
AllowedIPs = {{ .Peer.AllowedIPs }}
PersistentKeepalive = {{ .Peer.PersistentKeepalive }}
`

// GenerateConfig generates a WireGuard configuration file content from a config model.
func GenerateConfig(cfg models.WireGuardConfig) (string, error) {
	tmpl, err := template.New("wg").Parse(configTemplate)
	if err != nil {
		return "", fmt.Errorf("parse template: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, cfg); err != nil {
		return "", fmt.Errorf("execute template: %w", err)
	}
	return buf.String(), nil
}

// ParseConfig parses a WireGuard INI-style configuration string into a WireGuardConfig.
func ParseConfig(content string) (*models.WireGuardConfig, error) {
	cfg := &models.WireGuardConfig{}
	section := ""

	scanner := bufio.NewScanner(strings.NewReader(content))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		if line == "[Interface]" {
			section = "interface"
			continue
		}
		if line == "[Peer]" {
			section = "peer"
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		switch section {
		case "interface":
			switch key {
			case "PrivateKey":
				cfg.Interface.PrivateKey = value
			case "Address":
				cfg.Interface.Address = value
			case "DNS":
				cfg.Interface.DNS = value
			case "ListenPort":
				if p, err := strconv.Atoi(value); err == nil {
					cfg.Interface.ListenPort = p
				}
			}
		case "peer":
			switch key {
			case "PublicKey":
				cfg.Peer.PublicKey = value
			case "Endpoint":
				cfg.Peer.Endpoint = value
			case "AllowedIPs":
				cfg.Peer.AllowedIPs = value
			case "PersistentKeepalive":
				if k, err := strconv.Atoi(value); err == nil {
					cfg.Peer.PersistentKeepalive = k
				}
			}
		}
	}

	if cfg.Interface.PrivateKey == "" {
		return nil, fmt.Errorf("missing PrivateKey in config")
	}

	return cfg, nil
}
