package servidor

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Fedeu07/cicles-merlone/internal/almacen"
	"github.com/Fedeu07/cicles-merlone/internal/importacion"
	lt "github.com/Fedeu07/cicles-merlone/internal/listas/listastest"
)

type entorno struct {
	t       *testing.T
	h       http.Handler
	cerrado chan struct{}
}

func nuevoEntorno(t *testing.T, interfaz fstest.MapFS, ajustes ...func(*Opciones)) *entorno {
	t.Helper()
	dir := t.TempDir()
	a, err := almacen.Abrir(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { a.Cerrar() })
	e := &entorno{t: t, cerrado: make(chan struct{}, 1)}
	o := Opciones{
		Almacen:      a,
		Importacion:  importacion.Nuevo(a, "", slog.New(slog.NewTextHandler(io.Discard, nil))),
		Version:      "v9.9.9",
		CarpetaDatos: dir,
		AlCerrar:     func() { e.cerrado <- struct{}{} },
		Log:          slog.New(slog.NewTextHandler(io.Discard, nil)),
		Instancia:    "abc123",
	}
	if interfaz != nil {
		o.Interfaz = interfaz
	}
	for _, f := range ajustes {
		f(&o)
	}
	e.h = Nuevo(o)
	return e
}

func (e *entorno) pedir(metodo, ruta string, cuerpo io.Reader, encabezados map[string]string) *httptest.ResponseRecorder {
	e.t.Helper()
	r := httptest.NewRequest(metodo, "http://127.0.0.1:8423"+ruta, cuerpo)
	if metodo != http.MethodGet {
		r.Header.Set(EncabezadoPropio, "1")
	}
	for k, v := range encabezados {
		if v == "" {
			r.Header.Del(k)
		} else {
			r.Header.Set(k, v)
		}
	}
	w := httptest.NewRecorder()
	e.h.ServeHTTP(w, r)
	return w
}

func (e *entorno) json(metodo, ruta string, cuerpo any, quiero int, destino any) {
	e.t.Helper()
	var body io.Reader
	if cuerpo != nil {
		b, _ := json.Marshal(cuerpo)
		body = bytes.NewReader(b)
	}
	w := e.pedir(metodo, ruta, body, nil)
	if w.Code != quiero {
		e.t.Fatalf("%s %s: estado %d (quiero %d): %s", metodo, ruta, w.Code, quiero, w.Body.String())
	}
	if destino != nil {
		if err := json.Unmarshal(w.Body.Bytes(), destino); err != nil {
			e.t.Fatalf("respuesta inválida: %v: %s", err, w.Body.String())
		}
	}
}

func (e *entorno) subir(proveedor, nombre string, datos []byte) *httptest.ResponseRecorder {
	e.t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, _ := mw.CreateFormFile("archivo", nombre)
	fw.Write(datos)
	mw.Close()
	return e.pedir(http.MethodPost, "/api/listas/"+proveedor+"/previsualizar", &buf,
		map[string]string{"Content-Type": mw.FormDataContentType()})
}

func (e *entorno) cargar(proveedor, nombre string, datos []byte) {
	e.t.Helper()
	w := e.subir(proveedor, nombre, datos)
	if w.Code != http.StatusOK {
		e.t.Fatalf("previsualizar: %d %s", w.Code, w.Body.String())
	}
	var prev previsualizacionDTO
	json.Unmarshal(w.Body.Bytes(), &prev)
	e.json(http.MethodPost, "/api/listas/"+proveedor+"/confirmar", map[string]string{"token": prev.Token}, http.StatusOK, nil)
}

func TestSalud(t *testing.T) {
	e := nuevoEntorno(t, nil)
	var r map[string]string
	e.json(http.MethodGet, "/api/salud", nil, http.StatusOK, &r)
	if r["app"] != NombreApp || r["version"] != "v9.9.9" || r["instancia"] != "abc123" {
		t.Errorf("salud: %v", r)
	}
}

func TestSeguridad(t *testing.T) {
	e := nuevoEntorno(t, nil)
	// Host ajeno (DNS rebinding).
	r := httptest.NewRequest(http.MethodGet, "http://atacante.com/api/salud", nil)
	w := httptest.NewRecorder()
	e.h.ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Errorf("host ajeno: %d", w.Code)
	}
	// Modificación sin el encabezado propio (otra página web).
	w = e.pedir(http.MethodPost, "/api/sistema/cerrar", nil, map[string]string{EncabezadoPropio: ""})
	if w.Code != http.StatusForbidden {
		t.Errorf("sin encabezado: %d", w.Code)
	}
	select {
	case <-e.cerrado:
		t.Error("no tendría que haberse cerrado")
	default:
	}
	// localhost y [::1] están permitidos.
	for _, host := range []string{"localhost:5173", "[::1]:8423", "127.0.0.1"} {
		if !hostLocal(host) {
			t.Errorf("%s tendría que estar permitido", host)
		}
	}
	if hostLocal("192.168.0.10:8423") {
		t.Error("una IP de la red no está permitida")
	}
}

func TestCerrar(t *testing.T) {
	e := nuevoEntorno(t, nil)
	e.json(http.MethodPost, "/api/sistema/cerrar", nil, http.StatusOK, nil)
	<-e.cerrado
}

func TestSistema(t *testing.T) {
	e := nuevoEntorno(t, nil)
	var r map[string]string
	e.json(http.MethodGet, "/api/sistema", nil, http.StatusOK, &r)
	if r["version"] != "v9.9.9" || r["carpeta_datos"] == "" {
		t.Errorf("sistema: %v", r)
	}
}

func TestConfig(t *testing.T) {
	e := nuevoEntorno(t, nil)
	var c configDTO
	e.json(http.MethodGet, "/api/config", nil, http.StatusOK, &c)
	if len(c.Recargos) != 2 || c.Recargos[0] != 40 || c.Recargos[1] != 50 || c.Redondeo != 100 || c.MostrarCosto {
		t.Fatalf("config por defecto: %+v", c)
	}
	e.json(http.MethodPut, "/api/config", configDTO{Recargos: []float64{42.5, 60}, Redondeo: 50, MostrarCosto: true}, http.StatusOK, &c)
	e.json(http.MethodGet, "/api/config", nil, http.StatusOK, &c)
	if c.Recargos[0] != 42.5 || c.Recargos[1] != 60 || c.Redondeo != 50 || !c.MostrarCosto {
		t.Errorf("no se guardó: %+v", c)
	}
	var er errorDTO
	e.json(http.MethodPut, "/api/config", configDTO{Recargos: []float64{40}, Redondeo: 3}, http.StatusBadRequest, &er)
	if er.Codigo != "datos_invalidos" || !strings.Contains(er.Error, "edondeo") {
		t.Errorf("error: %+v", er)
	}
	e.json(http.MethodPut, "/api/config", configDTO{Recargos: []float64{-5}, Redondeo: 100}, http.StatusBadRequest, nil)
	w := e.pedir(http.MethodPut, "/api/config", strings.NewReader("{basura"), nil)
	if w.Code != http.StatusBadRequest {
		t.Errorf("json inválido: %d", w.Code)
	}
}

func TestListaVacia(t *testing.T) {
	e := nuevoEntorno(t, nil)
	var l listaDTO
	e.json(http.MethodGet, "/api/listas/clides", nil, http.StatusOK, &l)
	if l.Importacion != nil || len(l.Productos) != 0 || l.Nombre != "Clides" || len(l.Recargos) != 2 {
		t.Errorf("lista vacía: %+v", l)
	}
	e.json(http.MethodGet, "/api/listas/otro", nil, http.StatusNotFound, nil)
}

func TestCargaCompleta(t *testing.T) {
	e := nuevoEntorno(t, nil)
	w := e.subir("clides", "LISTA CLIDES 05 DE OCTUBRE DE 2026.xlsx", lt.EjemploClides())
	if w.Code != http.StatusOK {
		t.Fatalf("previsualizar: %d %s", w.Code, w.Body.String())
	}
	var prev previsualizacionDTO
	json.Unmarshal(w.Body.Bytes(), &prev)
	if prev.Token == "" || prev.Resumen.Productos != 12 || prev.FechaLista == nil || *prev.FechaLista != "2026-10-05" || prev.Actual != nil {
		t.Fatalf("previsualización: %+v", prev)
	}
	if prev.Advertencias == nil || prev.Diferencias.EjemplosNuevos == nil {
		t.Error("las listas vacías tienen que ir como [] y no null")
	}

	// Antes de confirmar, la lista sigue vacía.
	var l listaDTO
	e.json(http.MethodGet, "/api/listas/clides", nil, http.StatusOK, &l)
	if l.Importacion != nil {
		t.Fatal("no se puede cargar antes de confirmar")
	}

	var imp importacionDTO
	e.json(http.MethodPost, "/api/listas/clides/confirmar", map[string]string{"token": prev.Token}, http.StatusOK, &imp)
	if imp.Archivo != "LISTA CLIDES 05 DE OCTUBRE DE 2026.xlsx" {
		t.Errorf("importación: %+v", imp)
	}

	e.json(http.MethodGet, "/api/listas/clides", nil, http.StatusOK, &l)
	if l.Importacion == nil || len(l.Productos) != 12 || l.Anterior != nil {
		t.Fatalf("lista: %+v", l)
	}
	var cuero, sinStock *productoDTO
	for i := range l.Productos {
		switch l.Productos[i].Nombre {
		case "Cuero 28mm":
			cuero = &l.Productos[i]
		case "Cámara 20x1.75 válvula fina":
			sinStock = &l.Productos[i]
		}
	}
	// 1300 + 40 % = 1820 → 1900; + 50 % = 1950 → 2000 (centena hacia arriba).
	if cuero == nil || len(cuero.Precios) != 2 || cuero.Precios[0] != 1900 || cuero.Precios[1] != 2000 {
		t.Errorf("precios: %+v", cuero)
	}
	if cuero.Costo != nil {
		t.Error("el costo no se puede enviar si 'mostrar costo' está desactivado")
	}
	if cuero.Codigo != "101001" || cuero.Categoria == "" || cuero.Estado != "disponible" {
		t.Errorf("producto: %+v", cuero)
	}
	if sinStock == nil || sinStock.Estado != "sin_stock" || len(sinStock.Precios) != 0 {
		t.Errorf("sin stock: %+v", sinStock)
	}
	// La respuesta cruda tampoco menciona el costo.
	w = e.pedir(http.MethodGet, "/api/listas/clides", nil, nil)
	if strings.Contains(w.Body.String(), `"costo"`) {
		t.Error("la respuesta contiene el costo")
	}

	// Con "mostrar costo" y otros recargos.
	e.json(http.MethodPut, "/api/config", configDTO{Recargos: []float64{10, 20}, Redondeo: 1, MostrarCosto: true}, http.StatusOK, nil)
	e.json(http.MethodGet, "/api/listas/clides", nil, http.StatusOK, &l)
	for _, p := range l.Productos {
		if p.Nombre == "Cuero 28mm" {
			if p.Costo == nil || *p.Costo != 1300 || p.Precios[0] != 1430 || p.Precios[1] != 1560 {
				t.Errorf("con costo: %+v", p)
			}
		}
	}
	if !l.MostrarCosto || l.Recargos[0] != 10 {
		t.Errorf("lista: recargos %v mostrar %v", l.Recargos, l.MostrarCosto)
	}

	// Daniel sigue vacío: las listas no se mezclan.
	e.json(http.MethodGet, "/api/listas/daniel", nil, http.StatusOK, &l)
	if l.Importacion != nil {
		t.Error("Daniel no tendría que tener lista")
	}
}

func TestSegundaCargaYRestaurar(t *testing.T) {
	e := nuevoEntorno(t, nil)
	e.cargar("clides", "LISTA CLIDES 05 DE OCTUBRE DE 2026.xlsx", lt.EjemploClides())

	w := e.subir("clides", "LISTA CLIDES 02 DE NOVIEMBRE DE 2026.xlsx", lt.EjemploClidesNueva())
	var prev previsualizacionDTO
	json.Unmarshal(w.Body.Bytes(), &prev)
	d := prev.Diferencias
	if !d.HayAnterior || d.Subieron != 4 || d.Bajaron != 1 || d.Nuevos != 1 || d.Eliminados != 1 {
		t.Fatalf("diferencias: %+v", d)
	}
	sub := d.EjemplosSubieron[0]
	if sub.Variacion == nil || *sub.Variacion != 7.7 { // 1300 → 1400
		t.Errorf("variación: %+v", sub)
	}
	if sub.CostoAnterior != nil {
		t.Error("con el costo oculto no se envían costos en la previsualización")
	}
	if prev.Actual == nil {
		t.Error("tiene que informar la lista actual")
	}
	e.json(http.MethodPost, "/api/listas/clides/confirmar", map[string]string{"token": prev.Token}, http.StatusOK, nil)

	var l listaDTO
	e.json(http.MethodGet, "/api/listas/clides", nil, http.StatusOK, &l)
	if l.Anterior == nil || *l.Anterior.FechaLista != "2026-10-05" || *l.Importacion.FechaLista != "2026-11-02" {
		t.Fatalf("lista: %+v / %+v", l.Importacion, l.Anterior)
	}

	e.json(http.MethodPost, "/api/listas/clides/restaurar-anterior", nil, http.StatusOK, nil)
	e.json(http.MethodGet, "/api/listas/clides", nil, http.StatusOK, &l)
	if *l.Importacion.FechaLista != "2026-10-05" || l.Anterior != nil {
		t.Errorf("no se restauró: %+v", l.Importacion)
	}
	var er errorDTO
	e.json(http.MethodPost, "/api/listas/clides/restaurar-anterior", nil, http.StatusConflict, &er)
	if er.Codigo != "sin_anterior" {
		t.Errorf("error: %+v", er)
	}
}

func TestErroresDeCarga(t *testing.T) {
	e := nuevoEntorno(t, nil)
	casos := []struct {
		proveedor, archivo string
		datos              []byte
		estado             int
		codigo             string
	}{
		{"clides", "DANIEL MOLINA.xlsx", lt.EjemploDaniel(), http.StatusConflict, "proveedor_distinto"},
		{"clides", "x.xlsx", []byte("no es excel"), http.StatusUnprocessableEntity, "archivo_invalido"},
		{"daniel", "x.xlsx", lt.DebeExcel(lt.Hoja{Nombre: "H", Filas: [][]any{{"a", "b"}}}), http.StatusUnprocessableEntity, "formato_desconocido"},
		{"clides", "x.xlsx", lt.DebeExcel(lt.ClidesConFilas([]any{101001, "A", "SIN STOCK"})), http.StatusUnprocessableEntity, "sin_productos"},
	}
	for _, c := range casos {
		w := e.subir(c.proveedor, c.archivo, c.datos)
		var er errorDTO
		json.Unmarshal(w.Body.Bytes(), &er)
		if w.Code != c.estado || er.Codigo != c.codigo || er.Error == "" {
			t.Errorf("%s: estado %d código %q; quiero %d %q", c.codigo, w.Code, er.Codigo, c.estado, c.codigo)
		}
		if c.codigo == "proveedor_distinto" {
			det, _ := er.Detalle.(map[string]any)
			if det["detectado"] != "daniel" {
				t.Errorf("detalle: %v", er.Detalle)
			}
		}
	}
	// Sin archivo.
	w := e.pedir(http.MethodPost, "/api/listas/clides/previsualizar", strings.NewReader(""), nil)
	if w.Code != http.StatusBadRequest {
		t.Errorf("sin archivo: %d", w.Code)
	}
	// Token inválido.
	var er errorDTO
	e.json(http.MethodPost, "/api/listas/clides/confirmar", map[string]string{"token": "inventado"}, http.StatusGone, &er)
	e.json(http.MethodPost, "/api/listas/clides/confirmar", map[string]string{}, http.StatusBadRequest, nil)
}

func TestInterfaz(t *testing.T) {
	fsys := fstest.MapFS{
		"index.html":      {Data: []byte("<html>inicio</html>")},
		"assets/app-1.js": {Data: []byte("console.log(1)")},
		"favicon.png":     {Data: []byte("png")},
	}
	e := nuevoEntorno(t, fsys)

	w := e.pedir(http.MethodGet, "/", nil, nil)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "inicio") || w.Header().Get("Cache-Control") != "no-cache" {
		t.Errorf("index: %d %q %q", w.Code, w.Body.String(), w.Header().Get("Cache-Control"))
	}
	w = e.pedir(http.MethodGet, "/assets/app-1.js", nil, nil)
	if w.Code != 200 || !strings.Contains(w.Header().Get("Cache-Control"), "immutable") {
		t.Errorf("asset: %d %v", w.Code, w.Header())
	}
	w = e.pedir(http.MethodGet, "/configuracion", nil, nil) // ruta de la interfaz
	if !strings.Contains(w.Body.String(), "inicio") {
		t.Errorf("las rutas desconocidas devuelven index.html: %q", w.Body.String())
	}
	// Intentar salir de la carpeta: se redirige a la ruta limpia del propio
	// servidor, que devuelve la interfaz.
	w = e.pedir(http.MethodGet, "/../../etc/passwd", nil, nil)
	if w.Code != http.StatusTemporaryRedirect || w.Header().Get("Location") != "/etc/passwd" {
		t.Errorf("salir de la carpeta: %d %v", w.Code, w.Header())
	}
	w = e.pedir(http.MethodGet, "/etc/passwd", nil, nil)
	if !strings.Contains(w.Body.String(), "inicio") {
		t.Errorf("ruta inexistente: %q", w.Body.String())
	}
	w = e.pedir(http.MethodGet, "/api/no-existe", nil, nil)
	if w.Code != http.StatusNotFound {
		t.Errorf("api inexistente: %d", w.Code)
	}
}

func TestSinInterfazCompilada(t *testing.T) {
	e := nuevoEntorno(t, nil)
	w := e.pedir(http.MethodGet, "/", nil, nil)
	if !strings.Contains(w.Body.String(), "make build") {
		t.Errorf("tendría que explicar cómo compilar: %q", w.Body.String())
	}
	e2 := nuevoEntorno(t, fstest.MapFS{".gitkeep": {}})
	w = e2.pedir(http.MethodGet, "/", nil, nil)
	if !strings.Contains(w.Body.String(), "make build") {
		t.Errorf("sin index.html: %q", w.Body.String())
	}
}
