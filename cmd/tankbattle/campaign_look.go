package main

import (
	"image"
	"image/color"
)

type landscape uint8

const (
	yardNight landscape = iota
	furnace
	river
	winter
	woodland
	depot
)

var campaignLooks = [35]landscape{
	furnace, depot, yardNight, yardNight, depot,
	river, depot, furnace, depot, furnace,
	woodland, river, furnace, winter, woodland,
	furnace, river, yardNight, winter, furnace,
	depot, yardNight, river, furnace, depot,
	furnace, river, woodland, river, depot,
	woodland, winter, depot, yardNight, yardNight,
}
var lookNames = [6]string{"night", "foundry", "river", "winter", "woodland", "depot"}

type colorscape struct{ floor, steel, brick, water, foliage, ice, paint color.RGBA }

var landColors = [6]colorscape{
	{},
	{rgb(67, 49, 42), rgb(83, 83, 78), rgb(186, 93, 55), rgb(27, 100, 117), rgb(77, 98, 45), rgb(103, 155, 174), rgb(135, 103, 65)},
	{rgb(31, 60, 66), rgb(62, 105, 111), rgb(149, 78, 60), rgb(23, 119, 148), rgb(62, 136, 91), rgb(92, 165, 180), rgb(73, 124, 117)},
	{rgb(76, 91, 112), rgb(86, 131, 153), rgb(171, 98, 82), rgb(36, 95, 138), rgb(59, 101, 98), rgb(132, 192, 208), rgb(148, 181, 191)},
	{rgb(39, 62, 49), rgb(72, 97, 87), rgb(151, 87, 53), rgb(37, 112, 120), rgb(71, 138, 62), rgb(96, 154, 157), rgb(112, 133, 74)},
	{rgb(59, 57, 71), rgb(89, 100, 125), rgb(177, 89, 70), rgb(39, 98, 141), rgb(57, 103, 69), rgb(99, 153, 182), rgb(124, 111, 130)},
}

func mapLook(index int) landscape {
	if index < 0 || index >= len(campaignLooks) {
		return depot
	}
	return campaignLooks[index]
}

func terrainPalette(i *image.RGBA, k yardKey) {
	if k.look == yardNight || k.material == 'B' {
		return
	}
	colors := landColors[k.look]
	base, amount := colors.floor, 57
	switch k.material {
	case '#':
		base, amount = colors.steel, 48
	case '+':
		base, amount = colors.brick, 46
	case '~':
		base, amount = colors.water, 49
	case '^':
		base, amount = colors.foliage, 51
	case '=':
		base, amount = colors.ice, 60
	}
	for y := 0; y < 32; y++ {
		for x := 0; x < 32; x++ {
			c := i.RGBAAt(x, y)
			l := (int(c.R)*3 + int(c.G)*6 + int(c.B)) / 10
			multiplier := min(145, max(48, 50+l*85/110))
			shifted := rgb(uint8(min(255, int(base.R)*multiplier/100)), uint8(min(255, int(base.G)*multiplier/100)), uint8(min(255, int(base.B)*multiplier/100)))
			i.SetRGBA(x, y, blendRGB(c, shifted, amount))
		}
	}
	if k.material != '.' {
		return
	}
	r := func(x, y, w, h int, c color.RGBA) { pixelBlock(i, x, y, w, h, c) }
	switch k.look {
	case furnace:
		if k.seed%3 == 0 {
			for x := 5; x < 28; x += 5 {
				r(x, 24, 3, 1, shadeRGB(colors.paint, 70))
			}
			r(4, 27, 24, 1, shadeRGB(colors.floor, 69))
		}
	case river:
		if k.seed%3 == 0 {
			r(4, 23, 11, 2, shadeRGB(colors.paint, 66))
			r(5, 25, 7, 1, shadeRGB(colors.floor, 78))
		}
	case winter:
		for n := 0; n < 8; n++ {
			x := (n*19+k.seed*7)%28 + 2
			y := (n*13+k.seed*3)%24 + 4
			r(x, y, 2, 1, shadeRGB(colors.paint, 67+n%3*6))
		}
	case woodland:
		for n := 0; n < 5; n++ {
			x := (n*13+k.seed*5)%27 + 2
			y := (n*7+k.seed)%23 + 6
			r(x, y, 3, 1, shadeRGB(colors.paint, 56))
			r(x+1, y+1, 1, 1, shadeRGB(colors.paint, 67))
		}
	case depot:
		if k.seed == 0 || k.seed == 4 {
			r(11, 20, 11, 5, shadeRGB(colors.floor, 69))
			for x := 13; x < 22; x += 3 {
				r(x, 21, 1, 3, shadeRGB(colors.paint, 76))
			}
		}
	}
}
