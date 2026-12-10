package actualizacion

import (
	"os"
	"os/exec"
	"time"
)

// proceso es el programa recién arrancado.
type proceso struct {
	cmd     *exec.Cmd
	termino chan struct{} // se cierra cuando el proceso termina
	err     error         // por qué terminó (válido después de termino)
}

// iniciar arranca ruta con args, separado de este proceso para que siga
// funcionando cuando este termine.
func iniciar(ruta string, args []string) (*proceso, error) {
	cmd := exec.Command(ruta, args...)
	cmd.SysProcAttr = atributosSeparado()
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	p := &proceso{cmd: cmd, termino: make(chan struct{})}
	go func() {
		p.err = cmd.Wait()
		close(p.termino)
	}()
	return p, nil
}

// detener termina el proceso (si sigue vivo) y espera a que se cierre.
func (p *proceso) detener() {
	select {
	case <-p.termino:
		return
	default:
	}
	p.cmd.Process.Signal(os.Kill)
	select {
	case <-p.termino:
	case <-time.After(10 * time.Second):
	}
}
