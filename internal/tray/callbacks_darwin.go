package tray

import "C"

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
	_ = connectFn(name, pin)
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
