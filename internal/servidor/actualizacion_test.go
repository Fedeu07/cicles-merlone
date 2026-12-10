package servidor

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Fedeu07/cicles-merlone/internal/actualizacion"
)

// githubFalso publica la versión etiqueta con un programa de contenido fijo.
func githubFalso(t *testing.T, etiqueta string, sumaCorrecta bool) *httptest.Server {
	t.Helper()
	programa := []byte("programa nuevo")
	h := sha256.Sum256(programa)
	suma := hex.EncodeToString(h[:])
	if !sumaCorrecta {
		suma = strings.Repeat("0", 64)
	}
	var srv *httptest.Server
	mux := http.NewServeMux()
	mux.HandleFunc("GET /repos/x/y/releases/latest", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{
			"tag_name": etiqueta,
			"body":     "- Novedad.",
			"assets": []map[string]string{
				{"name": "CiclesMerlone-windows-amd64.exe", "browser_download_url": srv.URL + "/programa"},
				{"name": actualizacion.ArchivoSumas, "browser_download_url": srv.URL + "/sumas"},
			},
		})
	})
	mux.HandleFunc("GET /programa", func(w http.ResponseWriter, r *http.Request) { w.Write(programa) })
	mux.HandleFunc("GET /sumas", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(suma + "  CiclesMerlone-windows-amd64.exe\n"))
	})
	srv = httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// conActualizador agrega un actualizador que consulta fuente y anota en
// pedidas las versiones que se pidieron instalar.
func conActualizador(t *testing.T, fuente string, pedidas chan string) func(*Opciones) {
	return func(o *Opciones) {
		exe := filepath.Join(t.TempDir(), "CiclesMerlone.exe")
		os.WriteFile(exe, []byte("viejo"), 0o755)
		o.Actualizador = actualizacion.Nuevo(actualizacion.Opciones{
			Actual: o.Version, Fuente: fuente + "/repos/x/y", Ejecutable: exe, SO: "windows", Arq: "amd64",
		})
		o.AlActualizar = func(p *actualizacion.Preparada) { pedidas <- p.Version }
	}
}

func TestBuscarActualizacion(t *testing.T) {
	srv := githubFalso(t, "v10.0.0", true)
	e := nuevoEntorno(t, nil, conActualizador(t, srv.URL, nil))
	var r actualizacionDTO
	e.json(http.MethodPost, "/api/actualizacion/buscar", nil, http.StatusOK, &r)
	if !r.HayNueva || !r.PuedeActualizar || r.Actual != "v9.9.9" || r.Ultima != "v10.0.0" || r.Notas != "- Novedad." {
		t.Errorf("respuesta: %+v", r)
	}
	// Desde otra página web (sin el encabezado propio) no se puede.
	if w := e.pedir(http.MethodPost, "/api/actualizacion/buscar", nil, map[string]string{EncabezadoPropio: ""}); w.Code != http.StatusForbidden {
		t.Errorf("sin encabezado: %d", w.Code)
	}
}

func TestBuscarActualizacionSinActualizador(t *testing.T) {
	e := nuevoEntorno(t, nil)
	var r actualizacionDTO
	e.json(http.MethodPost, "/api/actualizacion/buscar", nil, http.StatusOK, &r)
	if r.PuedeActualizar || r.Motivo == "" {
		t.Errorf("respuesta: %+v", r)
	}
	e.json(http.MethodPost, "/api/actualizacion/aplicar", nil, http.StatusConflict, nil)
}

func TestBuscarActualizacionSinInternet(t *testing.T) {
	e := nuevoEntorno(t, nil, conActualizador(t, "http://127.0.0.1:1", nil))
	var r errorDTO
	e.json(http.MethodPost, "/api/actualizacion/buscar", nil, http.StatusBadGateway, &r)
	if r.Codigo != "actualizacion" || !strings.Contains(r.Error, "internet") {
		t.Errorf("respuesta: %+v", r)
	}
}

func TestAplicarActualizacion(t *testing.T) {
	srv := githubFalso(t, "v10.0.0", true)
	pedidas := make(chan string, 2)
	e := nuevoEntorno(t, nil, conActualizador(t, srv.URL, pedidas))
	var r map[string]string
	e.json(http.MethodPost, "/api/actualizacion/aplicar", nil, http.StatusAccepted, &r)
	if r["version"] != "v10.0.0" {
		t.Errorf("respuesta: %v", r)
	}
	select {
	case v := <-pedidas:
		if v != "v10.0.0" {
			t.Errorf("se pidió instalar %q", v)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no se pidió reiniciar con la versión nueva")
	}
	// Antes de actualizar se hizo un respaldo de los datos.
	respaldos, _ := filepath.Glob(filepath.Join(carpetaDatosDe(t, e), "respaldos", "*.db"))
	if len(respaldos) != 1 {
		t.Errorf("respaldos: %v", respaldos)
	}
	// Un segundo pedido mientras se actualiza se rechaza.
	e.json(http.MethodPost, "/api/actualizacion/aplicar", nil, http.StatusConflict, nil)
}

func TestAplicarActualizacionDescargaDanada(t *testing.T) {
	srv := githubFalso(t, "v10.0.0", false)
	pedidas := make(chan string, 1)
	e := nuevoEntorno(t, nil, conActualizador(t, srv.URL, pedidas))
	var r errorDTO
	e.json(http.MethodPost, "/api/actualizacion/aplicar", nil, http.StatusBadGateway, &r)
	if !strings.Contains(r.Error, "dañada") {
		t.Errorf("respuesta: %+v", r)
	}
	if len(pedidas) != 0 {
		t.Error("no tendría que reiniciarse")
	}
	// Se puede volver a intentar.
	e.json(http.MethodPost, "/api/actualizacion/aplicar", nil, http.StatusBadGateway, nil)
}

func carpetaDatosDe(t *testing.T, e *entorno) string {
	t.Helper()
	var s map[string]string
	e.json(http.MethodGet, "/api/sistema", nil, http.StatusOK, &s)
	return s["carpeta_datos"]
}
