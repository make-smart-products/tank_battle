package main

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/make-smart-products/tank_battle/internal/game"
	"image"
	"image/color"
)

type yardKey struct {
	look                             landscape
	tx, ty, fixture                  int
	lit                              bool
	material                         byte
	seed, light, shadow, paint, wave int
}

var yardAtlas = map[yardKey]*ebiten.Image{}

func yardWall(b byte) bool { return b == '#' || b == '+' }
func yardCell(w *game.World, x, y int) byte {
	if y < 0 || y >= len(w.Tiles) || x < 0 || x >= len(w.Tiles[y]) {
		return '#'
	}
	return w.Tiles[y][x]
}
func yardDist(x, y, px, py int) int { dx, dy := x-px, y-py; return dx*dx + dy*dy }
func keyYard(w *game.World, b byte, x, y, t int) yardKey {
	k := yardKey{material: b, seed: (x*11 + y*7) % 7}
	for _, l := range yardLamps {
		if yardDist(x*32+16, y*32+16, l.x*32+16, l.y*32+25) <= (l.radius+30)*(l.radius+30) {
			k.tx, k.ty, k.lit = x, y, true
		}
		if l.x == x && l.y == y {
			k.fixture = 2
			if l.warm {
				k.fixture = 1
			}
		}
	}
	for _, p := range [][2]int{{3, 3}, {11, 4}, {11, 10}, {4, 10}} {
		d := yardDist(x, y, p[0], p[1])
		level := 0
		if d <= 10 {
			level = 1
		}
		if d <= 4 {
			level = 2
		}
		if d <= 1 {
			level = 3
		}
		if level > k.light {
			k.light = level
		}
	}
	if b == '.' || b == '^' || b == '=' {
		if yardWall(yardCell(w, x, y-1)) {
			k.shadow |= 1
		}
		if yardWall(yardCell(w, x-1, y)) {
			k.shadow |= 2
		}
	}
	if b == '.' {
		if x == 7 && y > 0 && y < 12 {
			k.paint = 1
		}
		if x > 0 && y > 0 && x%5 == 2 && y%4 == 1 {
			k.paint = 2
		}
		if (x == 1 || x == 13) && y%3 == 1 {
			k.paint = 3
		}
	}
	if b == '~' {
		k.wave = (t / 8) % 8
	}
	if b == 'B' {
		k.wave = (t / 12) % 4
	}
	return k
}
func drawNightYard(s *ebiten.Image, w *game.World, b byte, x, y, t int, look landscape) {
	k := keyYard(w, b, x, y, t)
	k.look = look
	if look != yardNight {
		k.tx, k.ty, k.fixture, k.lit, k.light = 0, 0, 0, false, 0
	}
	if len(yardAtlas) >= 8192 {
		for stale, img := range yardAtlas {
			img.Dispose()
			delete(yardAtlas, stale)
		}
	}
	if yardAtlas[k] == nil {
		yardAtlas[k] = ebiten.NewImageFromImage(paintNightYard(k))
	}
	o := ebiten.DrawImageOptions{Filter: ebiten.FilterNearest}
	o.GeoM.Translate(float64(x*game.Cell*artScale), float64((y*game.Cell+bar)*artScale))
	s.DrawImage(yardAtlas[k], &o)
}
func paintNightYard(k yardKey) *image.RGBA {
	i := image.NewRGBA(image.Rect(0, 0, 32, 32))
	r := func(x, y, w, h int, c color.RGBA) { pixelBlock(i, x, y, w, h, c) }
	spec := func(c color.RGBA, pct int) color.RGBA { return blendRGB(c, rgb(225, 163, 87), pct) }
	r(0, 0, 32, 32, rgb(24, 33, 48))
	switch k.material {
	case '#':
		r(0, 0, 32, 32, rgb(17, 29, 47))
		r(1, 1, 30, 20, rgb(51, 84, 101))
		r(2, 2, 28, 4, rgb(123, 170, 175))
		r(3, 6, 26, 13, rgb(69, 110, 125))
		r(4, 7, 24, 1, rgb(92, 139, 151))
		r(5, 9, 22, 8, rgb(35, 59, 80))
		for x := 7; x < 26; x += 4 {
			r(x, 10, 2, 5, rgb(60, 101, 116))
			r(x, 10, 1, 4, rgb(93, 150, 157))
		}
		r(1, 21, 30, 8, rgb(32, 58, 77))
		r(2, 21, 28, 1, rgb(70, 111, 126))
		r(2, 28, 28, 1, rgb(19, 33, 50))
		for _, p := range [][2]int{{3, 4}, {27, 4}, {3, 24}, {27, 24}} {
			r(p[0], p[1], 2, 2, rgb(165, 195, 181))
			r(p[0]+1, p[1]+1, 1, 1, rgb(55, 89, 102))
		}
		if k.seed%3 == 0 {
			r(12, 24, 8, 2, rgb(35, 82, 92))
			r(13, 24, 6, 1, rgb(104, 215, 199))
		}
	case '+':
		r(0, 0, 32, 32, rgb(52, 28, 43))
		for row := 0; row < 4; row++ {
			for q := -1; q < 3; q++ {
				x, y := q*16+(row%2)*8, row*8
				mid := rgb(162, 75, 50)
				if (q+row+k.seed)&1 == 0 {
					mid = rgb(148, 66, 50)
				}
				r(x+1, y+1, 15, 6, mid)
				r(x+2, y+1, 13, 1, rgb(226, 131, 77))
				r(x+1, y+6, 15, 1, rgb(98, 44, 44))
				r(x+1, y+2, 1, 4, rgb(185, 92, 55))
				r(x+3+(k.seed*3+row)%8, y+4, 2, 1, rgb(121, 59, 47))
			}
		}
	case '~':
		r(0, 0, 32, 32, rgb(12, 48, 71))
		for y := 0; y < 32; y++ {
			for x := 0; x < 32; x++ {
				n := (x + 2*y + k.seed*5 + k.wave*3) % 37
				if n < 10 {
					r(x, y, 1, 1, rgb(16, 73, 96))
				}
				if n > 29 && y%5 < 2 {
					r(x, y, 1, 1, rgb(31, 104, 123))
				}
			}
		}
		for row := 0; row < 5; row++ {
			x := (row*13 + k.wave*4 + k.seed*5) % 25
			y := 4 + row*6
			r(x, y, 7, 1, rgb(51, 154, 165))
			r(x+1, y, 3, 1, rgb(122, 235, 220))
			r(x+2, y+1, 4, 1, rgb(27, 113, 141))
			r(x+3, y+2, 1, 1, rgb(49, 172, 182))
		}
	case '^':
		back := tileArcade('^', k.seed%4, 0)
		for y := 0; y < 32; y++ {
			for x := 0; x < 32; x++ {
				i.SetRGBA(x, y, blendRGB(back.RGBAAt(x, y), rgb(7, 44, 44), 18))
			}
		}
		for n := 0; n < 9; n++ {
			x := (n*11 + k.seed*3) % 28
			y := (n*7 + k.seed*4) % 29
			r(x, y, 4, 1, rgb(88, 137, 94))
			r(x+1, y+1, 2, 1, rgb(120, 158, 98))
		}
	case '=':
		r(0, 0, 32, 32, rgb(53, 112, 136))
		for y := 1; y < 28; y += 8 {
			for x := 2; x < 24; x += 6 {
				r(x, y+(x+k.seed)%4, 4, 1, rgb(113, 171, 181))
			}
		}
	case 'B':
		r(2, 5, 28, 24, rgb(25, 39, 53))
		r(4, 5, 24, 4, rgb(103, 128, 130))
		r(5, 9, 22, 17, rgb(51, 70, 78))
		r(7, 12, 18, 11, rgb(32, 48, 57))
		r(8, 21, 16, 2, rgb(172, 102, 60))
		r(14, 7, 2, 15, rgb(252, 224, 158))
		r(16, 8, 8, 5, rgb(246, 167, 69))
		r(11, 18, 9, 3, rgb(254, 214, 106))
		c := blendRGB(rgb(204, 83, 35), rgb(255, 221, 118), k.wave*22)
		r(5, 25, 4, 2, c)
		r(23, 25, 4, 2, c)
	default:
		floor := rgb(27, 39, 54)
		if !k.lit {
			floor = spec(floor, k.light*3)
		}
		r(0, 0, 32, 32, floor)
		r(0, 0, 32, 1, shadeRGB(floor, 72))
		r(0, 1, 1, 31, shadeRGB(floor, 74))
		if k.shadow&1 != 0 {
			for y := 0; y < 8; y++ {
				r(0, y, 32, 1, shadeRGB(floor, 56+y*5))
			}
		}
		if k.shadow&2 != 0 {
			for x := 0; x < 6; x++ {
				r(x, 0, 1, 32, shadeRGB(floor, 60+x*6))
			}
		}
		for n := 0; n < 14; n++ {
			x := (3+n*17+k.seed*5)%29 + 2
			y := (n*11+k.seed*3)%28 + 2
			if x > 6 && y > 8 {
				r(x, y, n%2+1, 1, shadeRGB(floor, 82+n%5*8))
			}
		}
		if k.paint == 1 {
			r(15, 5, 2, 16, spec(rgb(75, 94, 96), k.light*4))
			r(16, 8, 1, 8, rgb(101, 113, 102))
		}
		if k.paint == 2 {
			r(18, 20, 10, 6, rgb(20, 32, 41))
			r(18, 20, 10, 1, rgb(70, 91, 94))
			for x := 20; x < 27; x += 2 {
				r(x, 22, 1, 3, rgb(74, 88, 89))
			}
		}
		if k.paint == 3 {
			for x := 3; x < 27; x++ {
				if (x/4)%2 == 0 {
					r(x, 26, 1, 2, spec(rgb(95, 91, 64), k.light*4))
				}
			}
		}
	}
	applyYardLights(i, k)
	terrainPalette(i, k)
	return i
}

func nightHUD(s *ebiten.Image, p1, p2, level, total, foes int, coop bool) {
	w := s.Bounds().Dx() / artScale
	rect(s, 0, 0, w, bar, rgb(12, 24, 39))
	rect(s, 0, bar-2, w, 1, rgb(57, 98, 112))
	rect(s, 0, bar-1, w, 1, rgb(102, 157, 163))
	rect(s, 0, 0, 2, bar-2, rgb(77, 145, 154))
	rect(s, w-75, 5, 66, 2, rgb(40, 61, 74))
	rect(s, w-75, 5, 66*level/total, 2, rgb(203, 158, 88))
	for n := 0; n < min(p1, 6); n++ {
		rect(s, w-75+n*5, 12, 3, 2, rgb(81, 222, 171))
	}
	if coop {
		for n := 0; n < min(p2, 6); n++ {
			rect(s, w-42+n*5, 12, 3, 2, rgb(108, 181, 241))
		}
	}
	_ = foes
}

// Each lamp sits on a real wall tile and lights nearby floor across tile boundaries.
type yardLamp struct {
	x, y, radius int
	warm         bool
}

var yardLamps = []yardLamp{{3, 2, 76, true}, {11, 4, 82, true}, {3, 8, 76, false}, {11, 6, 76, false}, {7, 12, 80, true}}

func yardLight(px, py int) (warm, cold int) {
	for _, l := range yardLamps {
		lx, ly := l.x*32+16, l.y*32+25
		if l.y == 12 {
			ly = l.y*32 + 5
		}
		d := yardDist(px, py, lx, ly)
		if d >= l.radius*l.radius {
			continue
		}
		power := ((l.radius*l.radius - d) * 40) / (l.radius * l.radius)
		power = power * power / 40
		if l.warm {
			warm = max(warm, power)
		} else {
			cold = max(cold, power)
		}
	}
	return
}
func applyYardLights(i *image.RGBA, k yardKey) {
	if !k.lit {
		return
	}
	for y := 0; y < 32; y++ {
		for x := 0; x < 32; x++ {
			a, b := yardLight(k.tx*32+x, k.ty*32+y)
			if a+b == 0 {
				continue
			}
			c := i.RGBAAt(x, y)
			c = blendRGB(c, rgb(147, 94, 46), a)
			c = blendRGB(c, rgb(51, 137, 145), b)
			if k.material == '~' && (y+k.wave)%5 == 0 {
				c = blendRGB(c, rgb(132, 228, 213), min(b*2, 46))
			}
			i.SetRGBA(x, y, c)
		}
	}
	if k.fixture > 0 && yardWall(k.material) {
		y := 25
		if k.ty == 12 {
			y = 4
		}
		core, edge := rgb(255, 231, 162), rgb(190, 110, 51)
		if k.fixture == 2 {
			core, edge = rgb(186, 255, 235), rgb(63, 157, 163)
		}
		pixelBlock(i, 9, y-2, 14, 5, rgb(19, 25, 33))
		pixelBlock(i, 10, y-1, 12, 3, edge)
		pixelBlock(i, 12, y, 8, 1, core)
	}
}
