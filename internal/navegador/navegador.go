// Package navegador abre la interfaz en Google Chrome como una pestaña más de
// la ventana que el usuario ya tiene abierta. Si Chrome no está instalado, usa
// el navegador predeterminado.
package navegador

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// Sistema abstrae lo que se necesita del sistema operativo (para poder probarlo).
type Sistema struct {
	SO       string
	BuscarEn func(nombre string) (string, error) // exec.LookPath
	Existe   func(ruta string) bool
	Variable func(nombre string) string // os.Getenv
}

// Real es el sistema operativo actual.
func Real() Sistema {
	return Sistema{
		SO:       runtime.GOOS,
		BuscarEn: exec.LookPath,
		Existe: func(ruta string) bool {
			info, err := os.Stat(ruta)
			return err == nil && !info.IsDir()
		},
		Variable: os.Getenv,
	}
}

// Comando devuelve el programa y los argumentos para abrir url.
func (s Sistema) Comando(url string) (string, []string, error) {
	switch s.SO {
	case "windows":
		for _, base := range []string{s.Variable("ProgramFiles"), s.Variable("ProgramFiles(x86)"), s.Variable("LocalAppData")} {
			if base == "" {
				continue
			}
			ruta := filepath.Join(base, "Google", "Chrome", "Application", "chrome.exe")
			if s.Existe(ruta) {
				return ruta, []string{url}, nil
			}
		}
		if ruta, err := s.BuscarEn("chrome.exe"); err == nil {
			return ruta, []string{url}, nil
		}
		return "rundll32", []string{"url.dll,FileProtocolHandler", url}, nil
	case "darwin":
		if s.Existe("/Applications/Google Chrome.app/Contents/MacOS/Google Chrome") {
			return "open", []string{"-a", "Google Chrome", url}, nil
		}
		return "open", []string{url}, nil
	default: // linux y otros
		for _, nombre := range []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser"} {
			if ruta, err := s.BuscarEn(nombre); err == nil {
				return ruta, []string{url}, nil
			}
		}
		if ruta, err := s.BuscarEn("xdg-open"); err == nil {
			return ruta, []string{url}, nil
		}
		return "", nil, errors.New("no se encontró ningún navegador")
	}
}

// Abrir abre url en Chrome (o el navegador predeterminado) sin esperar a que
// se cierre.
func Abrir(url string) error {
	nombre, args, err := Real().Comando(url)
	if err != nil {
		return err
	}
	cmd := exec.Command(nombre, args...)
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait() // evita procesos zombie
	return nil
}
