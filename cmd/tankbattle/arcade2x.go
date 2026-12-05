package main

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/make-smart-products/tank_battle/internal/game"
	"image"
	"image/color"
)

const artScale = 2

func shadeRGB(c color.RGBA, n int) color.RGBA {
	return rgb(uint8(int(c.R)*n/100), uint8(int(c.G)*n/100), uint8(int(c.B)*n/100))
}
func blendRGB(a, b color.RGBA, t int) color.RGBA {
	return rgb(uint8((int(a.R)*(100-t)+int(b.R)*t)/100), uint8((int(a.G)*(100-t)+int(b.G)*t)/100), uint8((int(a.B)*(100-t)+int(b.B)*t)/100))
}
func tankArcade(kind, facing, phase, shade int) *image.RGBA {
	i := image.NewRGBA(image.Rect(0, 0, 30, 30))
	main, hi, lo := tankPaint[kind][0], tankPaint[kind][1], tankPaint[kind][2]
	light := blendRGB(hi, rgb(250, 247, 211), 39)
	edge := rgb(13, 17, 28)
	rubber := rgb(29, 36, 48)
	steel := rgb(65, 78, 91)
	wheel := rgb(110, 124, 136)
	put := func(x, y int, c color.RGBA) {
		if shade != 0 {
			c = shadeRGB(c, 74)
		}
		switch game.Dir(facing) {
		case game.East:
			x, y = 29-y, x
		case game.South:
			x, y = 29-x, 29-y
		case game.West:
			x, y = y, 29-x
		}
		i.SetRGBA(x, y, c)
	}
	r := func(x, y, w, h int, c color.RGBA) {
		for yy := y; yy < y+h; yy++ {
			for xx := x; xx < x+w; xx++ {
				put(xx, yy, c)
			}
		}
	}
	x0, x1, y0, y1 := 4, 25, 8, 26
	switch kind {
	case artScout:
		x0, x1, y0, y1 = 6, 23, 10, 24
	case artArmor:
		x0, x1, y0, y1 = 2, 27, 6, 27
	case artGunner:
		y0 = 6
	case artP2:
		y1 = 25
	}
	for _, x := range []int{x0, x1 - 4} {
		r(x, y0+1, 5, y1-y0-1, edge)
		r(x+1, y0, 3, y1-y0+1, edge)
		r(x+1, y0+2, 3, y1-y0-3, rubber)
		for y := y0 + 2; y < y1-1; y++ {
			if (y+phase*2)%5 == 0 {
				r(x, y, 5, 1, steel)
				put(x+1, y, wheel)
			}
			if (y+phase*2)%5 == 1 {
				put(x+2, y, wheel)
			}
		}
		r(x+1, y0+1, 3, 1, steel)
		r(x+1, y1-1, 3, 1, steel)
	}
	x, w := x0+4, x1-x0-7
	r(x+1, 8, w-2, 19, edge)
	r(x, 10, w, 15, edge)
	for y := 9; y < 26; y++ {
		pad := 0
		if y < 12 {
			pad = 12 - y
		}
		if y > 23 {
			pad = y - 23
		}
		c := main
		if y < 12 {
			c = hi
		} else if y > 21 {
			c = lo
		}
		r(x+1+pad, y, w-2-2*pad, 1, c)
	}
	r(x+2, 13, 1, 9, hi)
	r(x+w-3, 13, 1, 9, lo)
	for _, p := range [][2]int{{x + 2, 12}, {x + w - 3, 12}, {x + 3, 22}, {x + w - 4, 22}} {
		put(p[0], p[1], light)
	}
	if kind == artArmor {
		r(7, 11, 4, 10, lo)
		r(8, 11, 3, 1, hi)
		r(19, 11, 4, 10, lo)
		r(19, 11, 3, 1, hi)
	} else {
		r(12, 22, 6, 2, edge)
		for q := 13; q <= 17; q += 2 {
			put(q, 22, steel)
		}
	}
	barrels := []int{14}
	if kind == artGunner {
		barrels = []int{10, 19}
	}
	for _, b := range barrels {
		r(b-2, 1, 5, 12, edge)
		r(b-1, 2, 3, 10, main)
		r(b-1, 2, 1, 9, light)
		r(b, 2, 2, 1, steel)
		r(b-1, 3, 3, 1, hi)
		r(b-2, 8, 5, 2, lo)
	}
	radius := 5
	if kind == artArmor || kind == artGunner {
		radius = 6
	}
	if kind == artScout {
		radius = 4
	}
	for y := 11; y <= 21; y++ {
		cap := 0
		if y < 14 {
			cap = 14 - y
		}
		if y > 18 {
			cap = y - 18
		}
		left, right := 14-radius+cap, 15+radius-cap
		for xx := left; xx <= right; xx++ {
			c := main
			if xx == left || xx == right || y == 11 || y == 21 {
				c = edge
			} else if y < 15 || xx == left+1 {
				c = hi
			} else if y >= 19 || xx == right-1 {
				c = lo
			}
			put(xx, y, c)
		}
	}
	r(12, 14, 6, 4, lo)
	r(13, 14, 4, 1, light)
	r(13, 15, 4, 2, main)
	put(13, 15, hi)
	if kind == artP1 {
		r(13, 16, 3, 1, light)
		put(14, 17, light)
	}
	if kind == artP2 {
		put(13, 16, light)
		put(16, 16, light)
	}
	return i
}

var arcadeTanks = map[[4]int]*ebiten.Image{}

func drawArcadeTank(s *ebiten.Image, t game.Tank, kind int, forest bool) {
	axis := t.Pos.Y
	if t.Facing == game.East || t.Facing == game.West {
		axis = t.Pos.X
	}
	shade := 0
	if forest {
		shade = 1
	}
	key := [4]int{kind, int(t.Facing), (axis / 2) % 3, shade}
	if arcadeTanks[key] == nil {
		arcadeTanks[key] = ebiten.NewImageFromImage(tankArcade(key[0], key[1], key[2], key[3]))
	}
	opt := ebiten.DrawImageOptions{Filter: ebiten.FilterNearest}
	opt.GeoM.Translate(float64((t.Pos.X-7)*2), float64((t.Pos.Y+bar-7)*2))
	s.DrawImage(arcadeTanks[key], &opt)
}

type terrainKey struct {
	kind       byte
	seed, wave int
}

var arcadeTerrain = map[terrainKey]*ebiten.Image{}

func drawArcadeTerrain(s *ebiten.Image, kind byte, x, y, tick int) {
	seed := (x*11 + y*7) % 4
	wave := 0
	if kind == '~' {
		wave = tick / 10 % 4
	}
	key := terrainKey{kind, seed, wave}
	if arcadeTerrain[key] == nil {
		arcadeTerrain[key] = ebiten.NewImageFromImage(tileArcade(kind, seed, wave))
	}
	opt := ebiten.DrawImageOptions{Filter: ebiten.FilterNearest}
	opt.GeoM.Translate(float64(x*game.Cell*2), float64((y*game.Cell+bar)*2))
	s.DrawImage(arcadeTerrain[key], &opt)
}
func tileArcade(b byte, seed, wave int) *image.RGBA {
	base := signalTile16(b, seed, wave)
	i := image.NewRGBA(image.Rect(0, 0, 32, 32))
	for y := 0; y < 32; y++ {
		for x := 0; x < 32; x++ {
			i.SetRGBA(x, y, base.RGBAAt(x/2, y/2))
		}
	}
	r := func(x, y, w, h int, c color.RGBA) { pixelBlock(i, x, y, w, h, c) }
	switch b {
	case '#':
		r(5, 5, 22, 1, rgb(178, 196, 200))
		r(5, 6, 1, 14, rgb(120, 144, 150))
		r(8, 14, 16, 6, rgb(36, 47, 64))
		for x := 9; x < 24; x += 3 {
			r(x, 15, 1, 4, rgb(93, 118, 136))
		}
		for _, p := range [][2]int{{6, 8}, {25, 8}, {6, 24}, {25, 24}} {
			r(p[0], p[1], 2, 2, rgb(150, 164, 168))
			r(p[0]+1, p[1]+1, 1, 1, rgb(44, 52, 63))
		}
	case '+':
		for y := 2; y < 29; y += 8 {
			for x := 0; x < 32; x++ {
				if (x+seed*3+y)%13 < 5 {
					r(x, y, 1, 1, rgb(241, 154, 106))
				}
			}
			if y%3 == 0 {
				r(12+seed, y+1, 1, 3, rgb(96, 51, 49))
			}
		}
	case '~':
		for row := 0; row < 5; row++ {
			x := (seed*8 + wave*5 + row*11) % 23
			y := 4 + row*6
			r(x, y, 7, 1, rgb(44, 134, 174))
			r(x+1, y, 3, 1, rgb(130, 221, 218))
			r(x+4, y+1, 2, 1, rgb(71, 169, 186))
		}
	case '^':
		for n := 0; n < 10; n++ {
			x := (n*11 + seed*3) % 29
			y := (n*7 + seed*4) % 29
			r(x, y, 3, 1, rgb(126, 157, 74))
			r(x+1, y+1, 2, 1, rgb(72, 116, 61))
		}
	case '=':
		for n := 0; n < 12; n++ {
			r(9+n, 9+n/2, 1, 1, rgb(168, 213, 217))
		}
	case '.':
		if seed == 0 {
			r(19, 22, 9, 5, rgb(15, 24, 39))
			r(19, 22, 9, 1, rgb(49, 69, 76))
			for x := 21; x < 28; x += 2 {
				r(x, 24, 1, 2, rgb(56, 69, 83))
			}
		}
		if seed == 2 {
			r(21, 7, 5, 1, rgb(61, 62, 72))
			r(25, 8, 1, 3, rgb(51, 59, 70))
			r(26, 11, 2, 1, rgb(51, 59, 70))
		}
	}
	return i
}
