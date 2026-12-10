package almacen

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Fedeu07/cicles-merlone/internal/listas"
	"github.com/Fedeu07/cicles-merlone/internal/precios"
)

func abrirPrueba(t *testing.T) (*Almacen, string) {
	t.Helper()
	dir := t.TempDir()
	a, err := Abrir(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { a.Cerrar() })
	return a, dir
}

func listaDePrueba(p listas.Proveedor, nombres ...string) *listas.Lista {
	f := time.Date(2026, 10, 5, 0, 0, 0, 0, time.UTC)
	l := &listas.Lista{Proveedor: p, Hoja: "Hoja", Fecha: &f}
	for i, n := range nombres {
		l.Productos = append(l.Productos, listas.Producto{
			Codigo: "c" + n, Nombre: n, Rubro: "R", Categoria: "C",
			CostoCentavos: int64(1000 * (i + 1)), Estado: listas.Disponible, Fila: i + 10,
		})
	}
	l.Resumen = listas.Resumen{Productos: len(nombres), Disponibles: len(nombres)}
	return l
}

var ctx = context.Background()
var ahora = time.Date(2026, 12, 10, 15, 0, 0, 0, time.UTC)

func TestMigracionesIdempotentes(t *testing.T) {
	a, dir := abrirPrueba(t)
	v, err := a.VersionEsquema(ctx)
	if err != nil || v < 1 {
		t.Fatalf("versión %d, %v", v, err)
	}
	a.Cerrar()
	// Abrir de nuevo no tiene que volver a aplicar nada ni fallar.
	b, err := Abrir(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Cerrar()
	v2, _ := b.VersionEsquema(ctx)
	if v2 != v {
		t.Errorf("versión cambió: %d → %d", v, v2)
	}
}

func TestSinListaCargada(t *testing.T) {
	a, _ := abrirPrueba(t)
	imp, err := a.ImportacionActiva(ctx, listas.Clides)
	if err != nil || imp != nil {
		t.Fatalf("quiero nil, nil; obtuve %v, %v", imp, err)
	}
	ant, err := a.ImportacionAnterior(ctx, listas.Clides)
	if err != nil || ant != nil {
		t.Fatalf("quiero nil, nil; obtuve %v, %v", ant, err)
	}
}

func TestGuardarYLeerLista(t *testing.T) {
	a, _ := abrirPrueba(t)
	l := listaDePrueba(listas.Clides, "Cámara", "Cubierta")
	l.Productos = append(l.Productos, listas.Producto{Nombre: "Sin stock", Estado: listas.SinStock, CostoCentavos: 999, Fila: 99})

	imp, err := a.GuardarLista(ctx, l, "lista.xlsx", ahora)
	if err != nil {
		t.Fatal(err)
	}
	if !imp.Activa || imp.Archivo != "lista.xlsx" || imp.Hoja != "Hoja" || imp.Proveedor != listas.Clides {
		t.Errorf("importación: %+v", imp)
	}
	if imp.FechaLista == nil || imp.FechaLista.Format("2006-01-02") != "2026-10-05" {
		t.Errorf("fecha lista: %v", imp.FechaLista)
	}
	if !imp.ImportadaEn.Equal(ahora) {
		t.Errorf("importada en: %v", imp.ImportadaEn)
	}
	if imp.Resumen.Productos != 2 {
		t.Errorf("resumen: %+v", imp.Resumen)
	}

	prods, err := a.Productos(ctx, imp.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(prods) != 3 || prods[0].Nombre != "Cámara" || prods[1].Nombre != "Cubierta" {
		t.Fatalf("productos: %+v", prods)
	}
	if prods[0].CostoCentavos != 1000 || prods[0].Codigo != "cCámara" || prods[0].Fila != 10 || prods[0].Rubro != "R" || prods[0].Categoria != "C" {
		t.Errorf("producto mal guardado: %+v", prods[0])
	}
	if prods[2].Estado != listas.SinStock || prods[2].CostoCentavos != 0 {
		t.Errorf("un producto sin stock no guarda costo: %+v", prods[2])
	}

	// Los proveedores no se mezclan.
	otro, _ := a.ImportacionActiva(ctx, listas.Daniel)
	if otro != nil {
		t.Error("Daniel no tendría que tener lista")
	}
}

func TestReemplazoYRestaurarAnterior(t *testing.T) {
	a, _ := abrirPrueba(t)
	primera, _ := a.GuardarLista(ctx, listaDePrueba(listas.Clides, "A"), "1.xlsx", ahora)
	segunda, err := a.GuardarLista(ctx, listaDePrueba(listas.Clides, "B", "C"), "2.xlsx", ahora.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}

	activa, _ := a.ImportacionActiva(ctx, listas.Clides)
	if activa.ID != segunda.ID {
		t.Fatalf("la activa tendría que ser la segunda")
	}
	anterior, _ := a.ImportacionAnterior(ctx, listas.Clides)
	if anterior == nil || anterior.ID != primera.ID || anterior.Activa {
		t.Fatalf("anterior: %+v", anterior)
	}

	restaurada, err := a.RestaurarAnterior(ctx, listas.Clides)
	if err != nil {
		t.Fatal(err)
	}
	if restaurada.ID != primera.ID || !restaurada.Activa {
		t.Errorf("restaurada: %+v", restaurada)
	}
	activa, _ = a.ImportacionActiva(ctx, listas.Clides)
	if activa.ID != primera.ID {
		t.Errorf("no quedó activa la primera")
	}
	// La segunda se descartó (con sus productos).
	prods, _ := a.Productos(ctx, segunda.ID)
	if len(prods) != 0 {
		t.Errorf("los productos de la lista descartada tendrían que borrarse")
	}
	if _, err := a.RestaurarAnterior(ctx, listas.Clides); !errors.Is(err, ErrSinAnterior) {
		t.Errorf("quiero ErrSinAnterior, obtuve %v", err)
	}
}

func TestSeConservanSoloLasUltimas(t *testing.T) {
	a, _ := abrirPrueba(t)
	var ids []int64
	for i := 0; i < Conservar+3; i++ {
		imp, err := a.GuardarLista(ctx, listaDePrueba(listas.Daniel, "X"), "x.xlsx", ahora)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, imp.ID)
	}
	var total int
	a.db.QueryRow(`SELECT COUNT(*) FROM importaciones WHERE proveedor = 'daniel'`).Scan(&total)
	if total != Conservar {
		t.Errorf("hay %d importaciones; quiero %d", total, Conservar)
	}
	var productosHuerfanos int
	a.db.QueryRow(`SELECT COUNT(*) FROM productos WHERE importacion_id NOT IN (SELECT id FROM importaciones)`).Scan(&productosHuerfanos)
	if productosHuerfanos != 0 {
		t.Errorf("quedaron %d productos huérfanos", productosHuerfanos)
	}
	activa, _ := a.ImportacionActiva(ctx, listas.Daniel)
	if activa.ID != ids[len(ids)-1] {
		t.Error("la activa tiene que ser la última")
	}
}

func TestGuardarListaFallidaNoCambiaLaActiva(t *testing.T) {
	a, _ := abrirPrueba(t)
	buena, _ := a.GuardarLista(ctx, listaDePrueba(listas.Clides, "A"), "1.xlsx", ahora)

	mala := listaDePrueba(listas.Clides, "B")
	mala.Productos[0].Estado = "inventado" // viola la restricción CHECK
	if _, err := a.GuardarLista(ctx, mala, "2.xlsx", ahora); err == nil {
		t.Fatal("tendría que fallar")
	}
	activa, _ := a.ImportacionActiva(ctx, listas.Clides)
	if activa.ID != buena.ID {
		t.Error("una carga fallida no puede cambiar la lista activa")
	}
}

func TestConfiguracion(t *testing.T) {
	a, _ := abrirPrueba(t)
	c, err := a.LeerConfig(ctx)
	if err != nil {
		t.Fatal(err)
	}
	def := ConfigPorDefecto()
	if c.MostrarCosto != def.MostrarCosto || c.Reglas.Redondeo != 100 || len(c.Reglas.Recargos) != 2 ||
		c.Reglas.Recargos[0] != 4000 || c.Reglas.Recargos[1] != 5000 {
		t.Fatalf("valores por defecto: %+v", c)
	}

	nueva := Config{Reglas: precios.Reglas{Recargos: []precios.Porcentaje{4250, 6000}, Redondeo: 50}, MostrarCosto: true}
	if err := a.GuardarConfig(ctx, nueva); err != nil {
		t.Fatal(err)
	}
	c, _ = a.LeerConfig(ctx)
	if !c.MostrarCosto || c.Reglas.Redondeo != 50 || c.Reglas.Recargos[0] != 4250 || c.Reglas.Recargos[1] != 6000 {
		t.Errorf("no se guardó: %+v", c)
	}

	invalida := Config{Reglas: precios.Reglas{Recargos: []precios.Porcentaje{4000}, Redondeo: 7}}
	if err := a.GuardarConfig(ctx, invalida); err == nil {
		t.Error("tendría que rechazar un redondeo inválido")
	}
	c, _ = a.LeerConfig(ctx)
	if c.Reglas.Redondeo != 50 {
		t.Error("una configuración inválida no se puede guardar")
	}
}

func TestRespaldoPeriodico(t *testing.T) {
	a, dir := abrirPrueba(t)
	a.GuardarLista(ctx, listaDePrueba(listas.Clides, "A"), "1.xlsx", ahora)
	resp := filepath.Join(dir, "respaldos")
	t0 := time.Now()

	ruta, err := a.RespaldoPeriodico(ctx, resp, t0)
	if err != nil || ruta == "" {
		t.Fatalf("primer respaldo: %q, %v", ruta, err)
	}
	// El respaldo es una base válida con los datos: se puede restaurar
	// copiándola como base principal de otra carpeta.
	datos, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	otraCarpeta := t.TempDir()
	if err := os.WriteFile(filepath.Join(otraCarpeta, NombreArchivo), datos, 0o644); err != nil {
		t.Fatal(err)
	}
	copia, err := Abrir(ctx, otraCarpeta)
	if err != nil {
		t.Fatal(err)
	}
	if imp, _ := copia.ImportacionActiva(ctx, listas.Clides); imp == nil || imp.Archivo != "1.xlsx" {
		t.Errorf("el respaldo no tiene los datos: %+v", imp)
	}
	copia.Cerrar()

	// Al rato no se repite.
	if ruta, _ := a.RespaldoPeriodico(ctx, resp, t0.Add(time.Hour)); ruta != "" {
		t.Error("no tendría que respaldar de nuevo tan pronto")
	}
	// Pasado el intervalo, sí. Y se conservan solo los últimos.
	for i := 1; i <= RespaldosConservados+2; i++ {
		if _, err := a.RespaldoPeriodico(ctx, resp, t0.Add(time.Duration(i)*(IntervaloRespaldo+time.Hour))); err != nil {
			t.Fatal(err)
		}
	}
	lista, _ := listarRespaldos(resp)
	if len(lista) != RespaldosConservados {
		t.Errorf("hay %d respaldos; quiero %d", len(lista), RespaldosConservados)
	}
}

func TestRespaldoAhora(t *testing.T) {
	a, dir := abrirPrueba(t)
	resp := filepath.Join(dir, "respaldos")
	t0 := time.Now()
	if ruta, err := a.RespaldoPeriodico(ctx, resp, t0); err != nil || ruta == "" {
		t.Fatalf("respaldo periódico: %q, %v", ruta, err)
	}
	// Aunque el último sea reciente, se hace igual (antes de actualizar el programa).
	ruta, err := a.RespaldoAhora(ctx, resp, t0.Add(time.Minute))
	if err != nil || ruta == "" {
		t.Fatalf("respaldo inmediato: %q, %v", ruta, err)
	}
	// Dos veces en el mismo segundo no falla: devuelve el que ya está.
	if otra, err := a.RespaldoAhora(ctx, resp, t0.Add(time.Minute)); err != nil || otra != ruta {
		t.Errorf("repetido: %q, %v", otra, err)
	}
	if lista, _ := listarRespaldos(resp); len(lista) != 2 {
		t.Errorf("hay %d respaldos; quiero 2", len(lista))
	}
}
