package models

type TunnelDefinition struct {
	Name      string `json:"name"`
	Tag       string `json:"tag"`
	CreatedAt string `json:"created_at,omitempty"`
}

type TunnelInfo struct {
	Name          string `json:"name"`
	Tag           string `json:"tag"`
	Status        string `json:"status"`
	Interface     string `json:"interface"`
	Endpoint      string `json:"endpoint"`
	ConnectedAt   string `json:"connected_at"`
	Uptime        string `json:"uptime"`
	LastHandshake string `json:"last_handshake"`
	TransferRx    string `json:"transfer_rx"`
	TransferTx    string `json:"transfer_tx"`
	PingMs        string `json:"ping_ms"`
	PingTarget    string `json:"ping_target"`
	PublicKey     string `json:"public_key"`
	PeerKey       string `json:"peer_key"`
	ListenPort    string `json:"listen_port"`
	AllowedIPs    string `json:"allowed_ips"`
	LocalIP       string `json:"local_ip"`
}

type TokenInfo struct {
	UsedSlots  int                `json:"used_slots"`
	FreeSlots  int                `json:"free_slots"`
	TotalSlots int                `json:"total_slots"`
	Configs    []TunnelDefinition `json:"configs"`
}

type AppStatus struct {
	YubiKeyConnected bool         `json:"yubikey_connected"`
	ActiveTunnel     *TunnelInfo  `json:"active_tunnel"`
	Tunnels          []TunnelInfo `json:"tunnels"`
}
