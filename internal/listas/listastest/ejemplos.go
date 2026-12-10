package listastest

// Listas de ejemplo con datos inventados. Reproducen todos los casos raros que
// aparecen en las listas reales (categorías, sin stock, lugares reservados,
// filas basura, productos sin precio). Las usan las pruebas de punta a punta y
// se guardan en testdata/listas con `make ejemplos`.

// EjemploClides es una lista de Clides chica pero completa.
func EjemploClides() []byte {
	return DebeExcel(ClidesConFilas(filasClides(false)...), NovedadesClides())
}

// EjemploClidesNueva es la "lista siguiente" de EjemploClides: algunos precios
// suben, uno baja, se agrega un producto y se quita otro. Sirve para probar el
// resumen de cambios al cargar una lista nueva.
func EjemploClidesNueva() []byte {
	return DebeExcel(ClidesConFilas(filasClides(true)...), NovedadesClides())
}

func filasClides(nueva bool) [][]any {
	precio := func(viejo, nuevo int) any {
		if nueva {
			return nuevo
		}
		return viejo
	}
	filas := [][]any{
		{100000, "ACCESORIOS VARIOS"},
		{101000, "ACCESORIOS PARA INFLADORES  VARIOS", "DISTRIBUIDOR"},
		{101001, "Cuero 28mm", precio(1300, 1400)},
		{101002, "Cuero 30mm", precio(1300, 1400)},
		{101003, "Conexión para inflador TAIWAN", 1990},
		{101004, "PROXIMAMENTE", "SIN STOCK"},
		{102000, "CÁMARAS"},
		{102001, "Cámara 29x2.10 válvula americana 48mm EN CAJA", precio(4500, 4900)},
		{102002, "Cámara 26x1.95 válvula auto", precio(3900, 3700)},
		{102003, "Cámara 20x1.75 válvula fina", "SIN STOCK"},
		{102004, "PROXIMAMANTE", "SIN STOCK"},
		{"200/400 MIL", "REPUESTOS "},
		{217000, "FRENOS"},
		{217001, "Pastillas de freno a disco resina", 2500},
		{217002, "Juego de frenos V-brake aluminio", 8900},
		{217003, "Cable de freno acero 1.8m", 750},
		{"-", "-", 79000},
		{221000, "CUBIERTAS"},
		{221001, "Cubierta 29x2.20 con alambre", precio(14500, 15900)},
		{221002, "Cubierta 26x2.125 banda blanca", 16500},
		{nil, `"CONSULTAR ENVIOS "`},
	}
	if nueva {
		filas = append(filas, []any{221003, "Cubierta 27.5x2.10 tubeless", 28900})
	} else {
		filas = append(filas, []any{221004, "Cubierta 700x23 ruta", 12000})
	}
	return filas
}

// EjemploDaniel es una lista de Daniel chica pero completa.
func EjemploDaniel() []byte {
	return DebeExcel(DanielConFilas("23/11/2026",
		[]any{"ACEITES"},
		[]any{"ACEITE AEROSOL MULTIFUNCION 163", 4500},
		[]any{"ACEITE DE CADENA POMO 100CC", 1790},
		[]any{"ANTIPINCHADURAS"},
		[]any{"ANTIPINCHADURAS GEL NARANJA", 3900},
		[]any{"BIDON DE LIQUIDO X 3.8 GALON CON BOMBA"},
		[]any{"ASIENTOS"},
		[]any{"ASIENTO TODO TERRENO ECO", 6500},
		[]any{"ASIENTO NIÑO GEL", 5500},
		[]any{"CADENAS"},
		[]any{"CADENA PASO FINO TB50 (EN BOLSA)"},
		[]any{"CADENA 8 VELOCIDADES EN CAJA", 5900},
		[]any{"CÁMARAS"},
		[]any{"CAMARA R29/190 VALVULA 48 LARGA", "S/STOCK"},
		[]any{"CAMARA R26 VALVULA AUTO", 4000},
		[]any{"INFLADORES DE TALLER"},
		[]any{"INFLADOR DE TALLER CON MANOMETRO - AUTO Y BICICLETA -"},
		[]any{"INFLADOR CON TANQUE LARGO", 10900},
	))
}
