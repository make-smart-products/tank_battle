package main

import (
	"bytes"
	"github.com/make-smart-products/tank_battle/internal/game"
	"testing"
)

func TestTankReliefVariants(t *testing.T) {
	seen := map[string]bool{}
	for kind := 0; kind < 6; kind++ {
		a := tankRelief(kind, int(game.North), 0, 0)
		if len(a.Pix) != 900 || seen[string(a.Pix)] {
			t.Fatal("invalid or duplicate tank", kind)
		}
		seen[string(a.Pix)] = true
		if bytes.Equal(a.Pix, tankRelief(kind, int(game.North), 1, 0).Pix) || bytes.Equal(a.Pix, tankRelief(kind, int(game.North), 0, 1).Pix) {
			t.Fatal("no tread phase or shade", kind)
		}
		e := tankRelief(kind, int(game.East), 0, 0)
		for y := 0; y < 15; y++ {
			for x := 0; x < 15; x++ {
				if a.RGBAAt(x, y) != e.RGBAAt(14-y, x) {
					t.Fatal("bad rotation", kind, x, y)
				}
			}
		}
	}
}
