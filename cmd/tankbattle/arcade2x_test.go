package main

import (
	"bytes"
	"github.com/make-smart-products/tank_battle/internal/game"
	"testing"
)

func TestArcadeRaster(t *testing.T) {
	uniq := map[string]bool{}
	for kind := 0; kind < 6; kind++ {
		a := tankArcade(kind, int(game.North), 0, 0)
		if a.Bounds().Dx() != 30 || a.Bounds().Dy() != 30 || uniq[string(a.Pix)] {
			t.Fatal(kind)
		}
		uniq[string(a.Pix)] = true
		b := tankArcade(kind, int(game.East), 0, 0)
		for y := 0; y < 30; y++ {
			for x := 0; x < 30; x++ {
				if a.RGBAAt(x, y) != b.RGBAAt(29-y, x) {
					t.Fatal(kind, x, y)
				}
			}
		}
		if bytes.Equal(a.Pix, tankArcade(kind, int(game.North), 1, 0).Pix) {
			t.Fatal("no tread phase", kind)
		}
		if a.RGBAAt(0, 0).A != 0 || a.RGBAAt(29, 29).A != 0 {
			t.Fatal("lost transparency")
		}
	}
	for _, b := range []byte{'#', '+', '~', '^', '=', 'B', '.'} {
		if tileArcade(b, 0, 0).Bounds().Dx() != 32 {
			t.Fatal(b)
		}
	}
}
