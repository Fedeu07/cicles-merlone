// Package aviso muestra un mensaje de error a quien usa el programa. En
// Windows el programa no tiene consola, así que aparece una ventana de aviso.
package aviso

// Error muestra el mensaje y espera a que se cierre.
func Error(titulo, texto string) {
	mostrar(titulo, texto)
}
