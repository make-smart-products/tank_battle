package main

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/make-smart-products/tank_battle/internal/game"
	"github.com/make-smart-products/tank_battle/internal/presentation"
	"image"
	"image/color"
)

const haloSize = 96

var actionGlow, actionShadow *ebiten.Image

func radialRaster(size, rx, ry int, tint color.RGBA, cap int) *image.RGBA {
	i := image.NewRGBA(image.Rect(0, 0, size, size))
	cx, cy := size/2, size/2
	n := rx * rx * ry * ry
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dx, dy := x-cx, y-cy
			d := dx*dx*ry*ry + dy*dy*rx*rx
			if d >= n {
				continue
			}
			a := (n - d) * cap / n
			a = a * a / cap
			i.SetRGBA(x, y, color.RGBA{uint8(int(tint.R) * a / 255), uint8(int(tint.G) * a / 255), uint8(int(tint.B) * a / 255), uint8(a)})
		}
	}
	return i
}

func lightAction(p particle) (size, opacity float64) {
	switch p.cue {
	case presentation.Fire:
		if p.age >= 6 {
			return 0, 0
		}
		return .65, float64(6-p.age) / 6
	case presentation.Impact:
		if p.age >= 12 {
			return 0, 0
		}
		return .72 + float64(p.age)*.02, float64(12-p.age) / 14
	case presentation.Blast:
		if p.age >= 15 {
			return 0, 0
		}
		return 1 + float64(p.age)*.024, float64(15-p.age) / 16
	}
	return 0, 0
}

func drawActionLights(s *ebiten.Image, events []particle) {
	if len(events) == 0 {
		return
	}
	if actionGlow == nil {
		actionGlow = ebiten.NewImageFromImage(radialRaster(haloSize, 46, 39, rgb(255, 169, 75), 150))
	}
	for _, p := range events {
		scale, opacity := lightAction(p)
		if opacity == 0 {
			continue
		}
		o := ebiten.DrawImageOptions{Blend: ebiten.BlendLighter, Filter: ebiten.FilterNearest}
		o.ColorScale.ScaleAlpha(float32(opacity))
		o.GeoM.Scale(scale, scale)
		o.GeoM.Translate(float64(p.p.X*artScale)-haloSize*scale/2, float64((p.p.Y+bar)*artScale)-haloSize*scale/2)
		s.DrawImage(actionGlow, &o)
	}
}

func drawChassisShadow(s *ebiten.Image, t game.Tank, kind int, forest bool) {
	if actionShadow == nil {
		actionShadow = ebiten.NewImageFromImage(radialRaster(44, 20, 16, rgb(2, 7, 13), 210))
	}
	o := ebiten.DrawImageOptions{Filter: ebiten.FilterNearest}
	o.GeoM.Translate(float64(t.Pos.X*artScale-19), float64((t.Pos.Y+bar)*artScale-14))
	s.DrawImage(actionShadow, &o)
	drawArcadeTank(s, t, kind, forest)
}

func drawActionSparks(s *ebiten.Image, events []particle) {
	rays := [8][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {-1, 1}, {1, -1}, {-1, -1}}
	for _, p := range events {
		_, opacity := lightAction(p)
		if opacity > 0 && p.age < 5 {
			x, y := p.p.X, p.p.Y+bar
			rect(s, x-1, y-1, 3, 3, rgb(255, 231, 162))
			rect(s, x, y, 1, 1, rgb(255, 249, 219))
		}
		n := len(rays)
		if p.cue == presentation.Fire {
			n = 4
			if p.age > 5 {
				continue
			}
		}
		for j, r := range rays[:n] {
			speed := 1 + (j+int(p.cue))%3
			dist := 1 + p.age*speed/4
			c := rgb(255, 202, 113)
			if p.age > 10 {
				c = rgb(199, 101, 69)
			}
			if p.age > 17 {
				c = rgb(114, 77, 74)
			}
			x := p.p.X + r[0]*dist
			y := p.p.Y + bar + r[1]*dist + p.age*p.age/145
			if y >= bar {
				rect(s, x, y, 1, 1, c)
			}
		}
	}
}
