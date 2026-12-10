package almacen

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/Fedeu07/cicles-merlone/internal/listas"
)

// Conservar es cuántas importaciones por proveedor se guardan (la activa y
// las anteriores, para poder volver atrás).
const Conservar = 5

// ErrSinAnterior se devuelve al querer volver atrás sin una lista anterior.
var ErrSinAnterior = errors.New("no hay una lista anterior para restaurar")

// Importacion es una carga de una lista de un proveedor.
type Importacion struct {
	ID          int64
	Proveedor   listas.Proveedor
	Archivo     string
	Hoja        string
	FechaLista  *time.Time
	ImportadaEn time.Time
	Resumen     listas.Resumen
	Activa      bool
}

const formatoFecha = "2006-01-02"

// GuardarLista guarda una lista nueva y la deja como activa (reemplaza a la
// anterior, que queda en el historial). Todo ocurre en una transacción: si
// algo falla, la lista activa no cambia.
func (a *Almacen) GuardarLista(ctx context.Context, l *listas.Lista, archivo string, ahora time.Time) (*Importacion, error) {
	resumen, err := json.Marshal(l.Resumen)
	if err != nil {
		return nil, err
	}
	var fecha any
	if l.Fecha != nil {
		fecha = l.Fecha.Format(formatoFecha)
	}

	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, `INSERT INTO importaciones (proveedor, archivo, hoja, fecha_lista, importada_en, resumen, activa)
		VALUES (?, ?, ?, ?, ?, ?, 0)`,
		string(l.Proveedor), archivo, l.Hoja, fecha, ahora.UTC().Format(time.RFC3339), string(resumen))
	if err != nil {
		return nil, fmt.Errorf("guardando importación: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}

	stmt, err := tx.PrepareContext(ctx, `INSERT INTO productos
		(importacion_id, posicion, codigo, nombre, rubro, categoria, costo_centavos, estado, fila)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return nil, err
	}
	defer stmt.Close()
	for i, p := range l.Productos {
		var costo any
		if p.Estado == listas.Disponible {
			costo = p.CostoCentavos
		}
		if _, err := stmt.ExecContext(ctx, id, i, p.Codigo, p.Nombre, p.Rubro, p.Categoria, costo, string(p.Estado), p.Fila); err != nil {
			return nil, fmt.Errorf("guardando producto %q: %w", p.Nombre, err)
		}
	}

	if _, err := tx.ExecContext(ctx, `UPDATE importaciones SET activa = 0 WHERE proveedor = ? AND activa = 1`, string(l.Proveedor)); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE importaciones SET activa = 1 WHERE id = ?`, id); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM importaciones WHERE proveedor = ? AND id NOT IN
		(SELECT id FROM importaciones WHERE proveedor = ? ORDER BY id DESC LIMIT ?)`,
		string(l.Proveedor), string(l.Proveedor), Conservar); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return a.importacion(ctx, `WHERE id = ?`, id)
}

// ImportacionActiva devuelve la lista activa del proveedor, o nil si nunca se
// cargó ninguna.
func (a *Almacen) ImportacionActiva(ctx context.Context, p listas.Proveedor) (*Importacion, error) {
	return a.importacion(ctx, `WHERE proveedor = ? AND activa = 1`, string(p))
}

// ImportacionAnterior devuelve la lista que estaba activa antes de la actual,
// o nil si no hay.
func (a *Almacen) ImportacionAnterior(ctx context.Context, p listas.Proveedor) (*Importacion, error) {
	return a.importacion(ctx, `WHERE proveedor = ? AND id < COALESCE(
		(SELECT id FROM importaciones WHERE proveedor = ? AND activa = 1), 0)
		ORDER BY id DESC LIMIT 1`, string(p), string(p))
}

// RestaurarAnterior descarta la lista activa y vuelve a activar la anterior.
func (a *Almacen) RestaurarAnterior(ctx context.Context, p listas.Proveedor) (*Importacion, error) {
	actual, err := a.ImportacionActiva(ctx, p)
	if err != nil {
		return nil, err
	}
	anterior, err := a.ImportacionAnterior(ctx, p)
	if err != nil {
		return nil, err
	}
	if actual == nil || anterior == nil {
		return nil, ErrSinAnterior
	}
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM importaciones WHERE id = ?`, actual.ID); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE importaciones SET activa = 1 WHERE id = ?`, anterior.ID); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	anterior.Activa = true
	return anterior, nil
}

// Productos devuelve los productos de una importación en el orden de la lista.
func (a *Almacen) Productos(ctx context.Context, importacionID int64) ([]listas.Producto, error) {
	filas, err := a.db.QueryContext(ctx, `SELECT codigo, nombre, rubro, categoria, costo_centavos, estado, fila
		FROM productos WHERE importacion_id = ? ORDER BY posicion`, importacionID)
	if err != nil {
		return nil, err
	}
	defer filas.Close()
	var out []listas.Producto
	for filas.Next() {
		var p listas.Producto
		var costo sql.NullInt64
		var estado string
		if err := filas.Scan(&p.Codigo, &p.Nombre, &p.Rubro, &p.Categoria, &costo, &estado, &p.Fila); err != nil {
			return nil, err
		}
		p.CostoCentavos = costo.Int64
		p.Estado = listas.Estado(estado)
		out = append(out, p)
	}
	return out, filas.Err()
}

func (a *Almacen) importacion(ctx context.Context, condicion string, args ...any) (*Importacion, error) {
	fila := a.db.QueryRowContext(ctx, `SELECT id, proveedor, archivo, hoja, fecha_lista, importada_en, resumen, activa
		FROM importaciones `+condicion, args...)
	var (
		imp       Importacion
		proveedor string
		fecha     sql.NullString
		importada string
		resumen   string
	)
	err := fila.Scan(&imp.ID, &proveedor, &imp.Archivo, &imp.Hoja, &fecha, &importada, &resumen, &imp.Activa)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	imp.Proveedor = listas.Proveedor(proveedor)
	if fecha.Valid {
		if f, err := time.Parse(formatoFecha, fecha.String); err == nil {
			imp.FechaLista = &f
		}
	}
	if imp.ImportadaEn, err = time.Parse(time.RFC3339, importada); err != nil {
		return nil, fmt.Errorf("fecha de importación inválida %q: %w", importada, err)
	}
	if err := json.Unmarshal([]byte(resumen), &imp.Resumen); err != nil {
		return nil, fmt.Errorf("resumen inválido: %w", err)
	}
	return &imp, nil
}
