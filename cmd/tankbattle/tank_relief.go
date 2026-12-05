package main

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/make-smart-products/tank_battle/internal/game"
)

// A cosmetic sprite only. Same 15-pixel canvas and simulation anchor.
func tankRelief(kind, facing, phase, shade int) *image.RGBA {
	i := image.NewRGBA(image.Rect(0, 0, 15, 15))
	p := tankPaint[kind]
	low := func(c color.RGBA, n int) color.RGBA {
		return rgb(uint8(int(c.R)*n/100), uint8(int(c.G)*n/100), uint8(int(c.B)*n/100))
	}
	bevel := rgb(uint8((int(p[1].R)+240)/2), uint8((int(p[1].G)+240)/2), uint8((int(p[1].B)+220)/2))
	orient := func(x, y int) (int, int) {
		switch game.Dir(facing) {
		case game.East:
			return 14 - y, x
		case game.South:
			return 14 - x, 14 - y
		case game.West:
			return y, 14 - x
		}
		return x, y
	}
	put := func(x, y int, c color.RGBA) {
		if shade != 0 {
			c = low(c, 77)
		}
		x, y = orient(x, y)
		i.SetRGBA(x, y, c)
	}
	r := func(x, y, w, h int, c color.RGBA) {
		for yy := y; yy < y+h; yy++ {
			for xx := x; xx < x+w; xx++ {
				put(xx, yy, c)
			}
		}
	}
	edge, steel, axle := rgb(11, 16, 27), rgb(59, 69, 84), rgb(108, 119, 128)
	left, right, front, rear := 2, 12, 4, 13
	if kind == artScout {
		left, right, front, rear = 3, 11, 5, 12
	}
	if kind == artArmor {
		left, right, front, rear = 1, 13, 3, 13
	}
	if kind == artGunner {
		front = 3
	}
	for _, x := range []int{left, right - 2} {
		r(x, front, 3, rear-front+1, edge)
		r(x+1, front+1, 1, rear-front-1, steel)
		for y := front + 1; y < rear; y++ {
			if (y+phase)%3 == 0 {
				r(x, y, 3, 1, axle)
			}
		}
		r(x+1, front, 1, 1, steel)
		r(x+1, rear, 1, 1, steel)
	}
	x, w := left+2, right-left-3
	r(x, 5, w, 8, edge)
	r(x+1, 4, w-2, 9, edge)
	r(x, 6, w, 6, low(p[0], 65))
	r(x+1, 5, w-2, 7, p[0])
	r(x+1, 5, w-2, 1, p[1])
	r(x+1, 11, w-2, 1, p[2])
	r(x, 8, 1, 2, p[1])
	r(x+w-1, 8, 1, 2, p[2])
	for _, xx := range []int{x + 1, x + w - 2} {
		put(xx, 11, bevel)
	}
	if kind == artArmor {
		r(4, 6, 2, 1, p[1])
		r(9, 6, 2, 1, p[1])
		r(4, 10, 2, 1, p[2])
		r(9, 10, 2, 1, p[2])
	}
	barrel := []int{7}
	if kind == artGunner {
		barrel = []int{5, 9}
	}
	for _, xx := range barrel {
		r(xx-1, 1, 3, 6, edge)
		r(xx, 1, 1, 6, p[1])
		put(xx, 1, bevel)
		put(xx, 3, low(p[0], 85))
	}
	r(5, 6, 5, 4, edge)
	r(6, 5, 3, 6, edge)
	r(6, 6, 3, 4, p[1])
	r(6, 6, 3, 1, bevel)
	r(6, 9, 3, 1, p[2])
	if kind == artP1 {
		put(7, 7, rgb(239, 255, 208))
		put(6, 8, p[0])
		put(8, 8, p[0])
	}
	if kind == artP2 {
		put(6, 7, rgb(228, 243, 255))
		put(8, 7, rgb(228, 243, 255))
	}
	if kind == artScout {
		put(7, 8, p[0])
	}
	return i
}

var reliefTanks = map[[4]int]*ebiten.Image{}

func drawReliefTank(s *ebiten.Image, t game.Tank, kind int, forest bool) {
	axis := t.Pos.Y
	if t.Facing == game.East || t.Facing == game.West {
		axis = t.Pos.X
	}
	shade := 0
	if forest {
		shade = 1
	}
	k := [4]int{kind, int(t.Facing), axis / 2 % 3, shade}
	if reliefTanks[k] == nil {
		reliefTanks[k] = ebiten.NewImageFromImage(tankRelief(k[0], k[1], k[2], k[3]))
	}
	drawArtImage(s, reliefTanks[k], t.Pos.X-7, t.Pos.Y+bar-7)
}
