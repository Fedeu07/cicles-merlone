package actualizacion

import (
	"fmt"
	"strconv"
	"strings"
)

// Version es un número de versión publicada (vMAYOR.MENOR.PARCHE).
type Version struct {
	Mayor, Menor, Parche int
}

// ParsearVersion interpreta "v1.2.3" o "1.2.3". Cualquier otra cosa ("dev",
// "v1.2.3-4-gabc123", "v1.2.3-dirty") no es una versión publicada y devuelve
// false: esos programas son de desarrollo y no se actualizan solos.
func ParsearVersion(s string) (Version, bool) {
	partes := strings.Split(strings.TrimPrefix(strings.TrimSpace(s), "v"), ".")
	if len(partes) != 3 {
		return Version{}, false
	}
	var n [3]int
	for i, p := range partes {
		if p == "" || len(p) > 6 || (len(p) > 1 && p[0] == '0') {
			return Version{}, false
		}
		v, err := strconv.Atoi(p)
		if err != nil || v < 0 {
			return Version{}, false
		}
		n[i] = v
	}
	return Version{n[0], n[1], n[2]}, true
}

// Comparar devuelve -1, 0 o 1 según v sea menor, igual o mayor que o.
func (v Version) Comparar(o Version) int {
	for _, d := range [][2]int{{v.Mayor, o.Mayor}, {v.Menor, o.Menor}, {v.Parche, o.Parche}} {
		if d[0] != d[1] {
			if d[0] < d[1] {
				return -1
			}
			return 1
		}
	}
	return 0
}

func (v Version) String() string {
	return fmt.Sprintf("v%d.%d.%d", v.Mayor, v.Menor, v.Parche)
}
