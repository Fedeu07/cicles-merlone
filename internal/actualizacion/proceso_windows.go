package actualizacion

import "syscall"

// Sin consola y en su propio grupo: no depende del proceso que lo arrancó.
func atributosSeparado() *syscall.SysProcAttr {
	const detachedProcess = 0x00000008
	return &syscall.SysProcAttr{
		CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP | detachedProcess,
		HideWindow:    true,
	}
}
