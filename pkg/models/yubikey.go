package models

// YubiKeyInfo holds information about a connected YubiKey.
type YubiKeyInfo struct {
	Serial     uint32 `json:"serial"`
	Version    string `json:"version"`
	FormFactor string `json:"form_factor"`
}

// KeySlot represents a PIV key slot on the YubiKey.
type KeySlot struct {
	Slot      uint32 `json:"slot"`
	Label     string `json:"label"`
	Algorithm string `json:"algorithm"`
	InUse     bool   `json:"in_use"`
}
