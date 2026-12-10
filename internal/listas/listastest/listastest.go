// Package listastest arma archivos Excel con el mismo formato que las listas
// reales de los proveedores, pero con datos inventados.
//
// Se usa en las pruebas y para generar los ejemplos de testdata/listas (que sí
// se suben al repositorio, a diferencia de las listas reales).
package listastest

import (
	"bytes"
	"fmt"

	"github.com/xuri/excelize/v2"
)

// Hoja de un libro de Excel. Cada fila es una lista de valores por columna
// empezando en la A (nil = celda vacía).
type Hoja struct {
	Nombre string
	Oculta bool
	Filas  [][]any
}

// Excel arma un archivo .xlsx con las hojas indicadas.
func Excel(hojas ...Hoja) ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()
	for i, h := range hojas {
		if i == 0 {
			if err := f.SetSheetName("Sheet1", h.Nombre); err != nil {
				return nil, err
			}
		} else if _, err := f.NewSheet(h.Nombre); err != nil {
			return nil, err
		}
		for r, fila := range h.Filas {
			for c, v := range fila {
				if v == nil {
					continue
				}
				celda, err := excelize.CoordinatesToCellName(c+1, r+1)
				if err != nil {
					return nil, err
				}
				if err := f.SetCellValue(h.Nombre, celda, v); err != nil {
					return nil, err
				}
			}
		}
	}
	// Excel no permite ocultar la hoja activa: se activa la primera visible.
	for i, h := range hojas {
		if !h.Oculta {
			f.SetActiveSheet(i)
			break
		}
	}
	for _, h := range hojas {
		if h.Oculta {
			if err := f.SetSheetVisible(h.Nombre, false); err != nil {
				return nil, err
			}
		}
	}
	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// DebeExcel es como Excel pero entra en pánico ante un error (para pruebas).
func DebeExcel(hojas ...Hoja) []byte {
	b, err := Excel(hojas...)
	if err != nil {
		panic(fmt.Sprintf("armando Excel de prueba: %v", err))
	}
	return b
}

// ProductoClides es una fila de producto de Clides: código, descripción y
// precio (int, float64 o texto como "SIN STOCK").
type ProductoClides struct {
	Codigo int
	Nombre string
	Precio any
}

// ClidesConFilas arma la hoja principal de Clides con el encabezado real y las
// filas indicadas debajo (cada una: código, descripción, precio).
func ClidesConFilas(filas ...[]any) Hoja {
	h := Hoja{Nombre: "LISTA GENERAL ", Filas: [][]any{
		{nil, "LISTA DE PRECIOS Y CATÀLOGO "},
		{nil, "NUEVO CATÀLOGO", "CONTADO"},
		{nil, "https://repuesteraclides.example.com", "EFECTÌVO Ò"},
		{nil, `" IMPORTANTE CONSULTAR GARANTÌA DE CADA PRODUCTO NACIONAL O IMPORTADO "`, "TRANSFERENCIA"},
		{},
		{"ORDEN", "LOS PRECIOS SON FINALES CON IVA INCLUIDO"},
	}}
	h.Filas = append(h.Filas, filas...)
	return h
}

// DanielConFilas arma la hoja de Daniel con el título, la fecha y el
// encabezado reales, y las filas indicadas debajo (cada una: artículo, precio).
// Las filas empiezan en la columna B, como en la lista real.
func DanielConFilas(fecha string, filas ...[]any) Hoja {
	h := Hoja{Nombre: "Lista", Filas: [][]any{
		{},
		{nil, "DANIEL MOLINA " + fecha},
		{},
		{nil, "ARTICULO", "PRECIO"},
	}}
	for _, f := range filas {
		h.Filas = append(h.Filas, append([]any{nil}, f...))
	}
	return h
}

// NovedadesClides es la hoja secundaria "NOVEDADES" que trae Clides y que se ignora.
func NovedadesClides() Hoja {
	return Hoja{Nombre: "NOVEDADES", Filas: [][]any{
		{"Casco urbano de prueba", 29000, "INGRESO"},
		{"Timbre de prueba", 1500, "NUEVO"},
	}}
}
