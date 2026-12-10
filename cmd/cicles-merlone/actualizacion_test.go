package main

// Pruebas de punta a punta de la actualización: compilan versiones reales del
// programa, publican una en un GitHub falso y la instalan con el botón (la
// API). Corren en Linux y, en la integración continua, también en Windows.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/Fedeu07/cicles-merlone/internal/actualizacion"
)

type salud struct {
	Version   string `json:"version"`
	Instancia string `json:"instancia"`
}

func TestActualizacionCompleta(t *testing.T) {
	p := prepararPrueba(t, "v1.0.0")
	p.publicar(t, "v1.0.1", p.compilar(t, "v1.0.1"))
	p.arrancar(t)
	antes := p.esperarSalud(t, "")

	var estado struct {
		HayNueva        bool   `json:"hay_nueva"`
		PuedeActualizar bool   `json:"puede_actualizar"`
		Ultima          string `json:"ultima"`
	}
	p.post(t, "api/actualizacion/buscar", http.StatusOK, &estado)
	if !estado.HayNueva || !estado.PuedeActualizar || estado.Ultima != "v1.0.1" {
		t.Fatalf("buscar: %+v", estado)
	}
	p.post(t, "api/actualizacion/aplicar", http.StatusAccepted, nil)

	despues := p.esperarSalud(t, antes.Instancia)
	if despues.Version != "v1.0.1" {
		t.Fatalf("después de actualizar responde %+v", despues)
	}
	p.esperarFin(t) // el programa viejo terminó solo y sin error
	if v := versionDe(t, p.exe); v != "v1.0.1" {
		t.Errorf("el programa instalado es %s", v)
	}
	if v := versionDe(t, p.ruta("anterior")); v != "v1.0.0" {
		t.Errorf("la copia anterior es %s", v)
	}
	if respaldos, _ := filepath.Glob(filepath.Join(p.datos, "respaldos", "*.db")); len(respaldos) == 0 {
		t.Error("no se hizo el respaldo antes de actualizar")
	}
	// Ya está en la última: no hay nada nuevo.
	p.post(t, "api/actualizacion/buscar", http.StatusOK, &estado)
	if estado.HayNueva {
		t.Errorf("después de actualizar: %+v", estado)
	}
}

func TestActualizacionRotaVuelveALaAnterior(t *testing.T) {
	p := prepararPrueba(t, "v1.0.0")
	p.publicar(t, "v1.0.1", p.compilarPaquete(t, "./testdata/roto", ""))
	p.arrancar(t)
	antes := p.esperarSalud(t, "")

	p.post(t, "api/actualizacion/aplicar", http.StatusAccepted, nil)
	despues := p.esperarSalud(t, antes.Instancia)
	if despues.Version != "v1.0.0" {
		t.Fatalf("tendría que seguir la versión anterior; responde %+v", despues)
	}
	p.esperarFin(t)
	if v := versionDe(t, p.exe); v != "v1.0.0" {
		t.Errorf("el programa instalado es %s", v)
	}
	if _, err := os.Stat(p.ruta("fallida")); err != nil {
		t.Errorf("la versión rota tendría que quedar apartada: %v", err)
	}
}

// ---------- Ayudas ----------

type prueba struct {
	dir, exe, datos string
	puerto          int
	github          string
	proceso         *exec.Cmd
	termino         chan error
}

func prepararPrueba(t *testing.T, version string) *prueba {
	t.Helper()
	if testing.Short() {
		t.Skip("compila el programa varias veces")
	}
	p := &prueba{dir: t.TempDir()}
	p.exe = filepath.Join(p.dir, "programa", "CiclesMerlone"+extension())
	p.datos = filepath.Join(p.dir, "programa", "datos")
	os.MkdirAll(filepath.Dir(p.exe), 0o755)
	os.Rename(p.compilar(t, version), p.exe)
	p.puerto = puertoLibre(t)
	t.Cleanup(func() { p.cerrar(t) })
	return p
}

func extension() string {
	if runtime.GOOS == "windows" {
		return ".exe"
	}
	return ""
}

func (p *prueba) ruta(sufijo string) string {
	return filepath.Join(filepath.Dir(p.exe), "CiclesMerlone."+sufijo+extension())
}

func (p *prueba) url(ruta string) string {
	return fmt.Sprintf("http://127.0.0.1:%d/%s", p.puerto, ruta)
}

func (p *prueba) compilar(t *testing.T, version string) string {
	return p.compilarPaquete(t, ".", version)
}

func (p *prueba) compilarPaquete(t *testing.T, paquete, version string) string {
	t.Helper()
	salida := filepath.Join(p.dir, "compilado", fmt.Sprintf("%s-%d%s", version, time.Now().UnixNano(), extension()))
	args := []string{"build", "-o", salida}
	if version != "" {
		args = append(args, "-ldflags", "-X github.com/Fedeu07/cicles-merlone/internal/version.Version="+version)
	}
	cmd := exec.Command("go", append(args, paquete)...)
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("compilando %s: %v\n%s", paquete, err, out)
	}
	return salida
}

// publicar levanta un GitHub falso con esa versión y ese programa.
func (p *prueba) publicar(t *testing.T, etiqueta, programa string) {
	t.Helper()
	datos, err := os.ReadFile(programa)
	if err != nil {
		t.Fatal(err)
	}
	h := sha256.Sum256(datos)
	nombre := actualizacion.NombreArchivo(runtime.GOOS, runtime.GOARCH)
	var srv *httptest.Server
	mux := http.NewServeMux()
	mux.HandleFunc("GET /repos/x/y/releases/latest", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{
			"tag_name": etiqueta,
			"body":     "- Prueba.",
			"assets": []map[string]string{
				{"name": nombre, "browser_download_url": srv.URL + "/programa"},
				{"name": actualizacion.ArchivoSumas, "browser_download_url": srv.URL + "/sumas"},
			},
		})
	})
	mux.HandleFunc("GET /programa", func(w http.ResponseWriter, r *http.Request) { w.Write(datos) })
	mux.HandleFunc("GET /sumas", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "%s  %s\n", hex.EncodeToString(h[:]), nombre)
	})
	srv = httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	p.github = srv.URL + "/repos/x/y"
}

func (p *prueba) arrancar(t *testing.T) {
	t.Helper()
	p.proceso = exec.Command(p.exe, "-sin-navegador", "-puerto", fmt.Sprint(p.puerto),
		"-datos", p.datos, "-fuente-versiones", p.github)
	if err := p.proceso.Start(); err != nil {
		t.Fatal(err)
	}
	p.termino = make(chan error, 1)
	go func() { p.termino <- p.proceso.Wait() }()
}

// esperarSalud espera a que el programa responda con una instancia distinta
// de la indicada (o cualquiera, si es "").
func (p *prueba) esperarSalud(t *testing.T, distintaDe string) salud {
	t.Helper()
	limite := time.Now().Add(3 * time.Minute)
	cliente := http.Client{Timeout: 2 * time.Second}
	for time.Now().Before(limite) {
		if resp, err := cliente.Get(p.url("api/salud")); err == nil {
			var s salud
			json.NewDecoder(resp.Body).Decode(&s)
			resp.Body.Close()
			if s.Instancia != "" && s.Instancia != distintaDe {
				return s
			}
		}
		time.Sleep(200 * time.Millisecond)
	}
	t.Fatalf("el programa no respondió\n%s", p.registro())
	return salud{}
}

func (p *prueba) esperarFin(t *testing.T) {
	t.Helper()
	select {
	case err := <-p.termino:
		if err != nil {
			t.Errorf("el programa viejo terminó con error: %v\n%s", err, p.registro())
		}
	case <-time.After(time.Minute):
		t.Errorf("el programa viejo no terminó")
	}
}

func (p *prueba) post(t *testing.T, ruta string, quiero int, destino any) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodPost, p.url(ruta), nil)
	req.Header.Set("X-Cicles-Merlone", "1")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != quiero {
		var cuerpo map[string]any
		json.NewDecoder(resp.Body).Decode(&cuerpo)
		t.Fatalf("POST %s: %d (quiero %d): %v", ruta, resp.StatusCode, quiero, cuerpo)
	}
	if destino != nil {
		json.NewDecoder(resp.Body).Decode(destino)
	}
}

// cerrar cierra el programa que esté atendiendo en el puerto (sea el original
// o el que arrancó la actualización).
func (p *prueba) cerrar(t *testing.T) {
	req, _ := http.NewRequest(http.MethodPost, p.url("api/sistema/cerrar"), nil)
	req.Header.Set("X-Cicles-Merlone", "1")
	if resp, err := http.DefaultClient.Do(req); err == nil {
		resp.Body.Close()
	}
	limite := time.Now().Add(15 * time.Second)
	for time.Now().Before(limite) {
		if c, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", p.puerto), time.Second); err != nil {
			break
		} else {
			c.Close()
		}
		time.Sleep(200 * time.Millisecond)
	}
	if p.proceso != nil && p.proceso.ProcessState == nil {
		p.proceso.Process.Kill()
	}
	if t.Failed() {
		t.Log(p.registro())
	}
}

func (p *prueba) registro() string {
	b, _ := os.ReadFile(filepath.Join(p.datos, "registros", "cicles-merlone.log"))
	return "registro del programa:\n" + string(b)
}

func versionDe(t *testing.T, exe string) string {
	t.Helper()
	out, err := exec.Command(exe, "-version").Output()
	if err != nil {
		t.Fatalf("%s -version: %v", exe, err)
	}
	return strings.TrimSpace(string(out))
}

func puertoLibre(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port
}
