package listas_test

import (
	"errors"
	"testing"
	"time"

	"github.com/Fedeu07/cicles-merlone/internal/listas"
	lt "github.com/Fedeu07/cicles-merlone/internal/listas/listastest"
)

func buscar(t *testing.T, l *listas.Lista, nombre string) listas.Producto {
	t.Helper()
	for _, p := range l.Productos {
		if p.Nombre == nombre {
			return p
		}
	}
	t.Fatalf("no se encontró el producto %q", nombre)
	return listas.Producto{}
}

func noExiste(t *testing.T, l *listas.Lista, nombre string) {
	t.Helper()
	for _, p := range l.Productos {
		if p.Nombre == nombre {
			t.Fatalf("%q no debería ser un producto", nombre)
		}
	}
}

func fecha(a int, m time.Month, d int) time.Time { return time.Date(a, m, d, 0, 0, 0, 0, time.UTC) }

// ---------- Clides ----------

func TestClidesEjemplo(t *testing.T) {
	l, err := listas.Leer(lt.EjemploClides(), "LISTA DISTRIBUIDORES CLIDES 05 DE OCTUBRE DE  2026.xlsx", listas.Clides)
	if err != nil {
		t.Fatal(err)
	}
	if l.Proveedor != listas.Clides {
		t.Errorf("proveedor = %q", l.Proveedor)
	}
	if l.Hoja != "LISTA GENERAL" {
		t.Errorf("hoja = %q; tiene que leer la primera hoja", l.Hoja)
	}
	if l.Fecha == nil || !l.Fecha.Equal(fecha(2026, time.October, 5)) {
		t.Errorf("fecha = %v; quiero 05/10/2026 (sale del nombre del archivo)", l.Fecha)
	}

	p := buscar(t, l, "Cuero 28mm")
	if p.Codigo != "101001" || p.CostoCentavos != 130000 || p.Estado != listas.Disponible {
		t.Errorf("Cuero 28mm mal leído: %+v", p)
	}
	if p.Rubro != "ACCESORIOS VARIOS" || p.Categoria != "ACCESORIOS PARA INFLADORES VARIOS" {
		t.Errorf("rubro/categoría mal asignados: %+v", p)
	}

	if p := buscar(t, l, "Cámara 20x1.75 válvula fina"); p.Estado != listas.SinStock {
		t.Errorf("tiene que quedar SIN STOCK: %+v", p)
	}
	if p := buscar(t, l, "Pastillas de freno a disco resina"); p.Rubro != "REPUESTOS" || p.Categoria != "FRENOS" {
		t.Errorf("el rubro con código de texto (200/400 MIL) no se aplicó: %+v", p)
	}

	noExiste(t, l, "PROXIMAMENTE")
	noExiste(t, l, "PROXIMAMANTE")
	noExiste(t, l, "-")
	noExiste(t, l, `"CONSULTAR ENVIOS "`)
	noExiste(t, l, "Casco urbano de prueba") // hoja NOVEDADES: se ignora

	r := l.Resumen
	if r.Productos != 12 || r.Disponibles != 11 || r.SinStock != 1 || r.SinPrecio != 0 {
		t.Errorf("resumen inesperado: %+v", r)
	}
	if r.Categorias != 4 {
		t.Errorf("categorías = %d; quiero 4", r.Categorias)
	}
	if r.FilasIgnoradas != 4 {
		t.Errorf("filas ignoradas = %d; quiero 4 (2 reservadas, '-', nota)", r.FilasIgnoradas)
	}
}

func TestClidesPrecioConDecimalesYVacio(t *testing.T) {
	datos := lt.DebeExcel(lt.ClidesConFilas(
		[]any{101000, "CATEGORIA"},
		[]any{101001, "Con decimales", 1300.55},
		[]any{101002, "Sin precio"},
		[]any{101003, "Precio cero", 0},
		[]any{101004, "Texto raro", "CONSULTAR"},
	))
	l, err := listas.Leer(datos, "clides.xlsx", listas.Clides)
	if err != nil {
		t.Fatal(err)
	}
	if p := buscar(t, l, "Con decimales"); p.CostoCentavos != 130055 {
		t.Errorf("costo = %d", p.CostoCentavos)
	}
	for _, n := range []string{"Sin precio", "Precio cero", "Texto raro"} {
		if p := buscar(t, l, n); p.Estado != listas.SinPrecio {
			t.Errorf("%s: estado = %s; quiero sin_precio", n, p.Estado)
		}
	}
}

func TestClidesColumnasCorridas(t *testing.T) {
	// Si el proveedor agrega una columna a la izquierda, se sigue encontrando "ORDEN".
	h := lt.ClidesConFilas()
	for i := range h.Filas {
		h.Filas[i] = append([]any{nil}, h.Filas[i]...)
	}
	h.Filas = append(h.Filas, []any{nil, 101000, "CAT"}, []any{nil, 101001, "Producto", 500})
	l, err := listas.Leer(lt.DebeExcel(h), "clides.xlsx", listas.Clides)
	if err != nil {
		t.Fatal(err)
	}
	if p := buscar(t, l, "Producto"); p.CostoCentavos != 50000 {
		t.Errorf("costo = %d", p.CostoCentavos)
	}
}

func TestClidesHojaPrincipalOculta(t *testing.T) {
	// Si la primera hoja está oculta se usa la primera visible.
	oculta := lt.Hoja{Nombre: "Vieja", Oculta: true, Filas: [][]any{{"basura"}}}
	l, err := listas.Leer(lt.DebeExcel(oculta, lt.ClidesConFilas([]any{101001, "Producto", 500})), "x.xlsx", listas.Clides)
	if err != nil {
		t.Fatal(err)
	}
	if l.Hoja != "LISTA GENERAL" {
		t.Errorf("hoja = %q", l.Hoja)
	}
}

// ---------- Daniel ----------

func TestDanielEjemplo(t *testing.T) {
	l, err := listas.Leer(lt.EjemploDaniel(), "DANIEL MOLINA 2026-11.xlsx", listas.Daniel)
	if err != nil {
		t.Fatal(err)
	}
	if l.Fecha == nil || !l.Fecha.Equal(fecha(2026, time.November, 23)) {
		t.Errorf("fecha = %v; quiero 23/11/2026 (sale del título)", l.Fecha)
	}
	if l.Hoja != "Lista" {
		t.Errorf("hoja = %q", l.Hoja)
	}

	p := buscar(t, l, "ACEITE DE CADENA POMO 100CC")
	if p.CostoCentavos != 179000 || p.Categoria != "ACEITES" || p.Estado != listas.Disponible || p.Codigo != "" {
		t.Errorf("mal leído: %+v", p)
	}
	if p := buscar(t, l, "CAMARA R29/190 VALVULA 48 LARGA"); p.Estado != listas.SinStock {
		t.Errorf("S/STOCK no reconocido: %+v", p)
	}

	// Filas sin precio que son productos (tienen números, muchas palabras o no tienen nada debajo).
	for _, n := range []string{
		"BIDON DE LIQUIDO X 3.8 GALON CON BOMBA",
		"CADENA PASO FINO TB50 (EN BOLSA)",
		"INFLADOR DE TALLER CON MANOMETRO - AUTO Y BICICLETA -",
	} {
		if p := buscar(t, l, n); p.Estado != listas.SinPrecio {
			t.Errorf("%q tendría que ser producto sin precio: %+v", n, p)
		}
	}
	// Filas sin precio que son categorías.
	for _, n := range []string{"ACEITES", "ASIENTOS", "CADENAS", "CÁMARAS", "INFLADORES DE TALLER"} {
		noExiste(t, l, n)
	}
	if p := buscar(t, l, "CADENA 8 VELOCIDADES EN CAJA"); p.Categoria != "CADENAS" {
		t.Errorf("categoría = %q", p.Categoria)
	}
	if p := buscar(t, l, "INFLADOR CON TANQUE LARGO"); p.Categoria != "INFLADORES DE TALLER" {
		t.Errorf("categoría = %q", p.Categoria)
	}

	r := l.Resumen
	if r.Productos != 12 || r.Disponibles != 8 || r.SinStock != 1 || r.SinPrecio != 3 || r.Categorias != 6 {
		t.Errorf("resumen inesperado: %+v", r)
	}
}

func TestDanielCategoriaSinProductosEsProductoSinPrecio(t *testing.T) {
	datos := lt.DebeExcel(lt.DanielConFilas("01/12/2026",
		[]any{"ACEITES"},
		[]any{"ACEITE A", 100},
		[]any{"BIDON GRANDE"}, // sin números, pocas palabras, pero le sigue otra categoría
		[]any{"ASIENTOS"},
		[]any{"ASIENTO A", 200},
		[]any{"ULTIMO SIN PRECIO"}, // al final de la lista
	))
	l, err := listas.Leer(datos, "daniel.xlsx", listas.Daniel)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"BIDON GRANDE", "ULTIMO SIN PRECIO"} {
		if p := buscar(t, l, n); p.Estado != listas.SinPrecio {
			t.Errorf("%q: %+v", n, p)
		}
	}
	if p := buscar(t, l, "BIDON GRANDE"); p.Categoria != "ACEITES" {
		t.Errorf("categoría = %q", p.Categoria)
	}
}

func TestDanielIgnoraEncabezadoRepetidoYPrecioSinNombre(t *testing.T) {
	datos := lt.DebeExcel(lt.DanielConFilas("01/12/2026",
		[]any{"ACEITES"},
		[]any{"ACEITE A", 100},
		[]any{"ARTICULO", "PRECIO"},
		[]any{nil, 999},
		[]any{"ACEITE B", 150},
	))
	l, err := listas.Leer(datos, "daniel.xlsx", listas.Daniel)
	if err != nil {
		t.Fatal(err)
	}
	if l.Resumen.Productos != 2 || l.Resumen.FilasIgnoradas != 1 {
		t.Errorf("resumen = %+v", l.Resumen)
	}
}

// ---------- Detección y errores ----------

func TestProveedorDistinto(t *testing.T) {
	_, err := listas.Leer(lt.EjemploDaniel(), "DANIEL MOLINA 2026-11.xlsx", listas.Clides)
	var e *listas.ErrProveedorDistinto
	if !errors.As(err, &e) {
		t.Fatalf("quiero ErrProveedorDistinto, obtuve %v", err)
	}
	if e.Detectado != listas.Daniel || e.Esperado != listas.Clides {
		t.Errorf("%+v", e)
	}
	if e.Error() != "este archivo parece ser una lista de Daniel, no de Clides" {
		t.Errorf("mensaje: %q", e.Error())
	}

	_, err = listas.Leer(lt.EjemploClides(), "lista.xlsx", listas.Daniel)
	if !errors.As(err, &e) || e.Detectado != listas.Clides {
		t.Fatalf("quiero ErrProveedorDistinto (Clides), obtuve %v", err)
	}
}

func TestDeteccionSinProveedorEsperado(t *testing.T) {
	l, err := listas.Leer(lt.EjemploClides(), "algo.xlsx", "")
	if err != nil || l.Proveedor != listas.Clides {
		t.Fatalf("%v %v", l, err)
	}
	l, err = listas.Leer(lt.EjemploDaniel(), "algo.xlsx", "")
	if err != nil || l.Proveedor != listas.Daniel {
		t.Fatalf("%v %v", l, err)
	}
}

func TestFormatoDesconocido(t *testing.T) {
	datos := lt.DebeExcel(lt.Hoja{Nombre: "Hoja1", Filas: [][]any{{"Nombre", "Valor"}, {"a", 1}}})
	if _, err := listas.Leer(datos, "otra.xlsx", listas.Clides); !errors.Is(err, listas.ErrFormatoDesconocido) {
		t.Fatalf("quiero ErrFormatoDesconocido, obtuve %v", err)
	}
}

func TestArchivoInvalido(t *testing.T) {
	for _, datos := range [][]byte{nil, []byte("no soy un excel"), []byte("PK\x03\x04basura")} {
		if _, err := listas.Leer(datos, "x.xlsx", listas.Clides); !errors.Is(err, listas.ErrArchivoInvalido) {
			t.Errorf("quiero ErrArchivoInvalido, obtuve %v", err)
		}
	}
}

func TestSinProductos(t *testing.T) {
	datos := lt.DebeExcel(lt.ClidesConFilas([]any{101000, "CATEGORIA"}, []any{101001, "Algo", "SIN STOCK"}))
	if _, err := listas.Leer(datos, "clides.xlsx", listas.Clides); !errors.Is(err, listas.ErrSinProductos) {
		t.Fatalf("quiero ErrSinProductos, obtuve %v", err)
	}
}

func TestProveedorDesdeTexto(t *testing.T) {
	if p, err := listas.ProveedorDesdeTexto("clides"); err != nil || p != listas.Clides {
		t.Error(p, err)
	}
	if _, err := listas.ProveedorDesdeTexto("CLIDES"); err == nil {
		t.Error("tiene que ser exacto")
	}
	if listas.Daniel.Nombre() != "Daniel" || listas.Clides.Nombre() != "Clides" {
		t.Error("nombres")
	}
}
