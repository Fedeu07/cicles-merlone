package aviso

import (
	"syscall"
	"unsafe"
)

var messageBox = syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW")

func mostrar(titulo, texto string) {
	const (
		mbOK            = 0x00000000
		mbIconError     = 0x00000010
		mbSetForeground = 0x00010000
		mbTopmost       = 0x00040000
	)
	t, err1 := syscall.UTF16PtrFromString(titulo)
	m, err2 := syscall.UTF16PtrFromString(texto)
	if err1 != nil || err2 != nil {
		return
	}
	messageBox.Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), mbOK|mbIconError|mbSetForeground|mbTopmost)
}
