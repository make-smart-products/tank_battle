package main

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/make-smart-products/tank_battle/internal/game"
)

const visualPilotLevel = "Signal Yard"

const (
	artStandard = iota
	artScout
	artArmor
	artGunner
	artP1
	artP2
)

type signalArt struct {
	tiles map[uint32]*ebiten.Image
	tanks map[[4]int]*ebiten.Image
}

var pilotArt = signalArt{
	tiles: map[uint32]*ebiten.Image{},
	tanks: map[[4]int]*ebiten.Image{},
}

func pixelBlock(dst *image.RGBA, x, y, w, h int, c color.RGBA) {
	for dy := 0; dy < h; dy++ {
		for dx := 0; dx < w; dx++ {
			dst.SetRGBA(x+dx, y+dy, c)
		}
	}
}
func artTile(bit byte, seed, wave int) *image.RGBA {
	i := image.NewRGBA(image.Rect(0, 0, 16, 16))
	r := func(x, y, w, h int, c color.RGBA) { pixelBlock(i, x, y, w, h, c) }
	dark := rgb(16, 22, 29)
	ground := rgb(30, 38, 45)
	if seed%2 == 0 {
		ground = rgb(33, 42, 47)
	}
	r(0, 0, 16, 16, ground)
	switch bit {
	case '#':
		r(0, 0, 16, 16, rgb(39, 48, 60))
		r(1, 1, 14, 13, rgb(77, 94, 104))
		r(2, 2, 12, 2, rgb(118, 135, 137))
		r(3, 4, 10, 8, rgb(68, 84, 95))
		r(4, 5, 8, 1, rgb(92, 108, 112))
		r(3, 12, 10, 1, rgb(47, 61, 69))
		for _, p := range [][2]int{{2, 5}, {13, 5}, {2, 11}, {13, 11}} {
			r(p[0], p[1], 1, 1, rgb(154, 166, 155))
		}
		r(1, 14, 14, 1, rgb(24, 32, 40))
	case '+':
		r(0, 0, 16, 16, rgb(52, 35, 40))
		for row := 0; row < 4; row++ {
			for col := -1; col < 3; col++ {
				x, y := col*8+(row%2)*4, row*4
				shade := rgb(128, 72, 54)
				if (col+row+seed)&1 == 0 {
					shade = rgb(148, 85, 60)
				}
				r(x, y+1, 7, 3, shade)
				r(x+1, y+1, 5, 1, rgb(183, 112, 73))
				r(x+3, y+3, 3, 1, rgb(97, 49, 46))
			}
		}
	case '~':
		r(0, 0, 16, 16, rgb(22, 50, 72))
		r(0, 0, 16, 1, rgb(48, 87, 103))
		for j := 0; j < 3; j++ {
			y := 3 + j*4
			for x := 0; x < 16; x++ {
				z := (x + wave*2 + seed*3 + j*5) % 16
				if z < 8 {
					r(x, y, 1, 1, rgb(43, 103, 130))
				}
				if z >= 2 && z < 5 {
					r(x, y+1, 1, 1, rgb(65, 134, 149))
				}
			}
		}
	case '^':
		r(0, 0, 16, 16, rgb(23, 58, 48))
		for _, p := range [][2]int{{3, 4}, {11, 3}, {8, 10}, {2, 12}, {13, 13}} {
			x, y := p[0], p[1]
			dx := (seed+x)%3 - 1
			r(x-2+dx, y, 5, 3, rgb(31, 78, 60))
			r(x-3+dx, y+2, 7, 2, rgb(29, 70, 55))
			r(x+dx, y-1, 1, 1, rgb(61, 110, 70))
			r(x-1+dx, y, 3, 1, rgb(49, 96, 64))
			r(x+dx, y+4, 1, 1, rgb(19, 44, 47))
		}
	case '=':
		r(0, 0, 16, 16, rgb(58, 106, 124))
		r(0, 0, 16, 1, rgb(99, 150, 158))
		for k := 0; k < 8; k++ {
			r(3+k, 3+k/2, 1, 1, rgb(138, 190, 184))
		}
		r(2, 12, 7, 1, rgb(79, 132, 145))
	case 'B':
		r(1, 2, 14, 13, dark)
		r(2, 3, 12, 11, rgb(74, 61, 53))
		r(2, 11, 12, 2, rgb(136, 115, 67))
		r(3, 8, 10, 2, rgb(169, 139, 77))
		r(7, 3, 2, 8, rgb(247, 225, 157))
		r(8, 3, 5, 3, rgb(250, 182, 71))
		r(5, 8, 6, 2, rgb(245, 204, 97))
		r(7, 6, 2, 6, rgb(255, 230, 152))
	default:
		r(0, 15, 16, 1, rgb(29, 35, 40))
		r((seed*3+2)%13, 4+seed*2, 2, 1, rgb(42, 53, 57))
	}
	return i
}

var tankGlyphs = [6][]string{
	// Standard: blunt hull and central turret.
	{"      ll", "      ll", "  TT  ll TT", "  TTbbbbTTT", "  TTbhhbTTT", "  TTbhhbTTT", "  TTbbbbTTT", "  TTbssbTTT", "  TTbbbbTTT", "  TTT  TTT"},
	// Scout: slim pointed prow, open lower hull.
	{"      ll", "      ll", "     llll", "   TTbhbTT", "   TTbhbTT", "   TTbsbTT", "   TTbblTT", "   TT l TT", "    T   T"},
	// Armor: broad skirts and double reinforced armour plates.
	{"      ll", "      ll", " TTbbbbbbTTT", " TTlbbbbblTT", " TTbhhhhbTT", " TTbhsshbTT", " TTbhhhhbTT", " TTlbbbbblTT", " TTbbbbbbTTT", " TTT    TTT"},
	// Gunner: twin barrels and wide forward shoulders.
	{"    l   l", "    l   l", "    l   l", "  TTblll bTT", "  TTbhhhhbTT", "  TTbshhsbTT", "   TbbbbbTT", "   TbssbbTT", "   TT b TT"},
	// P1: visible chevron and straight track skirts.
	{"      ll", "      ll", "  TT  ll TT", "  TTbbbbTTT", "  TTbshbTTT", "  TTshhsTTT", "  TTbbbbTTT", "  TTbssbTTT", "  TTbbbbTTT", "  TT    TT"},
	// P2: staggered shoulders and a double mark.
	{"      ll", "      ll", "     llll", "  TTbbbbTTT", "  TThbbhTTT", "  TThbbhTTT", "  TTbbbbTTT", "   TbssbTT", "   TbssbTT", "   TT  TT"},
}

var tankPaint = [6][3]color.RGBA{
	{rgb(181, 83, 66), rgb(250, 145, 108), rgb(92, 46, 41)},
	{rgb(167, 128, 52), rgb(253, 208, 95), rgb(87, 66, 45)},
	{rgb(129, 99, 174), rgb(206, 174, 244), rgb(67, 52, 101)},
	{rgb(165, 67, 108), rgb(250, 121, 163), rgb(88, 47, 74)},
	{rgb(56, 146, 124), rgb(132, 247, 191), rgb(33, 79, 77)},
	{rgb(56, 110, 183), rgb(135, 202, 255), rgb(33, 55, 104)},
}

func artTank(kind, facing, phase, shade int) *image.RGBA {
	i := image.NewRGBA(image.Rect(0, 0, 15, 15))
	glyph := tankGlyphs[kind]
	pal := tankPaint[kind]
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
	put := func(x, y int, c color.RGBA) { x, y = orient(x, y); i.SetRGBA(x, y, c) }
	// One-pixel neutral edge follows the actual outline, not a solid box.
	for y, row := range glyph {
		for x, c := range row {
			if c != ' ' {
				for _, o := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
					put(x+1+o[0], y+2+o[1], rgb(13, 19, 28))
				}
			}
		}
	}
	for y, row := range glyph {
		for x, c := range row {
			p := pal[0]
			switch c {
			case ' ':
				continue
			case 'T':
				p = rgb(30, 37, 47)
				if (y+phase)%3 == 0 {
					p = rgb(86, 98, 105)
				}
			case 'l':
				p = pal[1]
			case 'h':
				p = rgb(224, 229, 190)
			case 's':
				p = pal[2]
				if kind >= artP1 {
					p = pal[1]
				}
			}
			if shade != 0 && c != 'T' {
				p.R = uint8(uint16(p.R) * 7 / 8)
				p.G = uint8(uint16(p.G) * 7 / 8)
				p.B = uint8(uint16(p.B) * 7 / 8)
			}
			put(x+1, y+2, p)
		}
	}
	return i
}

func drawArtImage(s, tile *ebiten.Image, x, y int) {
	o := ebiten.DrawImageOptions{}
	o.GeoM.Scale(artScale, artScale)
	o.GeoM.Translate(float64(x*artScale), float64(y*artScale))
	s.DrawImage(tile, &o)
}
func (a *signalArt) cell(s *ebiten.Image, bit byte, col, row, tick int) {
	seed := (col*11 + row*7) % 4
	wave := 0
	if bit == '~' {
		wave = (tick / 10) % 4
	}
	key := uint32(bit)*16 + uint32(seed*4+wave)
	if a.tiles[key] == nil {
		a.tiles[key] = ebiten.NewImageFromImage(signalTile16(bit, seed, wave))
	}
	drawArtImage(s, a.tiles[key], col*game.Cell, row*game.Cell+bar)
}
func (a *signalArt) tank(s *ebiten.Image, t game.Tank, kind int, inForest bool) {
	axis := t.Pos.Y
	if t.Facing == game.East || t.Facing == game.West {
		axis = t.Pos.X
	}
	phase := axis / 2 % 3
	shade := 0
	if inForest {
		shade = 1
	}
	key := [4]int{kind, int(t.Facing), phase, shade}
	if a.tanks[key] == nil {
		a.tanks[key] = ebiten.NewImageFromImage(signalTank16(key[0], key[1], key[2], key[3]))
	}
	drawArtImage(s, a.tanks[key], t.Pos.X-7, t.Pos.Y+bar-7)
}
func (a *signalArt) shot(s *ebiten.Image, b game.Shot) {
	drawSignalTrail(s, b)
	x, y := b.Pos.X, b.Pos.Y+bar
	rect(s, x-2, y-2, 5, 5, rgb(17, 22, 31))
	c := rgb(255, 223, 142)
	if !b.Friendly {
		c = rgb(255, 131, 103)
	}
	rect(s, x-1, y-1, 3, 3, c)
	rect(s, x, y, 1, 1, rgb(255, 250, 210))
}
