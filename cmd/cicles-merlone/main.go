// Cicles Merlone: consulta de precios de las listas de proveedores.
//
// Al ejecutarlo levanta un pequeño servidor local y abre la interfaz en Chrome.
// En Windows muestra además un ícono junto al reloj. Ver README.md para el uso
// y docs/ para los detalles.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/Fedeu07/cicles-merlone/internal/app"
	"github.com/Fedeu07/cicles-merlone/internal/aviso"
	"github.com/Fedeu07/cicles-merlone/internal/bandeja"
	"github.com/Fedeu07/cicles-merlone/internal/navegador"
	"github.com/Fedeu07/cicles-merlone/internal/version"
	"github.com/Fedeu07/cicles-merlone/internal/web"
)

const titulo = "Cicles Merlone"

func main() {
	flags := flag.NewFlagSet(os.Args[0], flag.ExitOnError)
	datos := flags.String("datos", "", "carpeta de datos (por defecto, 'datos' junto al programa)")
	puerto := flags.Int("puerto", app.PuertoPorDefecto, "puerto local")
	sinNavegador := flags.Bool("sin-navegador", false, "no abrir el navegador al iniciar")
	verVersion := flags.Bool("version", false, "mostrar la versión y salir")
	fuente := flags.String("fuente-versiones", "", "API donde se buscan versiones nuevas (solo para pruebas)")
	reinicio := flags.Bool("reinicio", false, "uso interno: arranque después de actualizar")
	flags.Parse(os.Args[1:])

	if *verVersion {
		fmt.Println(version.Version)
		return
	}

	exe, err := ejecutable()
	if err != nil {
		fallar("No se pudo determinar dónde está el programa.", err, "")
	}
	carpeta := *datos
	if carpeta == "" {
		carpeta = filepath.Join(filepath.Dir(exe), "datos")
	}

	o := app.Opciones{
		CarpetaDatos:       carpeta,
		Puerto:             *puerto,
		Interfaz:           web.Archivos(),
		Version:            version.Version,
		Consola:            os.Stderr,
		Ejecutable:         exe,
		FuenteVersiones:    *fuente,
		ArgumentosReinicio: argumentosReinicio(flags),
		Reinicio:           *reinicio,
	}
	if !*sinNavegador {
		o.AbrirNavegador = navegador.Abrir
	}

	ctx, parar := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer parar()
	ctx, salir := context.WithCancel(ctx)
	defer salir()

	err = bandeja.Ejecutar(bandeja.Opciones{
		Titulo: titulo + " — consulta de precios",
		Abrir:  func(url string) { navegador.Abrir(url) },
		Salir:  salir,
	}, func(listo func(string)) error {
		o.AlEstarListo = listo
		return app.Ejecutar(ctx, o)
	})
	if err != nil {
		fallar(mensajeDeError(err), err, filepath.Join(carpeta, "registros", "cicles-merlone.log"))
	}
}

// fallar avisa del error (en Windows, con una ventana) y termina.
func fallar(mensaje string, err error, registro string) {
	texto := mensaje + "\n\nDetalle: " + err.Error()
	if registro != "" {
		texto += "\n\nEl registro completo está en:\n" + registro
	}
	aviso.Error(titulo, texto)
	os.Exit(1)
}

// mensajeDeError explica el problema en palabras simples.
func mensajeDeError(err error) string {
	if errors.Is(err, app.ErrPuertoOcupado) {
		return "No se pudo abrir Cicles Merlone porque otro programa está usando el puerto que necesita.\n\n" +
			"Reiniciá la computadora y volvé a abrirlo desde el ícono del escritorio."
	}
	return "No se pudo abrir Cicles Merlone.\n\nReiniciá la computadora y volvé a abrirlo desde el ícono del " +
		"escritorio. Si vuelve a pasar, pasale este mensaje a quien te instaló el programa."
}

// argumentosReinicio arma los argumentos para arrancar la versión nueva
// después de actualizar: los mismos de ahora, más -reinicio.
func argumentosReinicio(flags *flag.FlagSet) []string {
	var args []string
	flags.Visit(func(f *flag.Flag) {
		if f.Name != "reinicio" {
			args = append(args, "-"+f.Name+"="+f.Value.String())
		}
	})
	return append(args, "-reinicio")
}

// ejecutable devuelve la ruta real del programa. La carpeta "datos" va al
// lado: así el programa y sus datos viajan juntos y no se escribe en otros
// lugares.
func ejecutable() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if real, err := filepath.EvalSymlinks(exe); err == nil {
		exe = real
	}
	return exe, nil
}
