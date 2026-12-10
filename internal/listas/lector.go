package listas

import (
	"bytes"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

// hoja es la hoja principal del Excel ya leída en memoria, con valores crudos
// (sin formato de moneda, fechas, etc.).
type hoja struct {
	nombre string
	filas  [][]string
}

func (h *hoja) celda(fila, col int) string {
	if fila < 0 || fila >= len(h.filas) || col < 0 || col >= len(h.filas[fila]) {
		return ""
	}
	return h.filas[fila][col]
}

// buscarCelda devuelve la posición (fila, columna) de la primera celda, dentro
// de las primeras maxFilas filas, cuyo texto normalizado es uno de valores.
func (h *hoja) buscarCelda(maxFilas int, valores ...string) (int, int) {
	for f := 0; f < len(h.filas) && f < maxFilas; f++ {
		for c, v := range h.filas[f] {
			n := Normalizar(v)
			for _, buscado := range valores {
				if n == buscado {
					return f, c
				}
			}
		}
	}
	return -1, -1
}

// abrirHojaPrincipal lee la primera hoja visible del libro. Los proveedores a
// veces agregan otras hojas (ej. "NOVEDADES"), pero la lista es siempre la primera.
func abrirHojaPrincipal(datos []byte) (*hoja, error) {
	f, err := excelize.OpenReader(bytes.NewReader(datos))
	if err != nil {
		return nil, ErrArchivoInvalido
	}
	defer f.Close()

	for _, nombre := range f.GetSheetList() {
		visible, err := f.GetSheetVisible(nombre)
		if err != nil || !visible {
			continue
		}
		filas, err := f.GetRows(nombre, excelize.Options{RawCellValue: true})
		if err != nil {
			return nil, ErrArchivoInvalido
		}
		return &hoja{nombre: strings.TrimSpace(nombre), filas: filas}, nil
	}
	return nil, ErrArchivoInvalido
}

// detectar adivina de qué proveedor es la lista mirando su estructura y textos.
// Devuelve "" si no puede decidir.
func detectar(h *hoja, nombreArchivo string) Proveedor {
	puntos := map[Proveedor]int{}
	for f := 0; f < len(h.filas) && f < 30; f++ {
		for _, v := range h.filas[f] {
			n := Normalizar(v)
			switch {
			case n == "ORDEN":
				puntos[Clides] += 2
			case n == "ARTICULO" || n == "ARTICULOS":
				puntos[Daniel] += 2
			}
			if strings.Contains(n, "CLIDES") {
				puntos[Clides]++
			}
			if strings.Contains(n, "DANIEL MOLINA") {
				puntos[Daniel]++
			}
		}
	}
	archivo := Normalizar(nombreArchivo)
	if strings.Contains(archivo, "CLIDES") {
		puntos[Clides]++
	}
	if strings.Contains(archivo, "DANIEL") {
		puntos[Daniel]++
	}
	switch {
	case puntos[Clides] > puntos[Daniel]:
		return Clides
	case puntos[Daniel] > puntos[Clides]:
		return Daniel
	}
	return ""
}

// Leer interpreta el Excel de un proveedor.
//
// Si esperado no está vacío y el archivo parece de otro proveedor, devuelve
// *ErrProveedorDistinto para que la interfaz avise.
func Leer(datos []byte, nombreArchivo string, esperado Proveedor) (*Lista, error) {
	h, err := abrirHojaPrincipal(datos)
	if err != nil {
		return nil, err
	}
	detectado := detectar(h, nombreArchivo)
	if detectado == "" {
		return nil, ErrFormatoDesconocido
	}
	if esperado != "" && detectado != esperado {
		return nil, &ErrProveedorDistinto{Esperado: esperado, Detectado: detectado}
	}

	var lista *Lista
	switch detectado {
	case Clides:
		lista, err = leerClides(h, nombreArchivo)
	case Daniel:
		lista, err = leerDaniel(h, nombreArchivo)
	}
	if err != nil {
		return nil, err
	}
	if lista.Resumen.Disponibles == 0 {
		return nil, ErrSinProductos
	}
	return lista, nil
}

// textosHasta devuelve los textos de las filas anteriores a hastaFila (los
// títulos de la lista), donde suele estar la fecha.
func (h *hoja) textosHasta(hastaFila int) []string {
	var out []string
	for f := 0; f < len(h.filas) && f < hastaFila; f++ {
		for _, v := range h.filas[f] {
			if strings.TrimSpace(v) != "" {
				out = append(out, v)
			}
		}
	}
	return out
}

// primeraFecha devuelve la primera fecha que se encuentre en los textos.
func primeraFecha(textos ...string) *time.Time {
	for _, t := range textos {
		if f := buscarFecha(t); f != nil {
			return f
		}
	}
	return nil
}
