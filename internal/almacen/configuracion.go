package almacen

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/Fedeu07/cicles-merlone/internal/precios"
)

// Config es la configuración que el usuario edita desde la pantalla de
// Configuración.
type Config struct {
	Reglas       precios.Reglas
	MostrarCosto bool
}

// ConfigPorDefecto es la configuración inicial: recargos de 40 % y 50 %,
// redondeo hacia arriba a la centena y el costo oculto.
func ConfigPorDefecto() Config {
	return Config{Reglas: precios.ReglasPorDefecto(), MostrarCosto: false}
}

const (
	claveRecargos     = "recargos"      // JSON: [4000, 5000] en puntos básicos
	claveRedondeo     = "redondeo"      // pesos: "100"
	claveMostrarCosto = "mostrar_costo" // "1" / "0"
)

// LeerConfig devuelve la configuración guardada, completando con los valores
// por defecto lo que nunca se guardó.
func (a *Almacen) LeerConfig(ctx context.Context) (Config, error) {
	c := ConfigPorDefecto()
	filas, err := a.db.QueryContext(ctx, `SELECT clave, valor FROM configuracion`)
	if err != nil {
		return c, err
	}
	defer filas.Close()
	for filas.Next() {
		var clave, valor string
		if err := filas.Scan(&clave, &valor); err != nil {
			return c, err
		}
		switch clave {
		case claveRecargos:
			var r []precios.Porcentaje
			if err := json.Unmarshal([]byte(valor), &r); err == nil && len(r) > 0 {
				c.Reglas.Recargos = r
			}
		case claveRedondeo:
			if v, err := strconv.ParseInt(valor, 10, 64); err == nil && precios.PasoValido(v) {
				c.Reglas.Redondeo = v
			}
		case claveMostrarCosto:
			c.MostrarCosto = valor == "1"
		}
	}
	return c, filas.Err()
}

// GuardarConfig valida y guarda la configuración.
func (a *Almacen) GuardarConfig(ctx context.Context, c Config) error {
	if err := c.Reglas.Validar(); err != nil {
		return err
	}
	recargos, err := json.Marshal(c.Reglas.Recargos)
	if err != nil {
		return err
	}
	mostrar := "0"
	if c.MostrarCosto {
		mostrar = "1"
	}
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for clave, valor := range map[string]string{
		claveRecargos:     string(recargos),
		claveRedondeo:     strconv.FormatInt(c.Reglas.Redondeo, 10),
		claveMostrarCosto: mostrar,
	} {
		if _, err := tx.ExecContext(ctx, `INSERT INTO configuracion (clave, valor) VALUES (?, ?)
			ON CONFLICT (clave) DO UPDATE SET valor = excluded.valor`, clave, valor); err != nil {
			return fmt.Errorf("guardando %s: %w", clave, err)
		}
	}
	return tx.Commit()
}
