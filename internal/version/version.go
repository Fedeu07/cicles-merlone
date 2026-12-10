// Package version expone la versión del programa.
//
// El valor se inyecta al compilar con -ldflags (ver Makefile). Cuando se corre
// con `go run` o en pruebas queda en "dev".
package version

// Version es la versión del programa, por ejemplo "v1.2.0".
var Version = "dev"
