package main

import (
	"bytes"
	"github.com/make-smart-products/tank_battle/internal/game"
	"testing"
)

func TestNightYardMaterialAndLight(t *testing.T) {
	seen := map[string]bool{}
	for _, b := range []byte{'.', '#', '+', '~', '^', '=', 'B'} {
		i := paintNightYard(yardKey{material: b})
		if i.Bounds().Dx() != 32 || seen[string(i.Pix)] {
			t.Fatal("bad tile", b)
		}
		seen[string(i.Pix)] = true
		for p := 3; p < len(i.Pix); p += 4 {
			if i.Pix[p] != 255 {
				t.Fatal("gap", b, p)
			}
		}
	}
	w := &game.World{Tiles: [][]byte{[]byte("##."), []byte("#.."), []byte("...")}}
	if k := keyYard(w, '.', 1, 1, 0); k.shadow != 3 {
		t.Fatal("missing wall shadows", k)
	}
	old := w.Tiles[0][1]
	w.Tiles[0][1] = '.'
	if k := keyYard(w, '.', 1, 1, 0); k.shadow != 2 || old != '#' {
		t.Fatal("shadow after wall removal", k)
	}
	if bytes.Equal(paintNightYard(yardKey{material: '~'}).Pix, paintNightYard(yardKey{material: '~', wave: 1}).Pix) {
		t.Fatal("water phase")
	}
	if bytes.Equal(paintNightYard(yardKey{material: '.'}).Pix, paintNightYard(yardKey{material: '.', light: 3}).Pix) {
		t.Fatal("floor lights")
	}
}
