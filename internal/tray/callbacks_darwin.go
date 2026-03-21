package tray

import "C"
import (
	"fmt"
	"os/exec"
	"strings"
)

func friendlyError(msg string) string {
	switch {
	case strings.Contains(msg, "decrypt failed"):
		return "Wrong PIN. Please try again."
	case strings.Contains(msg, "ykman"):
		return "YubiKey not found or not responding."
	case strings.Contains(msg, "could not detect interface"):
		return "Failed to create VPN tunnel."
	default:
		return msg
	}
}

//export goTrayConnect
func goTrayConnect(cName *C.char) {
	name := C.GoString(cName)
	if connectFn == nil {
		return
	}
	pin := AskPin(name)
	if pin == "" {
		return
	}
	if err := connectFn(name, pin); err != nil {
		errMsg := friendlyError(err.Error())
		msg := fmt.Sprintf(`display dialog "%s" with title "WG YubiKey Manager" buttons {"OK"} default button "OK" with icon stop`, errMsg)
		exec.Command("osascript", "-e", msg).Run()
	}
}

//export goTrayDisconnect
func goTrayDisconnect() {
	if disconnectFn != nil {
		_ = disconnectFn()
	}
}

//export goTrayShowSettings
func goTrayShowSettings() {
	ShowWindow()
}
