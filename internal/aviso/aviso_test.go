//go:build !windows

package aviso

import (
	"bytes"
	"testing"
)

func TestErrorSinVentanas(t *testing.T) {
	var b bytes.Buffer
	salida = &b
	Error("Cicles Merlone", "no se pudo abrir")
	if b.String() != "Cicles Merlone: no se pudo abrir\n" {
		t.Errorf("salida %q", b.String())
	}
}
