// generar-icono arma el ícono de Windows (.ico con varios tamaños) a partir
// del logo en PNG. Se usa para el ícono del programa y el de la bandeja.
//
//	go run ./tools/generar-icono assets/marca/logo.png internal/bandeja/icono.ico
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/png"
	"os"

	"golang.org/x/image/draw"
)

// Tamaños que usa Windows (bandeja, explorador, escritorio, menú Inicio).
var tamanos = []int{16, 20, 24, 32, 40, 48, 64, 128, 256}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "uso: generar-icono logo.png salida.ico")
		os.Exit(2)
	}
	if err := generar(os.Args[1], os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func generar(origen, destino string) error {
	f, err := os.Open(origen)
	if err != nil {
		return err
	}
	defer f.Close()
	logo, err := png.Decode(f)
	if err != nil {
		return err
	}
	ico, err := armarICO(logo, tamanos)
	if err != nil {
		return err
	}
	return os.WriteFile(destino, ico, 0o644)
}

// armarICO arma un .ico con una imagen PNG por tamaño (formato aceptado por
// Windows Vista en adelante).
func armarICO(logo image.Image, tamanos []int) ([]byte, error) {
	var imagenes [][]byte
	for _, t := range tamanos {
		chica := image.NewNRGBA(image.Rect(0, 0, t, t))
		draw.CatmullRom.Scale(chica, chica.Bounds(), logo, logo.Bounds(), draw.Over, nil)
		var b bytes.Buffer
		if err := png.Encode(&b, chica); err != nil {
			return nil, err
		}
		imagenes = append(imagenes, b.Bytes())
	}

	var out bytes.Buffer
	// Encabezado: reservado, tipo 1 (ícono), cantidad.
	binary.Write(&out, binary.LittleEndian, [3]uint16{0, 1, uint16(len(tamanos))})
	desplazamiento := 6 + 16*len(tamanos)
	for i, t := range tamanos {
		lado := uint8(t)
		if t >= 256 {
			lado = 0 // 0 significa 256
		}
		binary.Write(&out, binary.LittleEndian, struct {
			Ancho, Alto, Colores, Reservado uint8
			Planos, Bits                    uint16
			Tamano, Desplazamiento          uint32
		}{lado, lado, 0, 0, 1, 32, uint32(len(imagenes[i])), uint32(desplazamiento)})
		desplazamiento += len(imagenes[i])
	}
	for _, img := range imagenes {
		out.Write(img)
	}
	return out.Bytes(), nil
}
