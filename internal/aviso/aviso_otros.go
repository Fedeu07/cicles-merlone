//go:build !windows

package aviso

import (
	"fmt"
	"io"
	"os"
)

// salida es donde se escribe el aviso (se cambia en las pruebas).
var salida io.Writer = os.Stderr

func mostrar(titulo, texto string) {
	fmt.Fprintf(salida, "%s: %s\n", titulo, texto)
}
