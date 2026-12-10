package importacion

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Fedeu07/cicles-merlone/internal/almacen"
	"github.com/Fedeu07/cicles-merlone/internal/listas"
	lt "github.com/Fedeu07/cicles-merlone/internal/listas/listastest"
)

var ctx = context.Background()

func nuevoServicio(t *testing.T) (*Servicio, *almacen.Almacen, string) {
	t.Helper()
	dir := t.TempDir()
	a, err := almacen.Abrir(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { a.Cerrar() })
	s := Nuevo(a, filepath.Join(dir, "originales"), nil)
	return s, a, dir
}

func prod(nombre string, costo int64, estado listas.Estado) listas.Producto {
	return listas.Producto{Nombre: nombre, CostoCentavos: costo, Estado: estado}
}

func TestCompararSinAnterior(t *testing.T) {
	d := Comparar(nil, []listas.Producto{prod("A", 100, listas.Disponible)})
	if d.HayAnterior || d.Nuevos != 0 {
		t.Errorf("sin lista anterior no hay comparación: %+v", d)
	}
}

func TestComparar(t *testing.T) {
	anterior := []listas.Producto{
		prod("Cámara 29", 1000, listas.Disponible),
		prod("Cubierta", 2000, listas.Disponible),
		prod("Asiento", 3000, listas.Disponible),
		prod("Pedal", 500, listas.Disponible),
		prod("Sin stock antes", 0, listas.SinStock),
		prod("Se va", 100, listas.Disponible),
	}
	nueva := []listas.Producto{
		prod("CAMARA  29", 1200, listas.Disponible), // mismo producto (acentos/mayúsculas/espacios), subió
		prod("Cubierta", 1800, listas.Disponible),   // bajó
		prod("Asiento", 3000, listas.Disponible),    // igual
		prod("Pedal", 0, listas.SinStock),           // pasó a sin stock: no cuenta como subió/bajó
		prod("Sin stock antes", 900, listas.Disponible),
		prod("Nuevo", 700, listas.Disponible),
		prod("Nuevo", 800, listas.Disponible), // repetido en la lista: se cuenta una vez
	}
	d := Comparar(anterior, nueva)
	if !d.HayAnterior || d.Nuevos != 1 || d.Eliminados != 1 || d.Subieron != 1 || d.Bajaron != 1 || d.SinCambios != 3 {
		t.Fatalf("diferencias: %+v", d)
	}
	if d.EjSubieron[0].Nombre != "CAMARA  29" || d.EjSubieron[0].CostoAnterior != 1000 || d.EjSubieron[0].CostoNuevo != 1200 {
		t.Errorf("subió: %+v", d.EjSubieron)
	}
	if d.EjBajaron[0].Nombre != "Cubierta" || d.EjEliminados[0].Nombre != "Se va" || d.EjNuevos[0].Nombre != "Nuevo" {
		t.Errorf("ejemplos: %+v", d)
	}
}

func TestCompararLimitaEjemplos(t *testing.T) {
	var nueva []listas.Producto
	for i := 0; i < MaxEjemplos+50; i++ {
		nueva = append(nueva, prod(strings.Repeat("x", i+1), 100, listas.Disponible))
	}
	d := Comparar([]listas.Producto{prod("viejo", 1, listas.Disponible)}, nueva)
	if d.Nuevos != MaxEjemplos+50 || len(d.EjNuevos) != MaxEjemplos {
		t.Errorf("nuevos %d, ejemplos %d", d.Nuevos, len(d.EjNuevos))
	}
}

func TestPrevisualizarNoModificaNada(t *testing.T) {
	s, a, _ := nuevoServicio(t)
	prev, err := s.Previsualizar(ctx, listas.Clides, "LISTA CLIDES 05 DE OCTUBRE DE 2026.xlsx", lt.EjemploClides())
	if err != nil {
		t.Fatal(err)
	}
	if prev.Token == "" || prev.Resumen.Productos != 12 || prev.Hoja != "LISTA GENERAL" || prev.Actual != nil {
		t.Errorf("previsualización: %+v", prev)
	}
	if prev.FechaLista == nil || prev.FechaLista.Day() != 5 {
		t.Errorf("fecha: %v", prev.FechaLista)
	}
	if len(prev.Advertencias) != 0 {
		t.Errorf("primera carga sin advertencias: %v", prev.Advertencias)
	}
	if imp, _ := a.ImportacionActiva(ctx, listas.Clides); imp != nil {
		t.Fatal("previsualizar no puede cargar la lista")
	}
}

func TestConfirmarYSegundaCarga(t *testing.T) {
	s, a, dir := nuevoServicio(t)
	prev, _ := s.Previsualizar(ctx, listas.Clides, "LISTA CLIDES 05 DE OCTUBRE DE 2026.xlsx", lt.EjemploClides())
	imp, err := s.Confirmar(ctx, listas.Clides, prev.Token)
	if err != nil {
		t.Fatal(err)
	}
	if !imp.Activa || imp.Resumen.Productos != 12 {
		t.Errorf("importación: %+v", imp)
	}
	// El token no se puede usar dos veces.
	if _, err := s.Confirmar(ctx, listas.Clides, prev.Token); !errors.Is(err, ErrPrevisualizacionVencida) {
		t.Errorf("quiero ErrPrevisualizacionVencida, obtuve %v", err)
	}
	// Se guardó una copia del original.
	originales, _ := os.ReadDir(filepath.Join(dir, "originales", "clides"))
	if len(originales) != 1 || !strings.HasSuffix(originales[0].Name(), "LISTA CLIDES 05 DE OCTUBRE DE 2026.xlsx") {
		t.Errorf("originales: %v", originales)
	}

	// Segunda carga: se informan los cambios.
	prev2, err := s.Previsualizar(ctx, listas.Clides, "LISTA CLIDES 02 DE NOVIEMBRE DE 2026.xlsx", lt.EjemploClidesNueva())
	if err != nil {
		t.Fatal(err)
	}
	d := prev2.Diferencias
	if d.Nuevos != 1 || d.Eliminados != 1 || d.Subieron != 4 || d.Bajaron != 1 {
		t.Errorf("diferencias: %+v", d)
	}
	if prev2.Actual == nil || prev2.Actual.ID != imp.ID {
		t.Errorf("tiene que informar la lista actual")
	}
	if _, err := s.Confirmar(ctx, listas.Clides, prev2.Token); err != nil {
		t.Fatal(err)
	}
	activa, _ := a.ImportacionActiva(ctx, listas.Clides)
	if activa.FechaLista.Month() != time.November {
		t.Errorf("no quedó activa la nueva: %+v", activa)
	}
}

func TestConfirmarConOtroProveedorFalla(t *testing.T) {
	s, _, _ := nuevoServicio(t)
	prev, _ := s.Previsualizar(ctx, listas.Clides, "clides.xlsx", lt.EjemploClides())
	if _, err := s.Confirmar(ctx, listas.Daniel, prev.Token); !errors.Is(err, ErrPrevisualizacionVencida) {
		t.Errorf("quiero error, obtuve %v", err)
	}
	// Y el token sigue sirviendo para el proveedor correcto.
	if _, err := s.Confirmar(ctx, listas.Clides, prev.Token); err != nil {
		t.Errorf("el token tendría que seguir válido: %v", err)
	}
}

func TestPrevisualizacionVence(t *testing.T) {
	s, _, _ := nuevoServicio(t)
	ahora := time.Date(2026, 12, 10, 10, 0, 0, 0, time.UTC)
	s.Reloj = func() time.Time { return ahora }
	prev, _ := s.Previsualizar(ctx, listas.Daniel, "daniel.xlsx", lt.EjemploDaniel())
	ahora = ahora.Add(VencimientoPrevisualizacion + time.Minute)
	if _, err := s.Confirmar(ctx, listas.Daniel, prev.Token); !errors.Is(err, ErrPrevisualizacionVencida) {
		t.Errorf("quiero ErrPrevisualizacionVencida, obtuve %v", err)
	}
}

func TestAdvertencias(t *testing.T) {
	s, _, _ := nuevoServicio(t)
	prev, _ := s.Previsualizar(ctx, listas.Clides, "LISTA CLIDES 02 DE NOVIEMBRE DE 2026.xlsx", lt.EjemploClidesNueva())
	s.Confirmar(ctx, listas.Clides, prev.Token)

	// Lista más vieja que la actual.
	prev, _ = s.Previsualizar(ctx, listas.Clides, "LISTA CLIDES 05 DE OCTUBRE DE 2026.xlsx", lt.EjemploClides())
	if !contiene(prev.Advertencias, "más vieja") {
		t.Errorf("falta advertencia de lista vieja: %v", prev.Advertencias)
	}

	// Misma lista: no cambia nada.
	prev, _ = s.Previsualizar(ctx, listas.Clides, "LISTA CLIDES 02 DE NOVIEMBRE DE 2026.xlsx", lt.EjemploClidesNueva())
	if !contiene(prev.Advertencias, "igual") {
		t.Errorf("falta advertencia de lista igual: %v", prev.Advertencias)
	}

	// Muchos menos productos.
	chica := lt.DebeExcel(lt.ClidesConFilas([]any{101000, "CAT"}, []any{101001, "Único", 100}))
	prev, _ = s.Previsualizar(ctx, listas.Clides, "clides.xlsx", chica)
	if !contiene(prev.Advertencias, "menos productos") {
		t.Errorf("falta advertencia de pocos productos: %v", prev.Advertencias)
	}
}

func TestPrevisualizarErrores(t *testing.T) {
	s, _, _ := nuevoServicio(t)
	_, err := s.Previsualizar(ctx, listas.Clides, "daniel.xlsx", lt.EjemploDaniel())
	var distinto *listas.ErrProveedorDistinto
	if !errors.As(err, &distinto) {
		t.Errorf("quiero ErrProveedorDistinto, obtuve %v", err)
	}
	if _, err := s.Previsualizar(ctx, listas.Clides, "x.xlsx", []byte("basura")); !errors.Is(err, listas.ErrArchivoInvalido) {
		t.Errorf("quiero ErrArchivoInvalido, obtuve %v", err)
	}
}

func TestSeConservanPocosOriginales(t *testing.T) {
	s, _, dir := nuevoServicio(t)
	ahora := time.Date(2026, 12, 10, 10, 0, 0, 0, time.UTC)
	s.Reloj = func() time.Time { return ahora }
	for i := 0; i < OriginalesConservados+2; i++ {
		ahora = ahora.Add(time.Minute)
		prev, err := s.Previsualizar(ctx, listas.Daniel, "daniel/../raro:nombre.xlsx", lt.EjemploDaniel())
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.Confirmar(ctx, listas.Daniel, prev.Token); err != nil {
			t.Fatal(err)
		}
	}
	originales, _ := os.ReadDir(filepath.Join(dir, "originales", "daniel"))
	if len(originales) != OriginalesConservados {
		t.Errorf("hay %d originales; quiero %d", len(originales), OriginalesConservados)
	}
	for _, o := range originales {
		if strings.ContainsAny(o.Name(), ":/\\") {
			t.Errorf("nombre inseguro: %q", o.Name())
		}
	}
}

func contiene(textos []string, parte string) bool {
	for _, t := range textos {
		if strings.Contains(t, parte) {
			return true
		}
	}
	return false
}
