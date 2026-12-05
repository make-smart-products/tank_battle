package presentation

import (
	"bytes"
	"testing"
)

func TestViewport(t *testing.T) {
	for _, v := range []struct {
		w, h, x, y int
		s          float64
	}{{1000, 700, 140, 8, 3}, {480, 456, 0, 0, 2}, {120, 114, 0, 0, .5}, {500, 700, 10, 122, 2}} {
		s, x, y := Viewport(v.w, v.h, 240, 228)
		if s != v.s || x != v.x || y != v.y {
			t.Fatal(v, s, x, y)
		}
	}
}
func TestPCMDeterministicStereo(t *testing.T) {
	music := Music()
	if len(music) != Rate*4*4 || !bytes.Equal(music, Music()) {
		t.Fatal("unstable loop")
	}
	for c := Fire; c <= Bonus; c++ {
		b := Effect(c)
		if len(b) == 0 || len(b)%4 != 0 || bytes.Equal(b, make([]byte, len(b))) {
			t.Fatal(c)
		}
		for i := 0; i < len(b); i += 4 {
			if !bytes.Equal(b[i:i+2], b[i+2:i+4]) {
				t.Fatal("channel mismatch")
			}
		}
		for n := Fire; n < c; n++ {
			if bytes.Equal(Effect(n), b) {
				t.Fatal("duplicate cue")
			}
		}
	}
}
