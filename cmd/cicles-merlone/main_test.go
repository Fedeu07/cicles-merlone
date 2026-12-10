package main

import (
	"errors"
	"flag"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/Fedeu07/cicles-merlone/internal/app"
)

func TestArgumentosReinicio(t *testing.T) {
	flags := flag.NewFlagSet("x", flag.ContinueOnError)
	flags.String("datos", "", "")
	flags.Int("puerto", 8423, "")
	flags.Bool("sin-navegador", false, "")
	flags.Bool("reinicio", false, "")
	if err := flags.Parse([]string{"--datos", `C:\Mis datos`, "-sin-navegador", "--reinicio"}); err != nil {
		t.Fatal(err)
	}
	args := argumentosReinicio(flags)
	quiero := []string{`-datos=C:\Mis datos`, "-sin-navegador=true", "-reinicio"}
	if !slices.Equal(args, quiero) {
		t.Errorf("argumentos %q; quiero %q", args, quiero)
	}
	// Los argumentos armados se vuelven a leer igual.
	otra := flag.NewFlagSet("y", flag.ContinueOnError)
	datos := otra.String("datos", "", "")
	otra.Bool("sin-navegador", false, "")
	reinicio := otra.Bool("reinicio", false, "")
	if err := otra.Parse(args); err != nil || *datos != `C:\Mis datos` || !*reinicio {
		t.Errorf("releídos: %q %v %v", *datos, *reinicio, err)
	}
}

func TestMensajeDeError(t *testing.T) {
	ocupado := fmt.Errorf("%w: el puerto 8423", app.ErrPuertoOcupado)
	if m := mensajeDeError(ocupado); !strings.Contains(m, "otro programa") {
		t.Errorf("puerto ocupado: %q", m)
	}
	if m := mensajeDeError(errors.New("x")); !strings.Contains(m, "Reiniciá la computadora") {
		t.Errorf("otro error: %q", m)
	}
}
