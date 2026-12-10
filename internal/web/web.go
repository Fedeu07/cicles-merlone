// Package web incluye la interfaz compilada (web/ → internal/web/dist) dentro
// del ejecutable, para que el programa sea un único archivo.
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var dist embed.FS

// Archivos devuelve los archivos de la interfaz compilada.
func Archivos() fs.FS {
	sub, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err) // no puede pasar: "dist" está incluido arriba
	}
	return sub
}
