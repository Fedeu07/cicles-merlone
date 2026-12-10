//go:build !windows

package bandeja

// Ejecutar corre el trabajo (fuera de Windows no hay ícono).
func Ejecutar(_ Opciones, trabajo Trabajo) error {
	return trabajo(func(string) {})
}
