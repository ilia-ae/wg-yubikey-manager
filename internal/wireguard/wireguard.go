package wireguard

import (
	"bytes"
	"fmt"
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

// ParseConfig parses a WireGuard configuration file content.
func ParseConfig(content string) (*models.WireGuardConfig, error) {
	// TODO: implement INI-style parser for WireGuard configs
	return nil, fmt.Errorf("not implemented")
}
