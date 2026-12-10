package servidor

import (
	"math"
	"time"

	"github.com/Fedeu07/cicles-merlone/internal/actualizacion"
	"github.com/Fedeu07/cicles-merlone/internal/almacen"
	"github.com/Fedeu07/cicles-merlone/internal/importacion"
	"github.com/Fedeu07/cicles-merlone/internal/listas"
	"github.com/Fedeu07/cicles-merlone/internal/precios"
)

// Estructuras que viajan como JSON a la interfaz. Los importes van en pesos
// (number); las fechas de lista como "AAAA-MM-DD" y los instantes en RFC 3339.

type configDTO struct {
	Recargos     []float64 `json:"recargos"`
	Redondeo     int64     `json:"redondeo"`
	MostrarCosto bool      `json:"mostrar_costo"`
}

func aConfigDTO(c almacen.Config) configDTO {
	d := configDTO{Redondeo: c.Reglas.Redondeo, MostrarCosto: c.MostrarCosto}
	for _, r := range c.Reglas.Recargos {
		d.Recargos = append(d.Recargos, r.Float())
	}
	return d
}

type importacionDTO struct {
	Archivo     string         `json:"archivo"`
	Hoja        string         `json:"hoja"`
	FechaLista  *string        `json:"fecha_lista"`
	ImportadaEn string         `json:"importada_en"`
	Resumen     listas.Resumen `json:"resumen"`
}

func aImportacionDTO(i *almacen.Importacion) *importacionDTO {
	if i == nil {
		return nil
	}
	return &importacionDTO{
		Archivo:     i.Archivo,
		Hoja:        i.Hoja,
		FechaLista:  fechaDTO(i.FechaLista),
		ImportadaEn: i.ImportadaEn.Format(time.RFC3339),
		Resumen:     i.Resumen,
	}
}

func fechaDTO(f *time.Time) *string {
	if f == nil {
		return nil
	}
	s := f.Format("2006-01-02")
	return &s
}

type productoDTO struct {
	Codigo    string        `json:"codigo,omitempty"`
	Nombre    string        `json:"nombre"`
	Rubro     string        `json:"rubro,omitempty"`
	Categoria string        `json:"categoria,omitempty"`
	Estado    listas.Estado `json:"estado"`
	Costo     *float64      `json:"costo,omitempty"` // solo si "mostrar costo" está activado
	Precios   []float64     `json:"precios"`         // uno por recargo; vacío si no tiene precio
}

type listaDTO struct {
	Proveedor    listas.Proveedor `json:"proveedor"`
	Nombre       string           `json:"nombre"`
	Importacion  *importacionDTO  `json:"importacion"`
	Anterior     *importacionDTO  `json:"anterior"`
	Recargos     []float64        `json:"recargos"`
	MostrarCosto bool             `json:"mostrar_costo"`
	Productos    []productoDTO    `json:"productos"`
}

func pesos(centavos int64) float64 { return float64(centavos) / 100 }

func aProductoDTO(p listas.Producto, reglas precios.Reglas, mostrarCosto bool) productoDTO {
	d := productoDTO{
		Codigo: p.Codigo, Nombre: p.Nombre, Rubro: p.Rubro, Categoria: p.Categoria,
		Estado: p.Estado, Precios: []float64{},
	}
	if p.Estado != listas.Disponible {
		return d
	}
	if mostrarCosto {
		c := pesos(p.CostoCentavos)
		d.Costo = &c
	}
	for _, v := range reglas.PreciosVenta(p.CostoCentavos) {
		d.Precios = append(d.Precios, pesos(v))
	}
	return d
}

type cambioDTO struct {
	Nombre        string   `json:"nombre"`
	Codigo        string   `json:"codigo,omitempty"`
	Categoria     string   `json:"categoria,omitempty"`
	CostoAnterior *float64 `json:"costo_anterior,omitempty"`
	CostoNuevo    *float64 `json:"costo_nuevo,omitempty"`
	Variacion     *float64 `json:"variacion,omitempty"` // % de cambio del costo (se muestra aunque el costo esté oculto)
}

type diferenciasDTO struct {
	HayAnterior        bool        `json:"hay_anterior"`
	Nuevos             int         `json:"nuevos"`
	Eliminados         int         `json:"eliminados"`
	Subieron           int         `json:"subieron"`
	Bajaron            int         `json:"bajaron"`
	SinCambios         int         `json:"sin_cambios"`
	EjemplosNuevos     []cambioDTO `json:"ejemplos_nuevos"`
	EjemplosEliminados []cambioDTO `json:"ejemplos_eliminados"`
	EjemplosSubieron   []cambioDTO `json:"ejemplos_subieron"`
	EjemplosBajaron    []cambioDTO `json:"ejemplos_bajaron"`
}

type previsualizacionDTO struct {
	Token        string           `json:"token"`
	Proveedor    listas.Proveedor `json:"proveedor"`
	Archivo      string           `json:"archivo"`
	Hoja         string           `json:"hoja"`
	FechaLista   *string          `json:"fecha_lista"`
	Resumen      listas.Resumen   `json:"resumen"`
	Diferencias  diferenciasDTO   `json:"diferencias"`
	Advertencias []string         `json:"advertencias"`
	Actual       *importacionDTO  `json:"actual"`
}

func aCambiosDTO(cs []importacion.Cambio, conCostos, mostrarCosto bool) []cambioDTO {
	out := make([]cambioDTO, 0, len(cs))
	for _, c := range cs {
		d := cambioDTO{Nombre: c.Nombre, Codigo: c.Codigo, Categoria: c.Categoria}
		if conCostos && c.CostoAnterior > 0 {
			v := math.Round(float64(c.CostoNuevo-c.CostoAnterior)*1000/float64(c.CostoAnterior)) / 10
			d.Variacion = &v
			if mostrarCosto {
				a, n := pesos(c.CostoAnterior), pesos(c.CostoNuevo)
				d.CostoAnterior, d.CostoNuevo = &a, &n
			}
		}
		out = append(out, d)
	}
	return out
}

func aPrevisualizacionDTO(p *importacion.Previsualizacion, mostrarCosto bool) previsualizacionDTO {
	d := p.Diferencias
	adv := p.Advertencias
	if adv == nil {
		adv = []string{}
	}
	return previsualizacionDTO{
		Token:      p.Token,
		Proveedor:  p.Proveedor,
		Archivo:    p.Archivo,
		Hoja:       p.Hoja,
		FechaLista: fechaDTO(p.FechaLista),
		Resumen:    p.Resumen,
		Diferencias: diferenciasDTO{
			HayAnterior:        d.HayAnterior,
			Nuevos:             d.Nuevos,
			Eliminados:         d.Eliminados,
			Subieron:           d.Subieron,
			Bajaron:            d.Bajaron,
			SinCambios:         d.SinCambios,
			EjemplosNuevos:     aCambiosDTO(d.EjNuevos, false, mostrarCosto),
			EjemplosEliminados: aCambiosDTO(d.EjEliminados, false, mostrarCosto),
			EjemplosSubieron:   aCambiosDTO(d.EjSubieron, true, mostrarCosto),
			EjemplosBajaron:    aCambiosDTO(d.EjBajaron, true, mostrarCosto),
		},
		Advertencias: adv,
		Actual:       aImportacionDTO(p.Actual),
	}
}

type actualizacionDTO struct {
	Actual          string     `json:"actual"`
	Ultima          string     `json:"ultima,omitempty"`
	Notas           string     `json:"notas,omitempty"`
	PublicadaEn     *time.Time `json:"publicada_en,omitempty"`
	HayNueva        bool       `json:"hay_nueva"`
	PuedeActualizar bool       `json:"puede_actualizar"`
	Motivo          string     `json:"motivo,omitempty"`
}

func aActualizacionDTO(e actualizacion.Estado) actualizacionDTO {
	d := actualizacionDTO{
		Actual:          e.Actual,
		Ultima:          e.Ultima,
		Notas:           e.Notas,
		HayNueva:        e.HayNueva,
		PuedeActualizar: e.PuedeActualizar,
		Motivo:          e.Motivo,
	}
	if !e.PublicadaEn.IsZero() {
		d.PublicadaEn = &e.PublicadaEn
	}
	return d
}
