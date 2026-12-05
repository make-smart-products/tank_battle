package main

import (
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/sfnt"
	"testing"
	"unicode"
)

func TestRussianLocaleHasEmbeddedGlyphs(t *testing.T) {
	f, e := sfnt.Parse(goregular.TTF)
	if e != nil {
		t.Fatal(e)
	}
	var b sfnt.Buffer
	for key, translation := range ru {
		if key == "" || translation == "" {
			t.Fatal("empty translation")
		}
		for _, r := range translation {
			if unicode.IsSpace(r) {
				continue
			}
			i, e := f.GlyphIndex(&b, r)
			if i == 0 || e != nil {
				t.Fatalf("missing glyph %U in %q: %v", r, translation, e)
			}
		}
	}
}
