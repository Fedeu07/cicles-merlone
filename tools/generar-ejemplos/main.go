// generar-ejemplos escribe las listas de ejemplo (datos inventados) en la
// carpeta indicada. Uso: go run ./tools/generar-ejemplos testdata/listas
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Fedeu07/cicles-merlone/internal/listas/listastest"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "uso: generar-ejemplos <carpeta>")
		os.Exit(2)
	}
	dir := os.Args[1]
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	archivos := map[string][]byte{
		"LISTA DISTRIBUIDORES CLIDES 05 DE OCTUBRE DE 2026.xlsx":   listastest.EjemploClides(),
		"LISTA DISTRIBUIDORES CLIDES 02 DE NOVIEMBRE DE 2026.xlsx": listastest.EjemploClidesNueva(),
		"DANIEL MOLINA 2026-11.xlsx":                               listastest.EjemploDaniel(),
	}
	for nombre, datos := range archivos {
		ruta := filepath.Join(dir, nombre)
		if err := os.WriteFile(ruta, datos, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("escrito:", ruta)
	}
}
