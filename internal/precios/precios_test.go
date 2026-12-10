package precios

import "testing"

func TestPrecioVenta(t *testing.T) {
	casos := []struct {
		nombre  string
		costo   int64 // centavos
		recargo Porcentaje
		paso    int64
		quiero  int64 // centavos
	}{
		{"ejemplo de la lista: 1790 + 40% a la centena", 179000, 4000, 100, 260000},
		{"1790 + 50% a la centena", 179000, 5000, 100, 270000},
		{"exacto no se redondea de más", 200000, 5000, 100, 300000},
		{"4500 + 40% = 6300 exacto", 450000, 4000, 100, 630000},
		{"sin redondeo (paso 1) sube al peso", 179000, 4000, 1, 250600},
		{"sin redondeo con centavos sube al peso", 100050, 0, 1, 100100},
		{"a la decena", 179000, 4000, 10, 251000},
		{"a 50", 179000, 4000, 50, 255000},
		{"a 500", 179000, 4000, 500, 300000},
		{"al millar", 179000, 4000, 1000, 300000},
		{"recargo con decimales 42.5%", 100000, 4250, 1, 142500},
		{"recargo cero", 123400, 0, 100, 130000},
		{"costo cero", 0, 4000, 100, 0},
		{"costo negativo", -100, 4000, 100, 0},
		{"paso inválido se trata como 1", 179000, 4000, 0, 250600},
		{"precio alto", 12500000000, 5000, 100, 18750000000},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if got := PrecioVenta(c.costo, c.recargo, c.paso); got != c.quiero {
				t.Errorf("PrecioVenta(%d, %d, %d) = %d; quiero %d", c.costo, c.recargo, c.paso, got, c.quiero)
			}
		})
	}
}

func TestPrecioVentaSiempreRedondeaHaciaArriba(t *testing.T) {
	for costo := int64(100); costo < 1_000_000; costo += 777 {
		for _, paso := range PasosRedondeo {
			for _, recargo := range []Porcentaje{0, 4000, 5000, 3333} {
				p := PrecioVenta(costo, recargo, paso)
				exacto := float64(costo) * (1 + recargo.Float()/100)
				if float64(p) < exacto-0.0001 {
					t.Fatalf("precio %d menor al exacto %.2f (costo %d, recargo %v, paso %d)", p, exacto, costo, recargo, paso)
				}
				if float64(p)-exacto >= float64(paso*100) {
					t.Fatalf("precio %d se pasó un paso completo del exacto %.2f (paso %d)", p, exacto, paso)
				}
				if p%(paso*100) != 0 {
					t.Fatalf("precio %d no es múltiplo del paso %d", p, paso)
				}
			}
		}
	}
}

func TestPorcentajeDesdeTexto(t *testing.T) {
	casos := map[string]Porcentaje{
		"40":     4000,
		"50":     5000,
		" 40 ":   4000,
		"40,5":   4050,
		"40.25":  4025,
		"40%":    4000,
		"0":      0,
		"12.345": 1235, // se redondea a dos decimales
	}
	for texto, quiero := range casos {
		got, err := PorcentajeDesdeTexto(texto)
		if err != nil {
			t.Errorf("%q: error inesperado %v", texto, err)
			continue
		}
		if got != quiero {
			t.Errorf("%q = %d; quiero %d", texto, got, quiero)
		}
	}
	for _, malo := range []string{"", "abc", "NaN", "Inf", "%"} {
		if _, err := PorcentajeDesdeTexto(malo); err == nil {
			t.Errorf("%q debería dar error", malo)
		}
	}
}

func TestPorcentajeString(t *testing.T) {
	if s := Porcentaje(4000).String(); s != "40" {
		t.Errorf("got %q", s)
	}
	if s := Porcentaje(4050).String(); s != "40.5" {
		t.Errorf("got %q", s)
	}
}

func TestReglasValidar(t *testing.T) {
	if err := ReglasPorDefecto().Validar(); err != nil {
		t.Fatalf("las reglas por defecto deberían ser válidas: %v", err)
	}
	malas := []Reglas{
		{Recargos: nil, Redondeo: 100},
		{Recargos: []Porcentaje{-1}, Redondeo: 100},
		{Recargos: []Porcentaje{100001}, Redondeo: 100},
		{Recargos: []Porcentaje{4000}, Redondeo: 7},
	}
	for i, r := range malas {
		if err := r.Validar(); err == nil {
			t.Errorf("caso %d debería ser inválido", i)
		}
	}
}

func TestPreciosVenta(t *testing.T) {
	got := ReglasPorDefecto().PreciosVenta(179000)
	if len(got) != 2 || got[0] != 260000 || got[1] != 270000 {
		t.Fatalf("got %v", got)
	}
}
