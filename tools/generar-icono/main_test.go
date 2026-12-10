package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func TestArmarICO(t *testing.T) {
	logo := image.NewNRGBA(image.Rect(0, 0, 300, 300))
	for i := range logo.Pix {
		logo.Pix[i] = 200
	}
	ico, err := armarICO(logo, []int{16, 256})
	if err != nil {
		t.Fatal(err)
	}
	var cab [3]uint16
	binary.Read(bytes.NewReader(ico), binary.LittleEndian, &cab)
	if cab != [3]uint16{0, 1, 2} {
		t.Fatalf("encabezado %v", cab)
	}
	// Cada entrada apunta a un PNG válido del tamaño indicado.
	for i, lado := range []int{16, 256} {
		entrada := ico[6+16*i : 6+16*(i+1)]
		if lado < 256 && int(entrada[0]) != lado || lado == 256 && entrada[0] != 0 {
			t.Errorf("entrada %d: ancho %d", i, entrada[0])
		}
		tam := binary.LittleEndian.Uint32(entrada[8:])
		desde := binary.LittleEndian.Uint32(entrada[12:])
		img, err := png.Decode(bytes.NewReader(ico[desde : desde+tam]))
		if err != nil {
			t.Fatalf("entrada %d: %v", i, err)
		}
		if img.Bounds().Dx() != lado {
			t.Errorf("entrada %d: mide %d", i, img.Bounds().Dx())
		}
		if c := color.NRGBAModel.Convert(img.At(lado/2, lado/2)).(color.NRGBA); c.A == 0 {
			t.Errorf("entrada %d: imagen vacía", i)
		}
	}
}
