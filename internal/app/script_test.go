package app

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/razqqm/wg-yubikey-manager/pkg/models"
)

func testConfig() *models.WireGuardConfig {
	cfg := &models.WireGuardConfig{}
	cfg.Interface.Address = "10.180.5.9/32"
	cfg.Interface.ListenPort = 51820
	cfg.Interface.PrivateKey = "cHJpdmF0ZWtleXBsYWNlaG9sZGVyMDAwMDAwMDAwMDAwMA="
	cfg.Interface.DNS = "10.180.5.1"
	cfg.Peer.PublicKey = "cHVibGlja2V5cGxhY2Vob2xkZXIwMDAwMDAwMDAwMDAwMA="
	cfg.Peer.AllowedIPs = "10.180.5.0/24, 10.0.1.0/24"
	cfg.Peer.Endpoint = "example.org:51820"
	return cfg
}

// The generated script runs under /bin/bash via privilege.RunSudo, so it has to parse.
func TestPrivilegedScriptIsValidBash(t *testing.T) {
	script := "#!/bin/bash\n" + buildPrivilegedScript(testConfig(), "home")

	f, err := os.CreateTemp(t.TempDir(), "script-*.sh")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString(script); err != nil {
		t.Fatal(err)
	}
	f.Close()

	if out, err := exec.Command("/bin/bash", "-n", f.Name()).CombinedOutput(); err != nil {
		t.Fatalf("script is not valid bash: %v\n%s", err, out)
	}
}

// "wg show interfaces" prints every interface on one line, so picking the tunnel with
// "tail -1" yields "utun11 utun100" as soon as a second tunnel exists.
func TestInterfaceIsDetectedByDiffNotTail(t *testing.T) {
	script := buildPrivilegedScript(testConfig(), "home")

	if strings.Contains(script, "wg show interfaces | tail -1") {
		t.Error("interface is picked with tail -1, which breaks when another tunnel is up")
	}
	if !strings.Contains(script, "BEFORE=") {
		t.Error("expected the before/after diff that identifies the new interface")
	}
}

// A busy listen-port made wg apply nothing, leaving an interface that is UP but has no
// peer, no address and no routes.
func TestListenPortFallsBackWhenBusy(t *testing.T) {
	script := buildPrivilegedScript(testConfig(), "home")

	if !strings.Contains(script, `wg_apply ""`) {
		t.Error("expected a retry without listen-port when the configured port is taken")
	}
	if !strings.Contains(script, "ERR: wg set failed") {
		t.Error("a failed wg set must abort instead of reporting a broken tunnel as connected")
	}
}

// Killing every wireguard-go also tears down tunnels owned by unrelated tools.
func TestOnlyOwnWireguardGoIsKilled(t *testing.T) {
	script := buildPrivilegedScript(testConfig(), "home")

	for _, line := range strings.Split(script, "\n") {
		if strings.HasPrefix(line, "pkill") && !strings.Contains(line, "^/opt/homebrew/bin/wireguard-go") {
			t.Errorf("pkill is not scoped to our own binary: %s", line)
		}
	}
}
