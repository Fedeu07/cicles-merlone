// Cicles Merlone: consulta de precios de las listas de proveedores.
//
// Al ejecutarlo levanta un pequeño servidor local y abre la interfaz en Chrome.
// Ver README.md para el uso y docs/ para los detalles.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/Fedeu07/cicles-merlone/internal/app"
	"github.com/Fedeu07/cicles-merlone/internal/navegador"
	"github.com/Fedeu07/cicles-merlone/internal/version"
	"github.com/Fedeu07/cicles-merlone/internal/web"
)

func main() {
	datos := flag.String("datos", "", "carpeta de datos (por defecto, 'datos' junto al programa)")
	puerto := flag.Int("puerto", app.PuertoPorDefecto, "puerto local")
	sinNavegador := flag.Bool("sin-navegador", false, "no abrir el navegador al iniciar")
	verVersion := flag.Bool("version", false, "mostrar la versión y salir")
	flag.Parse()

	if *verVersion {
		fmt.Println(version.Version)
		return
	}

	carpeta := *datos
	if carpeta == "" {
		var err error
		if carpeta, err = carpetaJuntoAlPrograma(); err != nil {
			fmt.Fprintln(os.Stderr, "no se pudo determinar la carpeta de datos:", err)
			os.Exit(1)
		}
	}

	o := app.Opciones{
		CarpetaDatos: carpeta,
		Puerto:       *puerto,
		Interfaz:     web.Archivos(),
		Version:      version.Version,
		Consola:      os.Stderr,
	}
	if !*sinNavegador {
		o.AbrirNavegador = navegador.Abrir
	}

	ctx, parar := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer parar()
	if err := app.Ejecutar(ctx, o); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

// carpetaJuntoAlPrograma devuelve la carpeta "datos" al lado del ejecutable.
// Así el programa y sus datos viajan juntos y no se escribe en otros lugares.
func carpetaJuntoAlPrograma() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if real, err := filepath.EvalSymlinks(exe); err == nil {
		exe = real
	}
	return filepath.Join(filepath.Dir(exe), "datos"), nil
}
