package listas_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Fedeu07/cicles-merlone/internal/listas"
)

// TestListasReales lee las listas reales de los proveedores si están en
// local/listas-reales (esa carpeta no se sube al repositorio). En la
// integración continua no existen y la prueba se saltea.
//
// Sirve para detectar cuando un proveedor cambia el formato: copiá la lista
// nueva a local/listas-reales y corré `make test-go`.
func TestListasReales(t *testing.T) {
	dir := filepath.Join("..", "..", "local", "listas-reales")
	archivos, _ := filepath.Glob(filepath.Join(dir, "*.xls*"))
	if len(archivos) == 0 {
		t.Skip("no hay listas reales en local/listas-reales")
	}
	for _, ruta := range archivos {
		t.Run(filepath.Base(ruta), func(t *testing.T) {
			datos, err := os.ReadFile(ruta)
			if err != nil {
				t.Fatal(err)
			}
			l, err := listas.Leer(datos, filepath.Base(ruta), "")
			if err != nil {
				t.Fatalf("no se pudo leer: %v", err)
			}
			r := l.Resumen
			t.Logf("%s: hoja %q, fecha %v, %+v", l.Proveedor, l.Hoja, l.Fecha, r)
			if r.Disponibles < 100 {
				t.Errorf("muy pocos productos con precio (%d): ¿cambió el formato?", r.Disponibles)
			}
			if r.Categorias < 10 {
				t.Errorf("muy pocas categorías (%d): ¿cambió el formato?", r.Categorias)
			}
			if l.Fecha == nil {
				t.Errorf("no se detectó la fecha de la lista")
			}
			sinCategoria := 0
			for _, p := range l.Productos {
				if p.Categoria == "" && p.Rubro == "" {
					sinCategoria++
				}
			}
			if sinCategoria > 0 {
				t.Errorf("%d productos sin categoría", sinCategoria)
			}
		})
	}
}
