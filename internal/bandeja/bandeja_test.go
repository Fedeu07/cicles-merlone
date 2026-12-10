package bandeja

import (
	"errors"
	"testing"
)

func TestDevuelveElResultadoDelTrabajo(t *testing.T) {
	esperado := errors.New("falló")
	err := Ejecutar(Opciones{}, func(func(string)) error { return esperado })
	if !errors.Is(err, esperado) {
		t.Errorf("error %v", err)
	}
	if err := Ejecutar(Opciones{}, func(func(string)) error { return nil }); err != nil {
		t.Errorf("error %v", err)
	}
}
