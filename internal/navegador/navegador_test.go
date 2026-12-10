package navegador

import (
	"errors"
	"path/filepath"
	"testing"
)

const url = "http://127.0.0.1:8423/"

func falso(so string, enPath map[string]string, archivos map[string]bool, vars map[string]string) Sistema {
	return Sistema{
		SO: so,
		BuscarEn: func(n string) (string, error) {
			if r, ok := enPath[n]; ok {
				return r, nil
			}
			return "", errors.New("no está")
		},
		Existe:   func(r string) bool { return archivos[r] },
		Variable: func(n string) string { return vars[n] },
	}
}

func TestLinuxPrefiereChrome(t *testing.T) {
	s := falso("linux", map[string]string{"google-chrome": "/usr/bin/google-chrome", "xdg-open": "/usr/bin/xdg-open"}, nil, nil)
	n, a, err := s.Comando(url)
	if err != nil || n != "/usr/bin/google-chrome" || len(a) != 1 || a[0] != url {
		t.Errorf("%s %v %v", n, a, err)
	}
}

func TestLinuxChromium(t *testing.T) {
	s := falso("linux", map[string]string{"chromium": "/usr/bin/chromium", "xdg-open": "/usr/bin/xdg-open"}, nil, nil)
	if n, _, _ := s.Comando(url); n != "/usr/bin/chromium" {
		t.Errorf("got %s", n)
	}
}

func TestLinuxSinChrome(t *testing.T) {
	s := falso("linux", map[string]string{"xdg-open": "/usr/bin/xdg-open"}, nil, nil)
	if n, _, _ := s.Comando(url); n != "/usr/bin/xdg-open" {
		t.Errorf("got %s", n)
	}
	s = falso("linux", nil, nil, nil)
	if _, _, err := s.Comando(url); err == nil {
		t.Error("sin navegador tiene que dar error")
	}
}

func TestWindowsChromeInstalado(t *testing.T) {
	ruta := filepath.Join(`C:\Program Files`, "Google", "Chrome", "Application", "chrome.exe")
	s := falso("windows", nil, map[string]bool{ruta: true}, map[string]string{"ProgramFiles": `C:\Program Files`})
	n, a, _ := s.Comando(url)
	if n != ruta || a[0] != url {
		t.Errorf("%s %v", n, a)
	}
}

func TestWindowsChromeDeUsuario(t *testing.T) {
	ruta := filepath.Join(`C:\Users\x\AppData\Local`, "Google", "Chrome", "Application", "chrome.exe")
	s := falso("windows", nil, map[string]bool{ruta: true}, map[string]string{
		"ProgramFiles": `C:\Program Files`, "LocalAppData": `C:\Users\x\AppData\Local`,
	})
	if n, _, _ := s.Comando(url); n != ruta {
		t.Errorf("got %s", n)
	}
}

func TestWindowsSinChrome(t *testing.T) {
	s := falso("windows", nil, nil, map[string]string{"ProgramFiles": `C:\Program Files`})
	n, a, _ := s.Comando(url)
	if n != "rundll32" || a[1] != url {
		t.Errorf("%s %v", n, a)
	}
}

func TestMac(t *testing.T) {
	s := falso("darwin", nil, map[string]bool{"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome": true}, nil)
	n, a, _ := s.Comando(url)
	if n != "open" || a[1] != "Google Chrome" {
		t.Errorf("%s %v", n, a)
	}
}
