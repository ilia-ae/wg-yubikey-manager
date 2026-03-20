package models

// WireGuardConfig represents a full WireGuard tunnel configuration.
type WireGuardConfig struct {
	Name      string    `json:"name"`
	Interface Interface `json:"interface"`
	Peer      Peer      `json:"peer"`
}

// Interface represents the [Interface] section of a WireGuard config.
type Interface struct {
	PrivateKey string `json:"private_key"`
	Address    string `json:"address"`
	DNS        string `json:"dns"`
	ListenPort int    `json:"listen_port,omitempty"`
}

// Peer represents the [Peer] section of a WireGuard config.
type Peer struct {
	PublicKey           string `json:"public_key"`
	Endpoint            string `json:"endpoint"`
	AllowedIPs          string `json:"allowed_ips"`
	PersistentKeepalive int    `json:"persistent_keepalive,omitempty"`
}
