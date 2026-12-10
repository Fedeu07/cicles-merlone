package listas

import (
	"testing"
	"time"
)

func TestNormalizar(t *testing.T) {
	casos := map[string]string{
		"Cámara  29 ":     "CAMARA 29",
		"PIÑONES":         "PINONES",
		"  artículo\t":    "ARTICULO",
		"CATÀLOGO":        "CATALOGO",
		"":                "",
		"Válvula\nlarga ": "VALVULA LARGA",
	}
	for entrada, quiero := range casos {
		if got := Normalizar(entrada); got != quiero {
			t.Errorf("Normalizar(%q) = %q; quiero %q", entrada, got, quiero)
		}
	}
}

func TestEsSinStock(t *testing.T) {
	for _, s := range []string{"SIN STOCK", "S/STOCK", "s/ stock", "Sin  Stock", "AGOTADO"} {
		if !esSinStock(s) {
			t.Errorf("%q tendría que ser sin stock", s)
		}
	}
	for _, s := range []string{"", "CONSULTAR", "DISTRIBUIDOR", "1500"} {
		if esSinStock(s) {
			t.Errorf("%q no es sin stock", s)
		}
	}
}

func TestBuscarFecha(t *testing.T) {
	casos := map[string]time.Time{
		"DANIEL MOLINA 23/11/2026":                                time.Date(2026, 11, 23, 0, 0, 0, 0, time.UTC),
		"LISTA DISTRIBUIDORES CLIDES 05 DE OCTUBRE DE  2026.xlsx": time.Date(2026, 10, 5, 0, 0, 0, 0, time.UTC),
		"lista 1 de setiembre del 2026":                           time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC),
		"precios 7-3-26":                                          time.Date(2026, 3, 7, 0, 0, 0, 0, time.UTC),
	}
	for texto, quiero := range casos {
		got := buscarFecha(texto)
		if got == nil || !got.Equal(quiero) {
			t.Errorf("buscarFecha(%q) = %v; quiero %v", texto, got, quiero)
		}
	}
	for _, texto := range []string{"DANIEL MOLINA 2026-11", "sin fecha", "31/02/2026", "05 DE FRUTILLA DE 2026"} {
		if got := buscarFecha(texto); got != nil {
			t.Errorf("buscarFecha(%q) = %v; quiero nil", texto, got)
		}
	}
}

func TestPalabras(t *testing.T) {
	if n := palabras("INFLADORES CHOIQUE - ACCESORIOS"); n != 3 {
		t.Errorf("got %d", n)
	}
	if n := palabras("INFLADOR DE TALLER BETO - AUTO Y BICICLETA-"); n != 7 {
		t.Errorf("got %d", n)
	}
}
