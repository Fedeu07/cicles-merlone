// Package listas lee las listas de precios (Excel) que mandan los proveedores.
//
// Cada proveedor arma su Excel de una forma distinta, por eso hay un lector por
// proveedor (clides.go, daniel.go). Las reglas de interpretación están
// documentadas en docs/formato-listas.md: si cambiás algo acá, actualizalo allá.
package listas

import (
	"errors"
	"fmt"
	"time"
)

// Proveedor identifica a quién pertenece una lista.
type Proveedor string

const (
	Clides Proveedor = "clides"
	Daniel Proveedor = "daniel"
)

// Proveedores en el orden en que se muestran en la interfaz.
var Proveedores = []Proveedor{Clides, Daniel}

// Nombre para mostrar.
func (p Proveedor) Nombre() string {
	switch p {
	case Clides:
		return "Clides"
	case Daniel:
		return "Daniel"
	}
	return string(p)
}

// ProveedorDesdeTexto valida un identificador de proveedor ("clides", "daniel").
func ProveedorDesdeTexto(s string) (Proveedor, error) {
	for _, p := range Proveedores {
		if string(p) == s {
			return p, nil
		}
	}
	return "", fmt.Errorf("proveedor desconocido: %q", s)
}

// Estado de un producto en la lista.
type Estado string

const (
	Disponible Estado = "disponible" // tiene precio
	SinStock   Estado = "sin_stock"  // el proveedor indica que no hay stock
	SinPrecio  Estado = "sin_precio" // el producto figura pero sin precio
)

// Producto es una fila de la lista con precio (o sin él, según Estado).
type Producto struct {
	Codigo        string // código del proveedor (Clides); vacío si no tiene
	Nombre        string
	Rubro         string // agrupación grande (Clides: "ACCESORIOS VARIOS")
	Categoria     string // agrupación inmediata ("ACEITES", "CÁMARAS ...")
	CostoCentavos int64  // solo válido si Estado == Disponible
	Estado        Estado
	Fila          int // fila del Excel (1 = primera), para poder rastrear errores
}

// Resumen cuenta lo que se leyó de una lista.
type Resumen struct {
	Productos      int `json:"productos"`
	Disponibles    int `json:"disponibles"`
	SinStock       int `json:"sin_stock"`
	SinPrecio      int `json:"sin_precio"`
	Categorias     int `json:"categorias"`
	FilasIgnoradas int `json:"filas_ignoradas"`
}

// Lista es el resultado de leer el Excel de un proveedor.
type Lista struct {
	Proveedor Proveedor
	Hoja      string     // nombre de la hoja que se leyó
	Fecha     *time.Time // fecha de la lista, si se pudo detectar
	Productos []Producto
	Resumen   Resumen
}

func (l *Lista) calcularResumen(categorias map[string]bool, ignoradas int) {
	r := Resumen{Productos: len(l.Productos), Categorias: len(categorias), FilasIgnoradas: ignoradas}
	for _, p := range l.Productos {
		switch p.Estado {
		case Disponible:
			r.Disponibles++
		case SinStock:
			r.SinStock++
		case SinPrecio:
			r.SinPrecio++
		}
	}
	l.Resumen = r
}

// Errores que la interfaz muestra de forma específica.
var (
	ErrFormatoDesconocido = errors.New("no se reconoce el formato del archivo")
	ErrArchivoInvalido    = errors.New("el archivo no es un Excel válido")
	ErrSinProductos       = errors.New("no se encontraron productos con precio en la lista")
)

// ErrProveedorDistinto se devuelve cuando se carga la lista de un proveedor en
// la pestaña de otro.
type ErrProveedorDistinto struct {
	Esperado  Proveedor
	Detectado Proveedor
}

func (e *ErrProveedorDistinto) Error() string {
	return fmt.Sprintf("este archivo parece ser una lista de %s, no de %s", e.Detectado.Nombre(), e.Esperado.Nombre())
}
