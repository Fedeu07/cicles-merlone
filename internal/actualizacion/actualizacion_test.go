package actualizacion

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParsearVersion(t *testing.T) {
	validas := map[string]Version{
		"v1.2.3":   {1, 2, 3},
		"1.2.3":    {1, 2, 3},
		"v0.9.0":   {0, 9, 0},
		"v10.0.12": {10, 0, 12},
	}
	for texto, esperada := range validas {
		v, ok := ParsearVersion(texto)
		if !ok || v != esperada {
			t.Errorf("ParsearVersion(%q) = %v, %v; se esperaba %v", texto, v, ok, esperada)
		}
	}
	for _, texto := range []string{"", "dev", "da4bbe1", "v1.2", "v1.2.3.4", "v1.2.3-4-gabc123", "v1.2.3-dirty", "v01.2.3", "v1.-2.3", "v1.2.x"} {
		if v, ok := ParsearVersion(texto); ok {
			t.Errorf("ParsearVersion(%q) = %v; no tendría que ser una versión publicada", texto, v)
		}
	}
}

func TestCompararVersiones(t *testing.T) {
	casos := []struct {
		a, b string
		res  int
	}{
		{"v1.0.0", "v1.0.0", 0},
		{"v1.0.1", "v1.0.0", 1},
		{"v0.9.0", "v1.0.0", -1},
		{"v1.10.0", "v1.9.9", 1},
		{"v2.0.0", "v1.99.99", 1},
	}
	for _, c := range casos {
		a, _ := ParsearVersion(c.a)
		b, _ := ParsearVersion(c.b)
		if r := a.Comparar(b); r != c.res {
			t.Errorf("%s vs %s = %d; se esperaba %d", c.a, c.b, r, c.res)
		}
	}
	if s := (Version{1, 2, 3}).String(); s != "v1.2.3" {
		t.Errorf("String() = %q", s)
	}
}

func TestNombreArchivo(t *testing.T) {
	if n := NombreArchivo("windows", "amd64"); n != "CiclesMerlone-windows-amd64.exe" {
		t.Errorf("windows: %q", n)
	}
	if n := NombreArchivo("linux", "amd64"); n != "cicles-merlone-linux-amd64" {
		t.Errorf("linux: %q", n)
	}
}

func TestLeerSumas(t *testing.T) {
	h := strings.Repeat("ab", 32)
	texto := "0000  otro\n" + h + "  CiclesMerlone-windows-amd64.exe\n" + h + " *binario\n"
	if s, err := leerSumas(strings.NewReader(texto), "CiclesMerlone-windows-amd64.exe"); err != nil || hex.EncodeToString(s) != h {
		t.Errorf("programa: %x, %v", s, err)
	}
	if _, err := leerSumas(strings.NewReader(texto), "binario"); err != nil {
		t.Errorf("formato binario (con *): %v", err)
	}
	if _, err := leerSumas(strings.NewReader(texto), "no-existe"); err == nil {
		t.Error("tendría que fallar si el archivo no figura")
	}
	if _, err := leerSumas(strings.NewReader("zz  x\n"), "x"); err == nil {
		t.Error("tendría que fallar con un hash inválido")
	}
}

// githubFalso simula la API de publicaciones de GitHub.
type githubFalso struct {
	etiqueta  string
	programa  []byte         // contenido del programa publicado
	sumas     string         // "" = se calculan bien
	sinSumas  bool           // la publicación no trae SHA256SUMS.txt
	estado    int            // != 0: la API responde con este código
	descargas map[string]int // cuántas veces se bajó cada archivo
}

func (g *githubFalso) servidor(t *testing.T) *httptest.Server {
	t.Helper()
	g.descargas = map[string]int{}
	var srv *httptest.Server
	mux := http.NewServeMux()
	mux.HandleFunc("GET /repos/x/y/releases/latest", func(w http.ResponseWriter, r *http.Request) {
		if g.estado != 0 {
			w.WriteHeader(g.estado)
			return
		}
		archivos := []map[string]string{
			{"name": "CiclesMerlone-windows-amd64.exe", "browser_download_url": srv.URL + "/descargas/programa"},
			{"name": "cicles-merlone-linux-amd64", "browser_download_url": srv.URL + "/descargas/programa"},
		}
		if !g.sinSumas {
			archivos = append(archivos, map[string]string{"name": ArchivoSumas, "browser_download_url": srv.URL + "/descargas/sumas"})
		}
		json.NewEncoder(w).Encode(map[string]any{
			"tag_name":     g.etiqueta,
			"body":         "### Agregado\n\n- Algo nuevo.",
			"published_at": "2026-12-10T12:00:00Z",
			"assets":       archivos,
		})
	})
	mux.HandleFunc("GET /descargas/{archivo}", func(w http.ResponseWriter, r *http.Request) {
		g.descargas[r.PathValue("archivo")]++
		switch r.PathValue("archivo") {
		case "programa":
			w.Write(g.programa)
		case "sumas":
			sumas := g.sumas
			if sumas == "" {
				h := sha256.Sum256(g.programa)
				sumas = hex.EncodeToString(h[:]) + "  CiclesMerlone-windows-amd64.exe\n" +
					hex.EncodeToString(h[:]) + "  cicles-merlone-linux-amd64\n"
			}
			w.Write([]byte(sumas))
		}
	})
	srv = httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func nuevoPara(t *testing.T, actual string, srv *httptest.Server) (*Actualizador, string) {
	t.Helper()
	dir := t.TempDir()
	exe := filepath.Join(dir, "CiclesMerlone.exe")
	if err := os.WriteFile(exe, []byte("versión vieja"), 0o755); err != nil {
		t.Fatal(err)
	}
	return Nuevo(Opciones{Actual: actual, Fuente: srv.URL + "/repos/x/y", Ejecutable: exe, SO: "windows", Arq: "amd64"}), exe
}

func TestBuscar(t *testing.T) {
	g := &githubFalso{etiqueta: "v1.1.0", programa: []byte("programa nuevo")}
	srv := g.servidor(t)
	ctx := context.Background()

	a, _ := nuevoPara(t, "v1.0.0", srv)
	e, err := a.Buscar(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !e.HayNueva || !e.PuedeActualizar || e.Ultima != "v1.1.0" || e.Actual != "v1.0.0" || !strings.Contains(e.Notas, "Algo nuevo") {
		t.Errorf("estado inesperado: %+v", e)
	}
	if e.PublicadaEn.IsZero() {
		t.Error("falta la fecha de publicación")
	}

	a, _ = nuevoPara(t, "v1.1.0", srv)
	if e, _ := a.Buscar(ctx); e.HayNueva || e.PuedeActualizar {
		t.Errorf("con la misma versión no hay nada nuevo: %+v", e)
	}
	a, _ = nuevoPara(t, "v1.2.0", srv)
	if e, _ := a.Buscar(ctx); e.HayNueva {
		t.Errorf("una versión más vieja no es nueva: %+v", e)
	}

	a, _ = nuevoPara(t, "dev", srv)
	if e, err := a.Buscar(ctx); err != nil || e.PuedeActualizar || e.Motivo != MotivoDesarrollo || e.Ultima != "" {
		t.Errorf("versión de desarrollo: %+v, %v", e, err)
	}

	g.sinSumas = true
	a, _ = nuevoPara(t, "v1.0.0", srv)
	if e, _ := a.Buscar(ctx); !e.HayNueva || e.PuedeActualizar || e.Motivo == "" {
		t.Errorf("sin verificación no se puede actualizar: %+v", e)
	}
}

func TestBuscarErrores(t *testing.T) {
	casos := map[int]string{
		http.StatusNotFound:            "no hay ninguna versión",
		http.StatusForbidden:           "más consultas",
		http.StatusInternalServerError: "error (500)",
	}
	for estado, texto := range casos {
		g := &githubFalso{estado: estado}
		a, _ := nuevoPara(t, "v1.0.0", g.servidor(t))
		_, err := a.Buscar(context.Background())
		var eu *Error
		if !errors.As(err, &eu) || !strings.Contains(eu.Mensaje, texto) {
			t.Errorf("estado %d: error %v; se esperaba un mensaje con %q", estado, err, texto)
		}
	}

	g := &githubFalso{etiqueta: "ultima"}
	a, _ := nuevoPara(t, "v1.0.0", g.servidor(t))
	if _, err := a.Buscar(context.Background()); err == nil {
		t.Error("una etiqueta que no es versión tendría que dar error")
	}

	a = Nuevo(Opciones{Actual: "v1.0.0", Fuente: "http://127.0.0.1:1/repos/x/y", Ejecutable: "x"})
	var eu *Error
	if _, err := a.Buscar(context.Background()); !errors.As(err, &eu) || !strings.Contains(eu.Mensaje, "internet") {
		t.Errorf("sin conexión: %v", err)
	}
}

func TestPreparar(t *testing.T) {
	g := &githubFalso{etiqueta: "v1.1.0", programa: []byte("programa nuevo")}
	a, exe := nuevoPara(t, "v1.0.0", g.servidor(t))
	dir := filepath.Dir(exe)
	// Restos de una actualización anterior que hay que limpiar.
	os.WriteFile(filepath.Join(dir, "CiclesMerlone.anterior.exe"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(dir, "CiclesMerlone.fallida.exe"), []byte("x"), 0o644)

	p, err := a.Preparar(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if p.Version != "v1.1.0" {
		t.Errorf("versión preparada %q", p.Version)
	}
	if p.ruta != filepath.Join(dir, "CiclesMerlone.nuevo.exe") {
		t.Errorf("ruta %q", p.ruta)
	}
	if b, _ := os.ReadFile(p.ruta); string(b) != "programa nuevo" {
		t.Errorf("contenido descargado %q", b)
	}
	if b, _ := os.ReadFile(exe); string(b) != "versión vieja" {
		t.Error("Preparar no tiene que tocar el programa en uso")
	}
	for _, n := range []string{"CiclesMerlone.anterior.exe", "CiclesMerlone.fallida.exe"} {
		if _, err := os.Stat(filepath.Join(dir, n)); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s tendría que haberse borrado", n)
		}
	}
}

func TestPrepararRechazaDescargaDanada(t *testing.T) {
	g := &githubFalso{etiqueta: "v1.1.0", programa: []byte("programa nuevo"),
		sumas: strings.Repeat("00", 32) + "  CiclesMerlone-windows-amd64.exe\n"}
	a, exe := nuevoPara(t, "v1.0.0", g.servidor(t))
	_, err := a.Preparar(context.Background())
	var eu *Error
	if !errors.As(err, &eu) || !strings.Contains(eu.Mensaje, "dañada") {
		t.Fatalf("se esperaba error de verificación, llegó %v", err)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(exe), "CiclesMerlone.nuevo.exe")); !errors.Is(err, os.ErrNotExist) {
		t.Error("la descarga dañada tendría que borrarse")
	}
}

func TestPrepararSinNada(t *testing.T) {
	g := &githubFalso{etiqueta: "v1.0.0", programa: []byte("igual")}
	srv := g.servidor(t)
	a, _ := nuevoPara(t, "v1.0.0", srv)
	if _, err := a.Preparar(context.Background()); err == nil || !strings.Contains(err.Error(), "última versión") {
		t.Errorf("sin versión nueva: %v", err)
	}
	a, _ = nuevoPara(t, "dev", srv)
	if _, err := a.Preparar(context.Background()); err == nil || !strings.Contains(err.Error(), "desarrollo") {
		t.Errorf("versión de desarrollo: %v", err)
	}
	if g.descargas["programa"] != 0 {
		t.Error("no tendría que haberse descargado nada")
	}
}

func TestRutasAuxiliares(t *testing.T) {
	a := Nuevo(Opciones{Ejecutable: filepath.Join("c", "CiclesMerlone.exe")})
	if r := a.ruta("anterior"); r != filepath.Join("c", "CiclesMerlone.anterior.exe") {
		t.Errorf("windows: %q", r)
	}
	a = Nuevo(Opciones{Ejecutable: filepath.Join("c", "cicles-merlone")})
	if r := a.ruta("nuevo"); r != filepath.Join("c", "cicles-merlone.nuevo") {
		t.Errorf("linux: %q", r)
	}
}
