package main

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/make-smart-products/tank_battle/internal/game"
)

func signalContrast(i *image.RGBA, foreground bool) {
	for y := 0; y < i.Bounds().Dy(); y++ {
		for x := 0; x < i.Bounds().Dx(); x++ {
			c := i.RGBAAt(x, y)
			if c.A == 0 {
				continue
			}
			r, g, b := int(c.R), int(c.G), int(c.B)
			l := (3*r + 6*g + b) / 10
			sat := 5
			if foreground {
				sat = 7
			}
			channel := func(v, bias int) uint8 {
				n := l + (v-l)*sat/4 + (l-68)/8 + bias
				if n < 0 {
					return 0
				}
				if n > 255 {
					return 255
				}
				return uint8(n)
			}
			i.SetRGBA(x, y, color.RGBA{channel(r, 0), channel(g, -1), channel(b, 6), c.A})
		}
	}
}

func signalTile16(bit byte, seed, wave int) *image.RGBA {
	i := artTile(bit, seed, wave)
	signalContrast(i, false)
	r := func(x, y, w, h int, c color.RGBA) { pixelBlock(i, x, y, w, h, c) }
	switch bit {
	case '.', ' ':
		r(0, 0, 16, 1, rgb(21, 27, 43))
		r(0, 1, 1, 14, rgb(22, 32, 47))
		r(2+seed, 11-seed, 3, 1, rgb(44, 54, 66))
		if seed == 0 {
			r(10, 10, 4, 3, rgb(17, 25, 40))
			r(10, 10, 4, 1, rgb(57, 72, 76))
			r(11, 11, 1, 2, rgb(47, 58, 70))
			r(13, 11, 1, 2, rgb(47, 58, 70))
		}
		if seed == 2 {
			r(11, 4, 3, 1, rgb(44, 49, 63))
			r(13, 5, 1, 2, rgb(44, 49, 63))
		}
	case '#':
		r(2, 2, 12, 1, rgb(153, 176, 176))
		r(4, 6, 8, 5, rgb(39, 52, 72))
		r(5, 6, 6, 1, rgb(79, 104, 120))
		r(5, 10, 6, 1, rgb(23, 31, 48))
		for x := 5; x <= 11; x += 2 {
			r(x, 8, 1, 1, rgb(92, 100, 111))
		}
		r(1, 14, 14, 1, rgb(22, 24, 41))
	case '+':
		r(2+seed*2, 7, 3, 1, rgb(226, 133, 79))
		r(3+seed*2, 8, 1, 1, rgb(92, 35, 46))
		r(10-seed, 13, 2, 1, rgb(222, 114, 68))
	case '~':
		for n := 0; n < 2; n++ {
			x := (seed*3+n*7+wave*2)%13 + 1
			y := 4 + n*7
			r(x, y, 3, 1, rgb(70, 188, 202))
			r(x+1, y+1, 1, 1, rgb(110, 207, 212))
		}
	case '^':
		r(3+seed, 5, 2, 1, rgb(109, 152, 80))
		r(10-seed, 11, 3, 1, rgb(71, 132, 82))
	case 'B':
		r(2, 12, 2, 1, rgb(253, 141, 53))
		r(12, 12, 2, 1, rgb(253, 141, 53))
	}
	return i
}

func signalTank16(kind, facing, phase, shade int) *image.RGBA {
	i := artTank(kind, facing, phase, shade)
	signalContrast(i, true)
	return i
}

func drawSignalHUD(s *ebiten.Image) {
	rect(s, 0, 0, s.Bounds().Dx()/artScale, bar, rgb(16, 23, 40))
	rect(s, 0, bar-2, s.Bounds().Dx()/artScale, 1, rgb(36, 64, 83))
	rect(s, 0, bar-1, s.Bounds().Dx()/artScale, 1, rgb(81, 120, 132))
}

func drawSignalTrail(s *ebiten.Image, b game.Shot) {
	x, y := b.Pos.X, b.Pos.Y+bar
	dx, dy := 0, 0
	switch b.Heading {
	case game.North:
		dy = 1
	case game.East:
		dx = -1
	case game.South:
		dy = -1
	case game.West:
		dx = 1
	}
	c, fade := rgb(224, 151, 68), rgb(140, 76, 62)
	if !b.Friendly {
		c, fade = rgb(229, 89, 82), rgb(119, 52, 68)
	}
	for step := 7; step >= 3; step-- {
		tone := c
		if step > 4 {
			tone = fade
		}
		if y+dy*step >= bar {
			rect(s, x+dx*step, y+dy*step, 1, 1, tone)
		}
	}
}
