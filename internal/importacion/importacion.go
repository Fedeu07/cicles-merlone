// Package importacion coordina la carga de una lista nueva en dos pasos:
//
//  1. Previsualizar: se lee el Excel, se compara con la lista actual y se
//     devuelve un resumen (sin tocar los datos).
//  2. Confirmar: recién ahí se reemplaza la lista activa.
package importacion

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"sync"
	"time"

	"github.com/Fedeu07/cicles-merlone/internal/almacen"
	"github.com/Fedeu07/cicles-merlone/internal/listas"
)

// VencimientoPrevisualizacion es cuánto tiempo se puede confirmar una carga
// después de previsualizarla.
const VencimientoPrevisualizacion = 30 * time.Minute

// OriginalesConservados es cuántos Excel originales se guardan por proveedor.
const OriginalesConservados = 5

// ErrPrevisualizacionVencida se devuelve al confirmar una carga desconocida o vencida.
var ErrPrevisualizacionVencida = errors.New("la previsualización venció: volvé a elegir el archivo")

// Previsualizacion es lo que se muestra antes de confirmar la carga.
type Previsualizacion struct {
	Token        string
	Proveedor    listas.Proveedor
	Archivo      string
	Hoja         string
	FechaLista   *time.Time
	Resumen      listas.Resumen
	Diferencias  Diferencias
	Advertencias []string
	Actual       *almacen.Importacion // lista que se va a reemplazar (nil si no hay)
}

type pendiente struct {
	proveedor listas.Proveedor
	archivo   string
	datos     []byte
	lista     *listas.Lista
	creada    time.Time
}

// Servicio de importación.
type Servicio struct {
	almacen       *almacen.Almacen
	dirOriginales string
	log           *slog.Logger
	Reloj         func() time.Time

	mu         sync.Mutex
	pendientes map[string]*pendiente
}

// Nuevo crea el servicio. dirOriginales es donde se guarda una copia de cada
// Excel cargado.
func Nuevo(a *almacen.Almacen, dirOriginales string, log *slog.Logger) *Servicio {
	if log == nil {
		log = slog.Default()
	}
	return &Servicio{almacen: a, dirOriginales: dirOriginales, log: log, Reloj: time.Now, pendientes: map[string]*pendiente{}}
}

// Previsualizar lee el archivo y prepara la carga sin modificar nada.
func (s *Servicio) Previsualizar(ctx context.Context, p listas.Proveedor, archivo string, datos []byte) (*Previsualizacion, error) {
	lista, err := listas.Leer(datos, archivo, p)
	if err != nil {
		return nil, err
	}
	actual, err := s.almacen.ImportacionActiva(ctx, p)
	if err != nil {
		return nil, err
	}
	var anteriores []listas.Producto
	if actual != nil {
		if anteriores, err = s.almacen.Productos(ctx, actual.ID); err != nil {
			return nil, err
		}
	}
	dif := Comparar(anteriores, lista.Productos)

	token, err := nuevoToken()
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.limpiarVencidas()
	s.pendientes[token] = &pendiente{proveedor: p, archivo: archivo, datos: datos, lista: lista, creada: s.Reloj()}
	s.mu.Unlock()

	return &Previsualizacion{
		Token:        token,
		Proveedor:    p,
		Archivo:      archivo,
		Hoja:         lista.Hoja,
		FechaLista:   lista.Fecha,
		Resumen:      lista.Resumen,
		Diferencias:  dif,
		Advertencias: advertencias(actual, lista, dif),
		Actual:       actual,
	}, nil
}

func advertencias(actual *almacen.Importacion, l *listas.Lista, d Diferencias) []string {
	var out []string
	if actual == nil {
		return out
	}
	antes, ahora := actual.Resumen.Disponibles, l.Resumen.Disponibles
	if antes > 0 && ahora*10 < antes*7 {
		out = append(out, fmt.Sprintf(
			"La lista nueva tiene bastantes menos productos con precio que la actual (%d contra %d). Revisá que sea el archivo correcto.",
			ahora, antes))
	}
	if actual.FechaLista != nil && l.Fecha != nil && l.Fecha.Before(*actual.FechaLista) {
		out = append(out, fmt.Sprintf("La lista que estás cargando (%s) es más vieja que la actual (%s).",
			l.Fecha.Format("02/01/2006"), actual.FechaLista.Format("02/01/2006")))
	}
	if d.Nuevos == 0 && d.Eliminados == 0 && d.Subieron == 0 && d.Bajaron == 0 {
		out = append(out, "La lista es igual a la que ya está cargada: no cambia ningún precio.")
	}
	return out
}

// Confirmar reemplaza la lista activa por la previsualizada.
func (s *Servicio) Confirmar(ctx context.Context, p listas.Proveedor, token string) (*almacen.Importacion, error) {
	s.mu.Lock()
	s.limpiarVencidas()
	pend, ok := s.pendientes[token]
	if ok && pend.proveedor == p {
		delete(s.pendientes, token)
	}
	s.mu.Unlock()
	if !ok || pend.proveedor != p {
		return nil, ErrPrevisualizacionVencida
	}

	ahora := s.Reloj()
	imp, err := s.almacen.GuardarLista(ctx, pend.lista, pend.archivo, ahora)
	if err != nil {
		return nil, err
	}
	// Guardar el original es una ayuda (para revisar errores), no algo crítico.
	if err := s.guardarOriginal(p, pend.archivo, pend.datos, ahora); err != nil {
		s.log.Warn("no se pudo guardar la copia del Excel original", "error", err)
	}
	s.log.Info("lista cargada", "proveedor", p, "archivo", pend.archivo, "productos", imp.Resumen.Productos)
	return imp, nil
}

// limpiarVencidas borra las previsualizaciones viejas. Requiere s.mu tomado.
func (s *Servicio) limpiarVencidas() {
	ahora := s.Reloj()
	for t, p := range s.pendientes {
		if ahora.Sub(p.creada) > VencimientoPrevisualizacion {
			delete(s.pendientes, t)
		}
	}
}

var reNoSeguro = regexp.MustCompile(`[^\p{L}\p{N} ._()-]+`)

func (s *Servicio) guardarOriginal(p listas.Proveedor, archivo string, datos []byte, ahora time.Time) error {
	if s.dirOriginales == "" {
		return nil
	}
	dir := filepath.Join(s.dirOriginales, string(p))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	nombre := reNoSeguro.ReplaceAllString(filepath.Base(archivo), "_")
	ruta := filepath.Join(dir, ahora.Format("20060102-150405")+" "+nombre)
	if err := os.WriteFile(ruta, datos, 0o644); err != nil {
		return err
	}
	entradas, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	var nombres []string
	for _, e := range entradas {
		if !e.IsDir() {
			nombres = append(nombres, e.Name())
		}
	}
	sort.Strings(nombres)
	for len(nombres) > OriginalesConservados {
		if err := os.Remove(filepath.Join(dir, nombres[0])); err != nil {
			return err
		}
		nombres = nombres[1:]
	}
	return nil
}

func nuevoToken() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
