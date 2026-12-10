package app

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// arrancar levanta el programa en un puerto libre y devuelve su URL.
func arrancar(t *testing.T, o Opciones) (string, context.CancelFunc, chan error) {
	t.Helper()
	listo := make(chan string, 1)
	o.AlEstarListo = func(u string) { listo <- u }
	ctx, cancelar := context.WithCancel(context.Background())
	fin := make(chan error, 1)
	go func() { fin <- Ejecutar(ctx, o) }()
	select {
	case u := <-listo:
		return u, cancelar, fin
	case err := <-fin:
		t.Fatalf("terminó antes de arrancar: %v", err)
	case <-time.After(10 * time.Second):
		t.Fatal("no arrancó")
	}
	return "", cancelar, fin
}

func TestArranqueCompleto(t *testing.T) {
	datos := t.TempDir()
	abierta := make(chan string, 1)
	url, cancelar, fin := arrancar(t, Opciones{
		CarpetaDatos:   datos,
		Version:        "v1.2.3",
		AbrirNavegador: func(u string) error { abierta <- u; return nil },
	})

	resp, err := http.Get(url + "api/salud")
	if err != nil {
		t.Fatal(err)
	}
	var salud map[string]string
	json.NewDecoder(resp.Body).Decode(&salud)
	resp.Body.Close()
	if salud["version"] != "v1.2.3" {
		t.Errorf("salud: %v", salud)
	}
	select {
	case u := <-abierta:
		if u != url {
			t.Errorf("tendría que abrir el navegador en %s; abrió %q", url, u)
		}
	case <-time.After(5 * time.Second):
		t.Error("no abrió el navegador")
	}
	if !strings.HasPrefix(url, "http://127.0.0.1:") {
		t.Errorf("solo tiene que escuchar en la propia computadora: %s", url)
	}

	// Se crearon la base, el registro y el primer respaldo.
	for _, ruta := range []string{"cicles-merlone.db", "registros/cicles-merlone.log"} {
		if _, err := os.Stat(filepath.Join(datos, ruta)); err != nil {
			t.Errorf("falta %s: %v", ruta, err)
		}
	}
	respaldos, _ := os.ReadDir(filepath.Join(datos, "respaldos"))
	if len(respaldos) != 1 {
		t.Errorf("respaldos: %d", len(respaldos))
	}

	cancelar()
	if err := <-fin; err != nil {
		t.Errorf("cierre: %v", err)
	}
}

func TestCerrarDesdeLaInterfaz(t *testing.T) {
	url, cancelar, fin := arrancar(t, Opciones{CarpetaDatos: t.TempDir()})
	defer cancelar()
	req, _ := http.NewRequest(http.MethodPost, url+"api/sistema/cerrar", nil)
	req.Header.Set("X-Cicles-Merlone", "1")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	select {
	case err := <-fin:
		if err != nil {
			t.Errorf("cierre: %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("no se cerró")
	}
}

func TestSegundaInstanciaSoloAbreElNavegador(t *testing.T) {
	url, cancelar, fin := arrancar(t, Opciones{CarpetaDatos: t.TempDir()})
	defer func() { cancelar(); <-fin }()

	_, puerto, _ := net.SplitHostPort(strings.TrimSuffix(strings.TrimPrefix(url, "http://"), "/"))
	var p int
	for _, c := range puerto {
		p = p*10 + int(c-'0')
	}
	var abierta string
	err := Ejecutar(context.Background(), Opciones{
		CarpetaDatos:   t.TempDir(),
		Puerto:         p,
		AbrirNavegador: func(u string) error { abierta = u; return nil },
	})
	if err != nil {
		t.Fatalf("la segunda instancia no tiene que fallar: %v", err)
	}
	if abierta != url {
		t.Errorf("tendría que abrir %s; abrió %q", url, abierta)
	}
}

func TestPuertoOcupadoPorOtroPrograma(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go http.Serve(ln, http.NotFoundHandler())
	p := ln.Addr().(*net.TCPAddr).Port

	err = Ejecutar(context.Background(), Opciones{CarpetaDatos: t.TempDir(), Puerto: p})
	if err == nil || !strings.Contains(err.Error(), "ocupado") {
		t.Errorf("quiero error de puerto ocupado, obtuve %v", err)
	}
}

func TestRotacionDelRegistro(t *testing.T) {
	dir := t.TempDir()
	ruta := filepath.Join(dir, "cicles-merlone.log")
	os.WriteFile(ruta, make([]byte, TamanoMaximoRegistro+1), 0o644)
	log, cerrar, err := abrirRegistro(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	log.Info("hola")
	cerrar()
	if _, err := os.Stat(ruta + ".1"); err != nil {
		t.Error("tendría que rotar el registro grande")
	}
	info, _ := os.Stat(ruta)
	if info.Size() > 1000 {
		t.Errorf("el registro nuevo tendría que ser chico: %d", info.Size())
	}
}

func TestReinicioEsperaQueSeLibereElPuerto(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	p := ln.Addr().(*net.TCPAddr).Port
	// El programa anterior suelta el puerto un rato después.
	go func() {
		time.Sleep(time.Second)
		ln.Close()
	}()
	abierto := false
	url, cancelar, fin := arrancar(t, Opciones{
		CarpetaDatos:   t.TempDir(),
		Puerto:         p,
		Reinicio:       true,
		AbrirNavegador: func(string) error { abierto = true; return nil },
	})
	if !strings.HasSuffix(url, ":"+strconv.Itoa(p)+"/") {
		t.Errorf("url %s", url)
	}
	cancelar()
	if err := <-fin; err != nil {
		t.Errorf("cierre: %v", err)
	}
	if abierto {
		t.Error("al reiniciarse no abre otra pestaña: la que estaba abierta se recarga sola")
	}
}

func TestSaludCambiaDeInstanciaEnCadaArranque(t *testing.T) {
	instancia := func() string {
		url, cancelar, fin := arrancar(t, Opciones{CarpetaDatos: t.TempDir()})
		defer func() { cancelar(); <-fin }()
		resp, err := http.Get(url + "api/salud")
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var s map[string]string
		json.NewDecoder(resp.Body).Decode(&s)
		return s["instancia"]
	}
	a, b := instancia(), instancia()
	if a == "" || a == b {
		t.Errorf("instancias %q y %q", a, b)
	}
}
