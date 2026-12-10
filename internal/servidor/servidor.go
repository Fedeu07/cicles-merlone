// Package servidor expone la API HTTP que usa la interfaz y sirve la
// interfaz compilada. Solo escucha en la propia computadora (127.0.0.1).
package servidor

import (
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"path"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/Fedeu07/cicles-merlone/internal/actualizacion"
	"github.com/Fedeu07/cicles-merlone/internal/almacen"
	"github.com/Fedeu07/cicles-merlone/internal/importacion"
	"github.com/Fedeu07/cicles-merlone/internal/listas"
	"github.com/Fedeu07/cicles-merlone/internal/precios"
)

// NombreApp identifica al programa en /api/salud (sirve para detectar si ya
// hay una instancia abierta).
const NombreApp = "cicles-merlone"

// EncabezadoPropio debe venir en toda petición que modifica datos. Un sitio
// web cualquiera abierto en Chrome no puede agregarlo sin permiso del servidor
// (CORS), así que esto impide que otra página toque el programa.
const EncabezadoPropio = "X-Cicles-Merlone"

// TamanoMaximoArchivo es el tamaño máximo de un Excel a cargar.
const TamanoMaximoArchivo = 25 << 20 // 25 MB

// Opciones para crear el servidor.
type Opciones struct {
	Almacen      *almacen.Almacen
	Importacion  *importacion.Servicio
	Version      string
	CarpetaDatos string
	Interfaz     fs.FS  // archivos de la interfaz; nil = no se sirve
	AlCerrar     func() // se llama cuando el usuario pide cerrar el programa
	Log          *slog.Logger

	// Instancia identifica este arranque del programa: cambia cada vez que
	// arranca, así la interfaz sabe cuándo se reinició al actualizarse.
	Instancia string
	// Actualizador busca e instala versiones nuevas (nil = no disponible).
	Actualizador *actualizacion.Actualizador
	// AlActualizar recibe la versión nueva ya descargada: el programa tiene
	// que cerrarse e instalarla (ver app.Ejecutar).
	AlActualizar func(*actualizacion.Preparada)
}

type servidor struct {
	Opciones
	actualizando atomic.Bool
}

// Nuevo devuelve el manejador HTTP del programa.
func Nuevo(o Opciones) http.Handler {
	if o.Log == nil {
		o.Log = slog.Default()
	}
	s := &servidor{Opciones: o}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/salud", s.salud)
	mux.HandleFunc("GET /api/sistema", s.sistema)
	mux.HandleFunc("POST /api/sistema/cerrar", s.cerrar)
	mux.HandleFunc("POST /api/actualizacion/buscar", s.buscarActualizacion)
	mux.HandleFunc("POST /api/actualizacion/aplicar", s.aplicarActualizacion)
	mux.HandleFunc("GET /api/config", s.verConfig)
	mux.HandleFunc("PUT /api/config", s.guardarConfig)
	mux.HandleFunc("GET /api/listas/{proveedor}", s.verLista)
	mux.HandleFunc("POST /api/listas/{proveedor}/previsualizar", s.previsualizar)
	mux.HandleFunc("POST /api/listas/{proveedor}/confirmar", s.confirmar)
	mux.HandleFunc("POST /api/listas/{proveedor}/restaurar-anterior", s.restaurarAnterior)
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		escribirError(w, http.StatusNotFound, "no_existe", "Ruta inexistente.", nil)
	})
	mux.Handle("/", s.interfaz())
	return s.seguridad(s.recuperar(mux))
}

// ---------- Middleware ----------

// seguridad rechaza peticiones que no vienen de la propia computadora o que
// modifican datos sin el encabezado propio.
func (s *servidor) seguridad(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !hostLocal(r.Host) {
			escribirError(w, http.StatusForbidden, "host_no_permitido", "Acceso no permitido.", nil)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Header.Get(EncabezadoPropio) != "1" {
			escribirError(w, http.StatusForbidden, "origen_no_permitido", "Acceso no permitido.", nil)
			return
		}
		siguiente.ServeHTTP(w, r)
	})
}

// hostLocal evita ataques de "DNS rebinding": solo se aceptan nombres locales.
func hostLocal(host string) bool {
	h, _, err := net.SplitHostPort(host)
	if err != nil {
		h = host
	}
	h = strings.Trim(h, "[]")
	return h == "127.0.0.1" || h == "localhost" || h == "::1"
}

func (s *servidor) recuperar(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				s.Log.Error("pánico atendiendo petición", "ruta", r.URL.Path, "error", v)
				escribirError(w, http.StatusInternalServerError, "error_interno", "Ocurrió un error inesperado.", nil)
			}
		}()
		siguiente.ServeHTTP(w, r)
	})
}

// ---------- Respuestas ----------

type errorDTO struct {
	Error   string `json:"error"`
	Codigo  string `json:"codigo"`
	Detalle any    `json:"detalle,omitempty"`
}

func escribirJSON(w http.ResponseWriter, estado int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(estado)
	json.NewEncoder(w).Encode(v)
}

func escribirError(w http.ResponseWriter, estado int, codigo, mensaje string, detalle any) {
	escribirJSON(w, estado, errorDTO{Error: mensaje, Codigo: codigo, Detalle: detalle})
}

func (s *servidor) errorInterno(w http.ResponseWriter, r *http.Request, err error) {
	s.Log.Error("error atendiendo petición", "ruta", r.URL.Path, "error", err)
	escribirError(w, http.StatusInternalServerError, "error_interno", "Ocurrió un error inesperado. Si se repite, revisá el archivo de registro.", nil)
}

func proveedorDe(w http.ResponseWriter, r *http.Request) (listas.Proveedor, bool) {
	p, err := listas.ProveedorDesdeTexto(r.PathValue("proveedor"))
	if err != nil {
		escribirError(w, http.StatusNotFound, "proveedor_desconocido", "Proveedor desconocido.", nil)
		return "", false
	}
	return p, true
}

// ---------- Sistema ----------

func (s *servidor) salud(w http.ResponseWriter, r *http.Request) {
	escribirJSON(w, http.StatusOK, map[string]string{"app": NombreApp, "version": s.Version, "instancia": s.Instancia})
}

func (s *servidor) sistema(w http.ResponseWriter, r *http.Request) {
	escribirJSON(w, http.StatusOK, map[string]string{"version": s.Version, "carpeta_datos": s.CarpetaDatos})
}

func (s *servidor) cerrar(w http.ResponseWriter, r *http.Request) {
	escribirJSON(w, http.StatusOK, map[string]bool{"ok": true})
	if s.AlCerrar != nil {
		go func() {
			time.Sleep(200 * time.Millisecond) // deja salir la respuesta
			s.AlCerrar()
		}()
	}
}

// ---------- Actualizaciones ----------

func (s *servidor) buscarActualizacion(w http.ResponseWriter, r *http.Request) {
	if s.Actualizador == nil {
		escribirJSON(w, http.StatusOK, actualizacionDTO{Actual: s.Version, Motivo: "Este programa no se puede actualizar solo."})
		return
	}
	e, err := s.Actualizador.Buscar(r.Context())
	if err != nil {
		s.errorActualizacion(w, r, err)
		return
	}
	escribirJSON(w, http.StatusOK, aActualizacionDTO(e))
}

// aplicarActualizacion descarga y verifica la versión nueva, hace un respaldo
// de los datos y le pide al programa que se reinicie con ella.
func (s *servidor) aplicarActualizacion(w http.ResponseWriter, r *http.Request) {
	if s.Actualizador == nil || s.AlActualizar == nil {
		escribirError(w, http.StatusConflict, "sin_actualizaciones", "Este programa no se puede actualizar solo.", nil)
		return
	}
	if !s.actualizando.CompareAndSwap(false, true) {
		escribirError(w, http.StatusConflict, "actualizando", "Ya se está actualizando.", nil)
		return
	}
	p, err := s.Actualizador.Preparar(r.Context())
	if err != nil {
		s.actualizando.Store(false)
		s.errorActualizacion(w, r, err)
		return
	}
	ruta, err := s.Almacen.RespaldoAhora(r.Context(), filepath.Join(s.CarpetaDatos, "respaldos"), time.Now())
	if err != nil {
		s.actualizando.Store(false)
		s.errorInterno(w, r, err)
		return
	}
	s.Log.Info("respaldo antes de actualizar", "archivo", ruta, "version_nueva", p.Version)
	escribirJSON(w, http.StatusAccepted, map[string]string{"version": p.Version})
	go func() {
		time.Sleep(200 * time.Millisecond) // deja salir la respuesta
		s.AlActualizar(p)
	}()
}

func (s *servidor) errorActualizacion(w http.ResponseWriter, r *http.Request, err error) {
	var eu *actualizacion.Error
	if !errors.As(err, &eu) {
		s.errorInterno(w, r, err)
		return
	}
	s.Log.Warn("actualización", "error", err)
	escribirError(w, http.StatusBadGateway, "actualizacion", eu.Mensaje+".", nil)
}

// ---------- Configuración ----------

func (s *servidor) verConfig(w http.ResponseWriter, r *http.Request) {
	c, err := s.Almacen.LeerConfig(r.Context())
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	escribirJSON(w, http.StatusOK, aConfigDTO(c))
}

func (s *servidor) guardarConfig(w http.ResponseWriter, r *http.Request) {
	var d configDTO
	if err := json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&d); err != nil {
		escribirError(w, http.StatusBadRequest, "datos_invalidos", "Datos inválidos.", nil)
		return
	}
	c := almacen.Config{MostrarCosto: d.MostrarCosto, Reglas: precios.Reglas{Redondeo: d.Redondeo}}
	for _, v := range d.Recargos {
		p, err := precios.PorcentajeDesdeTexto(jsonNumero(v))
		if err != nil {
			escribirError(w, http.StatusBadRequest, "datos_invalidos", "Porcentaje inválido.", nil)
			return
		}
		c.Reglas.Recargos = append(c.Reglas.Recargos, p)
	}
	if err := c.Reglas.Validar(); err != nil {
		escribirError(w, http.StatusBadRequest, "datos_invalidos", mayuscula(err.Error())+".", nil)
		return
	}
	if err := s.Almacen.GuardarConfig(r.Context(), c); err != nil {
		s.errorInterno(w, r, err)
		return
	}
	s.Log.Info("configuración guardada", "recargos", d.Recargos, "redondeo", d.Redondeo, "mostrar_costo", d.MostrarCosto)
	escribirJSON(w, http.StatusOK, aConfigDTO(c))
}

func jsonNumero(v float64) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func mayuscula(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// ---------- Listas ----------

func (s *servidor) verLista(w http.ResponseWriter, r *http.Request) {
	p, ok := proveedorDe(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	conf, err := s.Almacen.LeerConfig(ctx)
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	activa, err := s.Almacen.ImportacionActiva(ctx, p)
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	anterior, err := s.Almacen.ImportacionAnterior(ctx, p)
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	dto := listaDTO{
		Proveedor:    p,
		Nombre:       p.Nombre(),
		Importacion:  aImportacionDTO(activa),
		Anterior:     aImportacionDTO(anterior),
		Recargos:     aConfigDTO(conf).Recargos,
		MostrarCosto: conf.MostrarCosto,
		Productos:    []productoDTO{},
	}
	if activa != nil {
		prods, err := s.Almacen.Productos(ctx, activa.ID)
		if err != nil {
			s.errorInterno(w, r, err)
			return
		}
		dto.Productos = make([]productoDTO, 0, len(prods))
		for _, pr := range prods {
			dto.Productos = append(dto.Productos, aProductoDTO(pr, conf.Reglas, conf.MostrarCosto))
		}
	}
	escribirJSON(w, http.StatusOK, dto)
}

func (s *servidor) previsualizar(w http.ResponseWriter, r *http.Request) {
	p, ok := proveedorDe(w, r)
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, TamanoMaximoArchivo+1<<20)
	archivo, cabecera, err := r.FormFile("archivo")
	if err != nil {
		var demasiado *http.MaxBytesError
		if errors.As(err, &demasiado) {
			escribirError(w, http.StatusRequestEntityTooLarge, "archivo_grande", "El archivo es demasiado grande (máximo 25 MB).", nil)
			return
		}
		escribirError(w, http.StatusBadRequest, "sin_archivo", "No se recibió ningún archivo.", nil)
		return
	}
	defer archivo.Close()
	datos, err := io.ReadAll(io.LimitReader(archivo, TamanoMaximoArchivo+1))
	if err != nil {
		escribirError(w, http.StatusBadRequest, "sin_archivo", "No se pudo leer el archivo.", nil)
		return
	}
	if len(datos) > TamanoMaximoArchivo {
		escribirError(w, http.StatusRequestEntityTooLarge, "archivo_grande", "El archivo es demasiado grande (máximo 25 MB).", nil)
		return
	}
	nombre := path.Base(strings.ReplaceAll(cabecera.Filename, `\`, "/"))

	prev, err := s.Importacion.Previsualizar(r.Context(), p, nombre, datos)
	if err != nil {
		s.errorDeLectura(w, r, p, err)
		return
	}
	conf, err := s.Almacen.LeerConfig(r.Context())
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	escribirJSON(w, http.StatusOK, aPrevisualizacionDTO(prev, conf.MostrarCosto))
}

func (s *servidor) errorDeLectura(w http.ResponseWriter, r *http.Request, p listas.Proveedor, err error) {
	var distinto *listas.ErrProveedorDistinto
	switch {
	case errors.As(err, &distinto):
		escribirError(w, http.StatusConflict, "proveedor_distinto",
			"Este archivo parece ser una lista de "+distinto.Detectado.Nombre()+", no de "+p.Nombre()+".",
			map[string]string{"detectado": string(distinto.Detectado), "nombre": distinto.Detectado.Nombre()})
	case errors.Is(err, listas.ErrArchivoInvalido):
		escribirError(w, http.StatusUnprocessableEntity, "archivo_invalido",
			"El archivo no es un Excel válido. Tiene que ser un archivo .xlsx.", nil)
	case errors.Is(err, listas.ErrFormatoDesconocido):
		escribirError(w, http.StatusUnprocessableEntity, "formato_desconocido",
			"No se reconoce el formato de la lista. ¿Es la lista de "+p.Nombre()+"? Si el proveedor cambió el formato, hay que actualizar el programa.", nil)
	case errors.Is(err, listas.ErrSinProductos):
		escribirError(w, http.StatusUnprocessableEntity, "sin_productos",
			"No se encontraron productos con precio en la lista.", nil)
	default:
		s.errorInterno(w, r, err)
	}
}

func (s *servidor) confirmar(w http.ResponseWriter, r *http.Request) {
	p, ok := proveedorDe(w, r)
	if !ok {
		return
	}
	var cuerpo struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4<<10)).Decode(&cuerpo); err != nil || cuerpo.Token == "" {
		escribirError(w, http.StatusBadRequest, "datos_invalidos", "Datos inválidos.", nil)
		return
	}
	imp, err := s.Importacion.Confirmar(r.Context(), p, cuerpo.Token)
	if errors.Is(err, importacion.ErrPrevisualizacionVencida) {
		escribirError(w, http.StatusGone, "previsualizacion_vencida", "Pasó demasiado tiempo: volvé a elegir el archivo.", nil)
		return
	}
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	escribirJSON(w, http.StatusOK, aImportacionDTO(imp))
}

func (s *servidor) restaurarAnterior(w http.ResponseWriter, r *http.Request) {
	p, ok := proveedorDe(w, r)
	if !ok {
		return
	}
	imp, err := s.Almacen.RestaurarAnterior(r.Context(), p)
	if errors.Is(err, almacen.ErrSinAnterior) {
		escribirError(w, http.StatusConflict, "sin_anterior", "No hay una lista anterior para restaurar.", nil)
		return
	}
	if err != nil {
		s.errorInterno(w, r, err)
		return
	}
	s.Log.Info("lista anterior restaurada", "proveedor", p, "archivo", imp.Archivo)
	escribirJSON(w, http.StatusOK, aImportacionDTO(imp))
}

// ---------- Interfaz ----------

const paginaSinInterfaz = `<!doctype html><html lang="es"><meta charset="utf-8"><title>Cicles Merlone</title>
<body style="font-family:sans-serif;padding:2rem"><h1>Cicles Merlone</h1>
<p>La interfaz no está compilada. Usá <code>make build</code> (o <code>make dev</code> para desarrollar).</p></body></html>`

// interfaz sirve los archivos de la interfaz. Cualquier ruta desconocida
// devuelve index.html (la interfaz maneja sus propias pantallas).
func (s *servidor) interfaz() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			escribirError(w, http.StatusMethodNotAllowed, "metodo_no_permitido", "Método no permitido.", nil)
			return
		}
		if s.Interfaz == nil {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			io.WriteString(w, paginaSinInterfaz)
			return
		}
		nombre := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if nombre != "" && nombre != "index.html" {
			if info, err := fs.Stat(s.Interfaz, nombre); err == nil && !info.IsDir() {
				if strings.HasPrefix(nombre, "assets/") {
					// Los archivos de assets/ llevan un hash en el nombre: nunca cambian.
					w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
				}
				http.ServeFileFS(w, r, s.Interfaz, nombre)
				return
			}
		}
		indice, err := fs.ReadFile(s.Interfaz, "index.html")
		if err != nil {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			io.WriteString(w, paginaSinInterfaz)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		w.Write(indice)
	})
}
