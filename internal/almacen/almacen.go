// Package almacen guarda los datos del programa en una base SQLite (un único
// archivo dentro de la carpeta de datos).
//
// Los cambios de esquema se hacen SIEMPRE con una migración nueva en
// migraciones/ (nunca editando una ya publicada). Ver docs/arquitectura.md.
package almacen

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	_ "modernc.org/sqlite" // controlador SQLite en Go puro (no necesita CGO)
)

// NombreArchivo es el nombre del archivo de la base dentro de la carpeta de datos.
const NombreArchivo = "cicles-merlone.db"

//go:embed migraciones/*.sql
var migraciones embed.FS

// Almacen es el acceso a la base de datos.
type Almacen struct {
	db   *sql.DB
	ruta string
}

// Abrir abre (o crea) la base en la carpeta indicada y aplica las migraciones
// pendientes.
func Abrir(ctx context.Context, dir string) (*Almacen, error) {
	ruta := filepath.Join(dir, NombreArchivo)
	dsn := ruta + "?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=synchronous(NORMAL)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("abriendo base de datos: %w", err)
	}
	// Una sola conexión: el programa lo usa una persona y así se evitan bloqueos.
	db.SetMaxOpenConns(1)
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("abriendo base de datos %s: %w", ruta, err)
	}
	a := &Almacen{db: db, ruta: ruta}
	if err := a.migrar(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return a, nil
}

// Cerrar cierra la base.
func (a *Almacen) Cerrar() error { return a.db.Close() }

// Ruta del archivo de la base.
func (a *Almacen) Ruta() string { return a.ruta }

// VersionEsquema devuelve la última migración aplicada.
func (a *Almacen) VersionEsquema(ctx context.Context) (int, error) {
	var v int
	err := a.db.QueryRowContext(ctx, `SELECT COALESCE(MAX(version), 0) FROM schema_migraciones`).Scan(&v)
	return v, err
}

func (a *Almacen) migrar(ctx context.Context) error {
	if _, err := a.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migraciones (
		version    INTEGER PRIMARY KEY,
		aplicada_en TEXT NOT NULL
	)`); err != nil {
		return fmt.Errorf("creando tabla de migraciones: %w", err)
	}
	actual, err := a.VersionEsquema(ctx)
	if err != nil {
		return err
	}

	archivos, err := fs.Glob(migraciones, "migraciones/*.sql")
	if err != nil {
		return err
	}
	sort.Strings(archivos)
	for _, archivo := range archivos {
		base := filepath.Base(archivo)
		num, err := strconv.Atoi(strings.SplitN(base, "_", 2)[0])
		if err != nil {
			return fmt.Errorf("migración con nombre inválido %q (tiene que empezar con un número)", base)
		}
		if num <= actual {
			continue
		}
		sqlTexto, err := migraciones.ReadFile(archivo)
		if err != nil {
			return err
		}
		tx, err := a.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, string(sqlTexto)); err != nil {
			tx.Rollback()
			return fmt.Errorf("aplicando migración %s: %w", base, err)
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO schema_migraciones (version, aplicada_en) VALUES (?, ?)`,
			num, time.Now().UTC().Format(time.RFC3339)); err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}
