package bandeja

import (
	_ "embed"
	"runtime"

	"fyne.io/systray"
)

// icono es el logo en formato .ico (lo genera `make iconos`).
//
//go:embed icono.ico
var icono []byte

// Ejecutar corre el trabajo y, cuando ya atiende, muestra el ícono. Devuelve
// cuando el trabajo termina (quitando el ícono). Si Windows no puede mostrar el
// ícono, el programa funciona igual.
func Ejecutar(o Opciones, trabajo Trabajo) error {
	urls := make(chan string, 1)
	fin := make(chan error, 1)
	go func() {
		fin <- trabajo(func(u string) {
			select {
			case urls <- u:
			default:
			}
		})
	}()

	mostrado := make(chan struct{})
	for {
		select {
		case err := <-fin:
			select {
			case <-mostrado:
				systray.Quit()
			default:
			}
			return err
		case url := <-urls:
			go mostrar(o, url, mostrado)
		}
	}
}

// mostrar atiende el ícono en un hilo propio del sistema (Windows lo exige
// para la ventana oculta que recibe los clics).
func mostrar(o Opciones, url string, mostrado chan struct{}) {
	runtime.LockOSThread()
	systray.Run(func() {
		systray.SetIcon(icono)
		systray.SetTooltip(o.Titulo)
		abrir := systray.AddMenuItem("Abrir Cicles Merlone", "Abre la consulta de precios en Chrome")
		systray.AddSeparator()
		salir := systray.AddMenuItem("Cerrar el programa", "Cierra Cicles Merlone")
		systray.SetOnTapped(func() { o.Abrir(url) })
		close(mostrado)
		go func() {
			for {
				select {
				case <-abrir.ClickedCh:
					o.Abrir(url)
				case <-salir.ClickedCh:
					o.Salir()
					return
				}
			}
		}()
	}, nil)
}
