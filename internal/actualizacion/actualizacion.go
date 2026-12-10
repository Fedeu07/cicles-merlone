// Package actualizacion busca versiones nuevas del programa en GitHub, las
// descarga verificando su SHA-256 y reemplaza el programa en uso. Si la versión
// nueva no arranca, vuelve sola a la anterior.
//
// El circuito completo está explicado en docs/instalacion-y-actualizaciones.md.
package actualizacion

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// Opciones para crear un Actualizador.
type Opciones struct {
	Actual     string       // versión en uso (version.Version)
	Fuente     string       // API del repositorio; "" = FuentePorDefecto
	Ejecutable string       // ruta del programa en uso
	Cliente    *http.Client // nil = uno con tiempos límite razonables
	SO, Arq    string       // "" = los de este programa (runtime.GOOS / GOARCH)
	Log        *slog.Logger
}

// Actualizador busca, descarga e instala versiones nuevas.
type Actualizador struct {
	actual     string
	fuente     string
	ejecutable string
	cliente    *http.Client
	archivo    string // nombre del programa para este sistema en la publicación
	log        *slog.Logger
}

// Nuevo crea un Actualizador.
func Nuevo(o Opciones) *Actualizador {
	a := &Actualizador{
		actual:     o.Actual,
		fuente:     o.Fuente,
		ejecutable: o.Ejecutable,
		cliente:    o.Cliente,
		log:        o.Log,
	}
	if a.fuente == "" {
		a.fuente = FuentePorDefecto
	}
	if a.cliente == nil {
		a.cliente = &http.Client{Timeout: 10 * time.Minute} // el programa se baja por WiFi
	}
	if a.log == nil {
		a.log = slog.Default()
	}
	so, arq := o.SO, o.Arq
	if so == "" {
		so = runtime.GOOS
	}
	if arq == "" {
		arq = runtime.GOARCH
	}
	a.archivo = NombreArchivo(so, arq)
	return a
}

// Estado es el resultado de buscar actualizaciones.
type Estado struct {
	Actual          string
	Ultima          string // "" si no se consultó
	Notas           string
	PublicadaEn     time.Time
	HayNueva        bool
	PuedeActualizar bool
	Motivo          string // por qué no se puede actualizar (si no se puede)
}

// MotivoDesarrollo se muestra cuando el programa no es una versión publicada.
const MotivoDesarrollo = "Esta es una versión de desarrollo: solo se actualizan las versiones publicadas."

// Buscar consulta la última versión publicada y la compara con la actual.
func (a *Actualizador) Buscar(ctx context.Context) (Estado, error) {
	e, _, err := a.buscar(ctx)
	return e, err
}

func (a *Actualizador) buscar(ctx context.Context) (Estado, *Publicacion, error) {
	e := Estado{Actual: a.actual}
	actual, ok := ParsearVersion(a.actual)
	if !ok {
		e.Motivo = MotivoDesarrollo
		return e, nil, nil
	}
	p, err := a.ultimaPublicacion(ctx)
	if err != nil {
		return e, nil, err
	}
	e.Ultima = p.Version.String()
	e.Notas = p.Notas
	e.PublicadaEn = p.PublicadaEn
	e.HayNueva = p.Version.Comparar(actual) > 0
	switch {
	case !e.HayNueva:
	case p.Archivos[a.archivo] == "" || p.Archivos[ArchivoSumas] == "":
		e.Motivo = "La versión nueva no trae el programa para esta computadora."
	default:
		e.PuedeActualizar = true
	}
	return e, p, nil
}

// Preparada es una versión nueva ya descargada y verificada, lista para instalar.
type Preparada struct {
	Version string // por ejemplo "v1.0.1"
	ruta    string // el programa nuevo, al lado del actual
}

// Rutas de los archivos que se usan al actualizar (al lado del programa).
func (a *Actualizador) ruta(sufijo string) string {
	ext := filepath.Ext(a.ejecutable)
	return strings.TrimSuffix(a.ejecutable, ext) + "." + sufijo + ext
}

// Preparar descarga la última versión al lado del programa y verifica su
// SHA-256. No cambia nada del programa en uso: si falla, todo sigue igual.
func (a *Actualizador) Preparar(ctx context.Context) (*Preparada, error) {
	e, p, err := a.buscar(ctx)
	switch {
	case err != nil:
		return nil, err
	case e.Motivo != "":
		return nil, errorUsuario(nil, "%s", strings.TrimSuffix(e.Motivo, "."))
	case !e.HayNueva:
		return nil, errorUsuario(nil, "Ya tenés la última versión")
	}

	// Restos de una actualización anterior.
	for _, viejo := range []string{a.ruta("anterior"), a.ruta("fallida")} {
		if err := quitar(viejo); err != nil {
			return nil, errorUsuario(err, "No se pudo preparar la carpeta del programa")
		}
	}

	var sumas bytes.Buffer
	if err := a.descargar(ctx, p.Archivos[ArchivoSumas], &sumas, 64<<10); err != nil {
		return nil, errorUsuario(err, "No se pudo descargar la versión nueva. Revisá la conexión a internet")
	}
	esperada, err := leerSumas(&sumas, a.archivo)
	if err != nil {
		return nil, errorUsuario(err, "La publicación no trae la verificación del programa")
	}

	nuevo := a.ruta("nuevo")
	f, err := os.OpenFile(nuevo, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return nil, errorUsuario(err, "No se pudo guardar la versión nueva")
	}
	h := sha256.New()
	err = a.descargar(ctx, p.Archivos[a.archivo], io.MultiWriter(f, h), TamanoMaximoPrograma)
	if errCerrar := f.Close(); err == nil {
		err = errCerrar
	}
	if err != nil {
		os.Remove(nuevo)
		return nil, errorUsuario(err, "No se pudo descargar la versión nueva. Revisá la conexión a internet")
	}
	if !bytes.Equal(h.Sum(nil), esperada) {
		os.Remove(nuevo)
		return nil, errorUsuario(nil, "La descarga llegó dañada (no coincide la verificación). Probá de nuevo")
	}
	a.log.Info("versión nueva descargada y verificada", "version", p.Version.String(), "archivo", nuevo)
	return &Preparada{Version: p.Version.String(), ruta: nuevo}, nil
}

// Reinicio dice cómo arrancar el programa después de reemplazarlo.
type Reinicio struct {
	Argumentos []string      // argumentos para el programa
	URLSalud   string        // por ejemplo http://127.0.0.1:8423/api/salud
	Espera     time.Duration // cuánto esperar a que responda; 0 = 2 minutos
}

// ErrRevertida indica que la versión nueva no arrancó y se volvió a la anterior
// (que quedó funcionando).
var ErrRevertida = errors.New("la versión nueva no arrancó: se volvió a la anterior")

// Instalar reemplaza el programa por la versión preparada y la arranca. Hay
// que llamarlo con el servidor y la base de datos ya cerrados.
//
// Si la versión nueva no responde a tiempo, la detiene, vuelve a poner la
// anterior, la arranca y devuelve un error que envuelve ErrRevertida. Solo si
// tampoco puede arrancar la anterior devuelve otro error.
func (a *Actualizador) Instalar(ctx context.Context, p *Preparada, r Reinicio) error {
	if r.Espera == 0 {
		r.Espera = 2 * time.Minute
	}
	anterior := a.ruta("anterior")
	if err := renombrar(a.ejecutable, anterior); err != nil {
		return a.arrancarActual(ctx, r, fmt.Errorf("apartando la versión actual: %w", err))
	}
	if err := renombrar(p.ruta, a.ejecutable); err != nil {
		return a.revertir(ctx, r, nil, fmt.Errorf("poniendo la versión nueva: %w", err))
	}
	proc, err := iniciar(a.ejecutable, r.Argumentos)
	if err != nil {
		return a.revertir(ctx, r, nil, fmt.Errorf("arrancando la versión nueva: %w", err))
	}
	if err := esperarSalud(ctx, r.URLSalud, p.Version, proc, r.Espera); err != nil {
		return a.revertir(ctx, r, proc, err)
	}
	a.log.Info("versión nueva funcionando", "version", p.Version)
	return nil
}

// revertir detiene la versión nueva (si arrancó), vuelve a poner la anterior y
// la arranca.
func (a *Actualizador) revertir(ctx context.Context, r Reinicio, nueva *proceso, causa error) error {
	a.log.Error("la actualización falló: se vuelve a la versión anterior", "error", causa)
	if nueva != nil {
		nueva.detener()
	}
	anterior := a.ruta("anterior")
	if _, err := os.Stat(anterior); err == nil {
		fallida := a.ruta("fallida")
		if _, err := os.Stat(a.ejecutable); err == nil {
			if err := renombrar(a.ejecutable, fallida); err != nil {
				return fmt.Errorf("%w; además no se pudo apartar la versión nueva: %v", causa, err)
			}
		}
		if err := renombrar(anterior, a.ejecutable); err != nil {
			return fmt.Errorf("%w; además no se pudo volver a la versión anterior: %v", causa, err)
		}
	}
	return a.arrancarActual(ctx, r, causa)
}

// arrancarActual vuelve a arrancar el programa que está en a.ejecutable (la
// versión de siempre) y devuelve causa envuelta en ErrRevertida.
func (a *Actualizador) arrancarActual(ctx context.Context, r Reinicio, causa error) error {
	proc, err := iniciar(a.ejecutable, r.Argumentos)
	if err == nil {
		err = esperarSalud(ctx, r.URLSalud, "", proc, r.Espera)
	}
	if err != nil {
		return fmt.Errorf("%w; además no se pudo volver a arrancar el programa: %v", causa, err)
	}
	return fmt.Errorf("%w (%v)", ErrRevertida, causa)
}

// esperarSalud espera a que el programa responda en url con la versión
// indicada ("" = cualquiera). Falla si el proceso termina antes o si se acaba
// el tiempo.
func esperarSalud(ctx context.Context, url, version string, proc *proceso, espera time.Duration) error {
	ctx, cancelar := context.WithTimeout(ctx, espera)
	defer cancelar()
	cliente := http.Client{Timeout: 2 * time.Second}
	tic := time.NewTicker(250 * time.Millisecond)
	defer tic.Stop()
	for {
		select {
		case <-proc.termino:
			return fmt.Errorf("el programa se cerró al arrancar: %v", proc.err)
		case <-ctx.Done():
			return errors.New("el programa no respondió a tiempo")
		case <-tic.C:
		}
		resp, err := cliente.Get(url)
		if err != nil {
			continue
		}
		var s struct {
			Version string `json:"version"`
		}
		err = json.NewDecoder(io.LimitReader(resp.Body, 4<<10)).Decode(&s)
		resp.Body.Close()
		if err == nil && (version == "" || mismaVersion(s.Version, version)) {
			return nil
		}
	}
}

func mismaVersion(a, b string) bool {
	va, okA := ParsearVersion(a)
	vb, okB := ParsearVersion(b)
	if okA && okB {
		return va == vb
	}
	return a == b
}

// renombrar reintenta un rato: en Windows el antivirus o el proceso que
// recién terminó pueden tener el archivo tomado unos segundos.
func renombrar(origen, destino string) error {
	var err error
	for i := 0; i < 40; i++ {
		if err = os.Rename(origen, destino); err == nil {
			return nil
		}
		time.Sleep(250 * time.Millisecond)
	}
	return err
}

// quitar borra un archivo si existe (con reintentos, como renombrar).
func quitar(ruta string) error {
	var err error
	for i := 0; i < 20; i++ {
		if err = os.Remove(ruta); err == nil || errors.Is(err, os.ErrNotExist) {
			return nil
		}
		time.Sleep(250 * time.Millisecond)
	}
	return err
}
