// Package bandeja muestra el ícono del programa junto al reloj de Windows, con
// las opciones «Abrir Cicles Merlone» y «Cerrar el programa». Como en Windows
// el programa no tiene ventana propia, es la forma de saber que está abierto.
//
// En los demás sistemas no muestra nada: el programa corre igual.
package bandeja

// Opciones del ícono.
type Opciones struct {
	Titulo string           // texto al pasar el mouse
	Abrir  func(url string) // abre la interfaz en el navegador
	Salir  func()           // cierra el programa
}

// Trabajo es el programa en sí. Tiene que llamar a listo con la dirección de
// la interfaz cuando ya atiende, y devolver cuando el programa termina.
type Trabajo func(listo func(url string)) error
