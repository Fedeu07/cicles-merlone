package listas

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// limpiar quita espacios de más (incluidos los internos repetidos).
func limpiar(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

var sinAcentos = transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)

// Normalizar pasa a mayúsculas, quita acentos y espacios de más. Sirve para
// comparar textos ("Cámara  29" == "CAMARA 29").
func Normalizar(s string) string {
	t, _, err := transform.String(sinAcentos, s)
	if err != nil {
		t = s
	}
	return strings.ToUpper(limpiar(t))
}

// numero interpreta el valor crudo de una celda como número. Los valores
// crudos de Excel usan punto decimal ("1300", "1300.5").
func numero(s string) (float64, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, false
	}
	return f, true
}

// aCentavos convierte pesos (con posibles decimales) a centavos.
func aCentavos(pesos float64) int64 {
	return int64(math.Round(pesos * 100))
}

var reSinStock = regexp.MustCompile(`^(S\s*/\s*STOCK|SIN\s*STOCK|AGOTADO|SIN\s*EXISTENCIA)`)

// esSinStock reconoce los textos que usan los proveedores para "sin stock".
func esSinStock(s string) bool {
	return reSinStock.MatchString(Normalizar(s))
}

var reDigito = regexp.MustCompile(`[0-9]`)

func tieneDigitos(s string) bool { return reDigito.MatchString(s) }

// palabras cuenta las palabras con letras o números (ignora "-", "/", etc.).
func palabras(s string) int {
	n := 0
	for _, f := range strings.Fields(s) {
		if strings.IndexFunc(f, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) >= 0 {
			n++
		}
	}
	return n
}

var reFechaNumerica = regexp.MustCompile(`\b(\d{1,2})[/\-.](\d{1,2})[/\-.](\d{2,4})\b`)

var meses = map[string]time.Month{
	"ENERO": time.January, "FEBRERO": time.February, "MARZO": time.March, "ABRIL": time.April,
	"MAYO": time.May, "JUNIO": time.June, "JULIO": time.July, "AGOSTO": time.August,
	"SEPTIEMBRE": time.September, "SETIEMBRE": time.September, "OCTUBRE": time.October,
	"NOVIEMBRE": time.November, "DICIEMBRE": time.December,
}

var reFechaTexto = regexp.MustCompile(`\b(\d{1,2})\s+DE\s+([A-Z]+)\s+(?:DE(?:L)?\s+)?(\d{4})\b`)

// buscarFecha encuentra una fecha en textos como "DANIEL MOLINA 23/11/2026" o
// "LISTA ... 05 DE OCTUBRE DE 2026". Devuelve nil si no encuentra ninguna.
func buscarFecha(s string) *time.Time {
	n := Normalizar(s)
	if m := reFechaTexto.FindStringSubmatch(n); m != nil {
		if mes, ok := meses[m[2]]; ok {
			d, _ := strconv.Atoi(m[1])
			a, _ := strconv.Atoi(m[3])
			if f, ok := fechaValida(a, mes, d); ok {
				return &f
			}
		}
	}
	if m := reFechaNumerica.FindStringSubmatch(n); m != nil {
		d, _ := strconv.Atoi(m[1])
		mm, _ := strconv.Atoi(m[2])
		a, _ := strconv.Atoi(m[3])
		if a < 100 {
			a += 2000
		}
		if f, ok := fechaValida(a, time.Month(mm), d); ok {
			return &f
		}
	}
	return nil
}

func fechaValida(a int, m time.Month, d int) (time.Time, bool) {
	if a < 2000 || a > 2100 || m < 1 || m > 12 || d < 1 || d > 31 {
		return time.Time{}, false
	}
	f := time.Date(a, m, d, 0, 0, 0, 0, time.UTC)
	if f.Day() != d || f.Month() != m { // 31/02 → inválida
		return time.Time{}, false
	}
	return f, true
}
