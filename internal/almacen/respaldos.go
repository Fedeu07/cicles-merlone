package almacen

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// RespaldosConservados es la cantidad de copias de seguridad que se guardan.
const RespaldosConservados = 10

// IntervaloRespaldo es cada cuánto se hace una copia automática.
const IntervaloRespaldo = 20 * time.Hour

const prefijoRespaldo = "cicles-merlone-"

// Respaldar copia la base completa a destino (archivo nuevo). Es seguro
// hacerlo con el programa en uso.
func (a *Almacen) Respaldar(ctx context.Context, destino string) error {
	if _, err := os.Stat(destino); err == nil {
		return fmt.Errorf("el respaldo %s ya existe", destino)
	}
	_, err := a.db.ExecContext(ctx, `VACUUM INTO ?`, destino)
	return err
}

// RespaldoPeriodico hace una copia en dir si la última tiene más de
// IntervaloRespaldo, y borra las más viejas. Devuelve la ruta del respaldo
// nuevo, o "" si no hizo falta.
func (a *Almacen) RespaldoPeriodico(ctx context.Context, dir string, ahora time.Time) (string, error) {
	return a.respaldoRotativo(ctx, dir, ahora, false)
}

// RespaldoAhora hace una copia en dir aunque la última sea reciente (por
// ejemplo, antes de actualizar el programa) y borra las más viejas.
func (a *Almacen) RespaldoAhora(ctx context.Context, dir string, ahora time.Time) (string, error) {
	return a.respaldoRotativo(ctx, dir, ahora, true)
}

func (a *Almacen) respaldoRotativo(ctx context.Context, dir string, ahora time.Time, forzar bool) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	existentes, err := listarRespaldos(dir)
	if err != nil {
		return "", err
	}
	destino := filepath.Join(dir, prefijoRespaldo+ahora.Format("20060102-150405")+".db")
	if n := len(existentes); n > 0 && existentes[n-1] == destino {
		return destino, nil // ya hay uno de este mismo segundo
	}
	if n := len(existentes); n > 0 && !forzar {
		info, err := os.Stat(existentes[n-1])
		if err == nil && ahora.Sub(info.ModTime()) < IntervaloRespaldo {
			return "", nil
		}
	}
	if err := a.Respaldar(ctx, destino); err != nil {
		return "", fmt.Errorf("haciendo respaldo: %w", err)
	}
	existentes = append(existentes, destino)
	for len(existentes) > RespaldosConservados {
		if err := os.Remove(existentes[0]); err != nil {
			return destino, err
		}
		existentes = existentes[1:]
	}
	return destino, nil
}

// listarRespaldos devuelve los respaldos ordenados del más viejo al más nuevo
// (el nombre lleva la fecha, así que el orden alfabético sirve).
func listarRespaldos(dir string) ([]string, error) {
	entradas, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entradas {
		if !e.IsDir() && strings.HasPrefix(e.Name(), prefijoRespaldo) && strings.HasSuffix(e.Name(), ".db") {
			out = append(out, filepath.Join(dir, e.Name()))
		}
	}
	sort.Strings(out)
	return out, nil
}
