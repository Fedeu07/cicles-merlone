package listas

// leerDaniel interpreta la lista de Daniel Molina.
//
// Estructura (ver docs/formato-listas.md):
//   - Un título con la fecha ("DANIEL MOLINA 23/11/2026").
//   - Una fila de encabezado con "ARTICULO" y "PRECIO".
//   - Debajo, filas con nombre y precio. Las filas con nombre y sin precio son
//     en general categorías ("ACEITES", "ASIENTOS"), pero a veces son productos
//     a los que el proveedor no les puso precio. Se considera producto sin
//     precio si:
//   - el nombre tiene números ("BIDON SLIME X 3.8 GALON"), o
//   - el nombre tiene más de 4 palabras, o
//   - no hay ningún producto debajo (le sigue otra categoría o termina la lista).
//   - El precio puede ser un número o "S/STOCK".
func leerDaniel(h *hoja, nombreArchivo string) (*Lista, error) {
	filaEnc, colNombre := h.buscarCelda(40, "ARTICULO", "ARTICULOS", "DESCRIPCION", "PRODUCTO")
	if filaEnc < 0 {
		return nil, ErrFormatoDesconocido
	}
	colPrecio := colNombre + 1
	for c, v := range h.filas[filaEnc] {
		if n := Normalizar(v); n == "PRECIO" || n == "PRECIOS" {
			colPrecio = c
			break
		}
	}

	l := &Lista{
		Proveedor: Daniel,
		Hoja:      h.nombre,
		Fecha:     primeraFecha(append(h.textosHasta(filaEnc), nombreArchivo)...),
	}

	type fila struct {
		num            int
		nombre, precio string
	}
	var filas []fila
	ignoradas := 0
	encabezado := Normalizar(h.celda(filaEnc, colNombre))
	for f := filaEnc + 1; f < len(h.filas); f++ {
		nombre := limpiar(h.celda(f, colNombre))
		precio := limpiar(h.celda(f, colPrecio))
		if nombre == "" {
			if precio != "" {
				ignoradas++ // precio sin nombre: no se puede usar
			}
			continue
		}
		if Normalizar(nombre) == encabezado {
			continue // encabezado repetido
		}
		filas = append(filas, fila{num: f + 1, nombre: nombre, precio: precio})
	}

	// Se recorre de abajo hacia arriba para saber si debajo de cada fila sin
	// precio hay productos (entonces es una categoría).
	esProducto := make([]bool, len(filas))
	for i := len(filas) - 1; i >= 0; i-- {
		fl := filas[i]
		switch {
		case fl.precio != "":
			esProducto[i] = true
		case tieneDigitos(fl.nombre) || palabras(fl.nombre) > 4:
			esProducto[i] = true
		default:
			hayProductoDebajo := i+1 < len(filas) && esProducto[i+1]
			esProducto[i] = !hayProductoDebajo
		}
	}

	categorias := map[string]bool{}
	categoria := ""
	for i, fl := range filas {
		if !esProducto[i] {
			categoria = fl.nombre
			categorias[Normalizar(fl.nombre)] = true
			continue
		}
		p := Producto{Nombre: fl.nombre, Categoria: categoria, Fila: fl.num}
		asignarPrecio(&p, fl.precio)
		l.Productos = append(l.Productos, p)
	}

	l.calcularResumen(categorias, ignoradas)
	return l, nil
}
