package models

// TunnelDefinition maps a tunnel name to a YubiKey PIV object tag.
type TunnelDefinition struct {
	Name string `json:"name"`
	Tag  string `json:"tag"` // PIV object tag, e.g. "5f0001"
}

// TunnelInfo is the full tunnel state sent to the frontend.
type TunnelInfo struct {
	Name        string `json:"name"`
	Tag         string `json:"tag"`
	Status      string `json:"status"`       // "disconnected", "connecting", "connected"
	Interface   string `json:"interface"`     // e.g. "utun4"
	Endpoint    string `json:"endpoint"`
	ConnectedAt string `json:"connected_at"`
}

// AppStatus is the full application state sent to the frontend.
type AppStatus struct {
	YubiKeyConnected bool         `json:"yubikey_connected"`
	ActiveTunnel     *TunnelInfo  `json:"active_tunnel"`
	Tunnels          []TunnelInfo `json:"tunnels"`
}
