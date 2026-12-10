package listas

import (
	"math"
	"strconv"
	"strings"
)

// leerClides interpreta la lista de Clides.
//
// Estructura (ver docs/formato-listas.md):
//   - Una fila de encabezado con "ORDEN" en la columna del código; a su derecha
//     la descripción y después el precio.
//   - Códigos múltiplos de 100000 (100000, 300000…) son rubros.
//   - Códigos múltiplos de 1000 (101000, 102000…) son categorías.
//   - El resto de los códigos son productos. El precio puede ser un número o
//     "SIN STOCK". Las filas "PROXIMAMENTE" son lugares reservados y se ignoran.
//   - La fecha viene en el nombre del archivo ("... 05 DE OCTUBRE DE 2026.xlsx").
func leerClides(h *hoja, nombreArchivo string) (*Lista, error) {
	filaEnc, colCodigo := h.buscarCelda(40, "ORDEN")
	if filaEnc < 0 {
		return nil, ErrFormatoDesconocido
	}
	colNombre, colPrecio := colCodigo+1, colCodigo+2

	l := &Lista{
		Proveedor: Clides,
		Hoja:      h.nombre,
		Fecha:     primeraFecha(append([]string{nombreArchivo}, h.textosHasta(filaEnc)...)...),
	}
	categorias := map[string]bool{}
	ignoradas := 0
	rubro, categoria := "", ""

	for f := filaEnc + 1; f < len(h.filas); f++ {
		codigo := limpiar(h.celda(f, colCodigo))
		nombre := limpiar(h.celda(f, colNombre))
		precio := limpiar(h.celda(f, colPrecio))
		if codigo == "" && nombre == "" && precio == "" {
			continue // fila vacía
		}

		n, esNumero := numero(codigo)
		if !esNumero || n != math.Trunc(n) || n <= 0 {
			// Código no numérico: puede ser un título de sección ("200/400 MIL" → "REPUESTOS").
			if codigo != "" && precio == "" && tieneLetras(nombre) {
				rubro, categoria = nombre, ""
				continue
			}
			ignoradas++ // notas sueltas ("CONSULTAR ENVIOS"), filas "-", etc.
			continue
		}

		c := int64(n)
		if c%1000 == 0 {
			if nombre == "" {
				ignoradas++
				continue
			}
			if c%100000 == 0 {
				rubro, categoria = nombre, ""
			} else {
				categoria = nombre
				categorias[Normalizar(nombre)] = true
			}
			continue
		}

		if !tieneLetras(nombre) || esLugarReservado(nombre) {
			ignoradas++
			continue
		}

		p := Producto{
			Codigo:    strconv.FormatInt(c, 10),
			Nombre:    nombre,
			Rubro:     rubro,
			Categoria: categoria,
			Fila:      f + 1,
		}
		asignarPrecio(&p, precio)
		l.Productos = append(l.Productos, p)
	}

	l.calcularResumen(categorias, ignoradas)
	return l, nil
}

// asignarPrecio interpreta el texto de la celda de precio.
func asignarPrecio(p *Producto, precio string) {
	if v, ok := numero(precio); ok && v > 0 {
		p.Estado = Disponible
		p.CostoCentavos = aCentavos(v)
		return
	}
	if esSinStock(precio) {
		p.Estado = SinStock
		return
	}
	p.Estado = SinPrecio
}

// esLugarReservado reconoce las filas "PROXIMAMENTE" (y su error de tipeo
// "PROXIMAMANTE") que Clides deja como espacio para productos futuros.
func esLugarReservado(nombre string) bool {
	return strings.HasPrefix(Normalizar(nombre), "PROXIM")
}

func tieneLetras(s string) bool {
	for _, r := range s {
		if ('a' <= r && r <= 'z') || ('A' <= r && r <= 'Z') || r > 127 {
			return true
		}
	}
	return false
}
