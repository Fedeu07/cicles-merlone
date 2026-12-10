//go:build !windows

package actualizacion

import "syscall"

// En su propia sesión: no depende del proceso que lo arrancó.
func atributosSeparado() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{Setsid: true}
}
