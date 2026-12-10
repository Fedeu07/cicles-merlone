// Package precios calcula los precios de venta a partir del costo del proveedor.
//
// Toda la aritmética se hace con enteros (centavos y puntos básicos) para
// evitar errores de redondeo de los números con coma.
package precios

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Porcentaje en puntos básicos: 4000 = 40,00 %.
type Porcentaje int64

// PorcentajeDesdeTexto interpreta "40", "40.5" o "40,5" como porcentaje.
// Acepta hasta dos decimales.
func PorcentajeDesdeTexto(s string) (Porcentaje, error) {
	s = strings.TrimSpace(strings.ReplaceAll(s, ",", "."))
	s = strings.TrimSuffix(s, "%")
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, errors.New("porcentaje vacío")
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, fmt.Errorf("porcentaje inválido: %q", s)
	}
	return Porcentaje(math.Round(f * 100)), nil
}

// Float devuelve el porcentaje como número (40.5).
func (p Porcentaje) Float() float64 { return float64(p) / 100 }

// String devuelve el porcentaje sin ceros de más: "40", "40.5".
func (p Porcentaje) String() string {
	return strconv.FormatFloat(p.Float(), 'f', -1, 64)
}

// Pasos de redondeo permitidos, en pesos. Siempre se redondea hacia arriba.
var PasosRedondeo = []int64{1, 10, 50, 100, 500, 1000}

// PasoValido indica si el paso de redondeo está entre los permitidos.
func PasoValido(paso int64) bool {
	for _, p := range PasosRedondeo {
		if p == paso {
			return true
		}
	}
	return false
}

// Reglas de precios configuradas por el usuario.
type Reglas struct {
	Recargos []Porcentaje // por ahora dos: 40 % y 50 %
	Redondeo int64        // paso de redondeo en pesos (1 = sin redondeo)
}

// ReglasPorDefecto son los valores con los que arranca el programa.
func ReglasPorDefecto() Reglas {
	return Reglas{Recargos: []Porcentaje{4000, 5000}, Redondeo: 100}
}

// Validar revisa que las reglas tengan sentido.
func (r Reglas) Validar() error {
	if len(r.Recargos) == 0 {
		return errors.New("tiene que haber al menos un recargo")
	}
	for i, p := range r.Recargos {
		if p < 0 {
			return fmt.Errorf("el recargo %d no puede ser negativo", i+1)
		}
		if p > 100000 { // 1000 %
			return fmt.Errorf("el recargo %d es demasiado alto (máximo 1000 %%)", i+1)
		}
	}
	if !PasoValido(r.Redondeo) {
		return fmt.Errorf("redondeo inválido: %d", r.Redondeo)
	}
	return nil
}

// PrecioVenta aplica el recargo al costo y redondea hacia arriba al paso
// indicado. Trabaja en centavos: devuelve centavos.
//
//	PrecioVenta(179000, 4000, 100) == 260000 // $1.790 + 40 % = $2.506 → $2.600
func PrecioVenta(costoCentavos int64, recargo Porcentaje, pasoPesos int64) int64 {
	if costoCentavos <= 0 {
		return 0
	}
	if pasoPesos < 1 {
		pasoPesos = 1
	}
	// costo * (1 + recargo/10000), expresado como fracción para no perder precisión.
	numerador := costoCentavos * (10000 + int64(recargo))
	denominador := int64(10000) * pasoPesos * 100
	pasos := (numerador + denominador - 1) / denominador // división hacia arriba
	return pasos * pasoPesos * 100
}

// PreciosVenta calcula un precio por cada recargo configurado.
func (r Reglas) PreciosVenta(costoCentavos int64) []int64 {
	out := make([]int64, len(r.Recargos))
	for i, p := range r.Recargos {
		out[i] = PrecioVenta(costoCentavos, p, r.Redondeo)
	}
	return out
}
