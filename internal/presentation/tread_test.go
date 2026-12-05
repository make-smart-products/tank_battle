package presentation

import (
	"bytes"
	"encoding/binary"
	"math"
	"testing"
)

func TestTreadLoop(t *testing.T) {
	b := Tread()
	if len(b) != Rate*2 || !bytes.Equal(b, Tread()) {
		t.Fatal("unexpected PCM")
	}
	sample := func(i int) float64 { return float64(int16(binary.LittleEndian.Uint16(b[i:]))) }
	if math.Abs(sample(0)-sample(len(b)-4)) > 500 {
		t.Fatal("audible seam")
	}
	max := float64(0)
	for i := 0; i < len(b); i += 4 {
		if !bytes.Equal(b[i:i+2], b[i+2:i+4]) {
			t.Fatal("non-stereo")
		}
		if q := math.Abs(sample(i)); q > max {
			max = q
		}
	}
	if max < 1000 || max > 5600 {
		t.Fatal("outside conservative mix bound", max)
	}
}
func TestTreadMixAndFade(t *testing.T) {
	low, high := TreadTarget(1, 50), TreadTarget(2, 100)
	if low <= 0 || high <= low || high >= .5 || TreadTarget(2, 0) != 0 || TreadTarget(0, 100) != 0 {
		t.Fatal(low, high)
	}
	g := 0.
	for range 9 {
		g = TreadFade(g, high)
	}
	if g != high {
		t.Fatal(g)
	}
	for range 9 {
		g = TreadFade(g, 0)
	}
	if g != 0 {
		t.Fatal(g)
	}
}
