package main

import (
	"github.com/make-smart-products/tank_battle/internal/presentation"
	"testing"
)

func TestActionGraphicFalloff(t *testing.T) {
	i := radialRaster(96, 46, 39, rgb(255, 169, 75), 150)
	if i.RGBAAt(48, 48).A != 150 || i.RGBAAt(0, 0).A != 0 || i.RGBAAt(65, 48).A >= 150 {
		t.Fatal("bad halo")
	}
	for _, cue := range []presentation.Cue{presentation.Fire, presentation.Impact, presentation.Blast} {
		_, a := lightAction(particle{cue: cue})
		_, b := lightAction(particle{cue: cue, age: 4})
		_, c := lightAction(particle{cue: cue, age: 24})
		if !(a > b && b > c && c == 0) {
			t.Fatal(cue, a, b, c)
		}
	}
}
