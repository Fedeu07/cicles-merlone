package importacion

import "github.com/Fedeu07/cicles-merlone/internal/listas"

// MaxEjemplos es la cantidad máxima de productos que se listan por tipo de
// cambio en la previsualización (los totales siempre son exactos).
const MaxEjemplos = 200

// Cambio describe un producto que aparece, desaparece o cambia de precio.
type Cambio struct {
	Nombre        string
	Codigo        string
	Categoria     string
	CostoAnterior int64
	CostoNuevo    int64
}

// Diferencias entre la lista activa y la que se está por cargar.
type Diferencias struct {
	HayAnterior  bool
	Nuevos       int
	Eliminados   int
	Subieron     int
	Bajaron      int
	SinCambios   int
	EjNuevos     []Cambio
	EjEliminados []Cambio
	EjSubieron   []Cambio
	EjBajaron    []Cambio
}

// clave identifica a un producto entre dos listas. Se usa el nombre
// normalizado: los códigos de los proveedores no son confiables (se repiten y
// cambian entre listas).
func clave(p listas.Producto) string { return listas.Normalizar(p.Nombre) }

func cambio(p listas.Producto) Cambio {
	return Cambio{Nombre: p.Nombre, Codigo: p.Codigo, Categoria: p.Categoria}
}

// Comparar calcula qué cambió entre la lista anterior y la nueva. Es solo
// informativo: la carga siempre reemplaza la lista completa.
func Comparar(anterior, nueva []listas.Producto) Diferencias {
	d := Diferencias{HayAnterior: len(anterior) > 0}
	if !d.HayAnterior {
		return d
	}
	previos := make(map[string]listas.Producto, len(anterior))
	for _, p := range anterior {
		if _, ok := previos[clave(p)]; !ok {
			previos[clave(p)] = p
		}
	}
	vistos := make(map[string]bool, len(nueva))
	for _, p := range nueva {
		k := clave(p)
		if vistos[k] {
			continue // nombre repetido en la misma lista
		}
		vistos[k] = true
		viejo, existia := previos[k]
		switch {
		case !existia:
			d.Nuevos++
			agregar(&d.EjNuevos, cambio(p))
		case viejo.Estado == listas.Disponible && p.Estado == listas.Disponible && p.CostoCentavos > viejo.CostoCentavos:
			d.Subieron++
			c := cambio(p)
			c.CostoAnterior, c.CostoNuevo = viejo.CostoCentavos, p.CostoCentavos
			agregar(&d.EjSubieron, c)
		case viejo.Estado == listas.Disponible && p.Estado == listas.Disponible && p.CostoCentavos < viejo.CostoCentavos:
			d.Bajaron++
			c := cambio(p)
			c.CostoAnterior, c.CostoNuevo = viejo.CostoCentavos, p.CostoCentavos
			agregar(&d.EjBajaron, c)
		default:
			d.SinCambios++
		}
	}
	// Los eliminados se listan en el orden de la lista anterior.
	listados := make(map[string]bool)
	for _, p := range anterior {
		k := clave(p)
		if vistos[k] || listados[k] {
			continue
		}
		listados[k] = true
		d.Eliminados++
		agregar(&d.EjEliminados, cambio(p))
	}
	return d
}

func agregar(lista *[]Cambio, c Cambio) {
	if len(*lista) < MaxEjemplos {
		*lista = append(*lista, c)
	}
}
