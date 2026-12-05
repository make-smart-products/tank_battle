//go:build artcapture

package main

import (
	"fmt"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/make-smart-products/tank_battle/internal/game"
	"github.com/make-smart-products/tank_battle/internal/presentation"
	"image"
	"image/color"
	"image/color/palette"
	"image/draw"
	"image/gif"
	"os"
	"path/filepath"
	"sort"
)

func (a *app) captureYardMotion(dir string) error {
	c, err := game.NewCoopCampaign(a.levels)
	if err != nil {
		return err
	}
	for c.Index < c.Count() && a.levels[c.Index].Name != visualPilotLevel {
		c.Index++
	}
	if c.Index >= c.Count() {
		return fmt.Errorf("missing pilot level")
	}
	c.Retry()
	twin := *a
	twin.menu, twin.records, twin.settings, twin.selectLevel = false, false, false, false
	twin.effects = nil
	twin.audio = soundboard{}
	twin.campaign = c
	w, h := twin.Layout(0, 0)
	all := []*image.RGBA{}
	bins := map[uint32]int{}
	frame := ebiten.NewImage(w, h)
	defer frame.Dispose()
	start, peak := c.World.Player.Pos, 0
	flashes, impacts, changed := 0, 0, 0
	var hero *image.RGBA
	for tick := 0; tick < 144; tick++ {
		f := before(c.World)
		d1, d2 := game.Stay, game.Stay
		if tick < 24 {
			d1 = game.West
			d2 = game.East
		} else if tick < 55 {
			d1 = game.North
			d2 = game.North
		} else if tick < 82 {
			d1 = game.East
			d2 = game.West
		} else if tick < 115 {
			d1 = game.North
			d2 = game.North
		} else {
			d1 = game.West
			d2 = game.East
		}
		c.World.StepCoop(game.Input{Move: d1, Fire: true}, game.Input{Move: d2, Fire: true})
		twin.after(f)
		if c.World.Tick == f.tick || c.World.Status != game.Playing {
			break
		}
		for _, p := range twin.effects {
			if p.age == 0 {
				if p.cue == presentation.Fire {
					flashes++
				}
				if p.cue == presentation.Impact || p.cue == presentation.Blast {
					impacts++
				}
			}
		}
		if tick%4 != 0 {
			continue
		}
		twin.drawFrame(frame, true)
		i := image.NewRGBA(image.Rect(0, 0, w, h))
		frame.ReadPixels(i.Pix)
		if c.World.Player.Pos != start {
			changed++
		}
		lightCount := 0
		for _, p := range twin.effects {
			if _, op := lightAction(p); op > 0 {
				lightCount++
			}
		}
		if lightCount > peak {
			hero = i
			peak = lightCount
		}
		for n := 0; n < len(i.Pix); n += 16 {
			q := i.Pix[n : n+3]
			key := uint32(q[0]>>3)<<10 | uint32(q[1]>>3)<<5 | uint32(q[2]>>3)
			bins[key]++
		}
		all = append(all, i)
		if c.World.Status != game.Playing && tick > 45 {
			break
		}
	}
	if len(all) < 19 || flashes == 0 || changed < 4 || hero == nil {
		return fmt.Errorf("motion sample incomplete: frames=%d flashes=%d changed=%d", len(all), flashes, changed)
	}
	keys := make([]uint32, 0, len(bins))
	for k := range bins {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if bins[keys[i]] == bins[keys[j]] {
			return keys[i] < keys[j]
		}
		return bins[keys[i]] > bins[keys[j]]
	})
	var colors color.Palette
	for _, k := range keys[:min(256, len(keys))] {
		colors = append(colors, rgb(uint8((k>>10)*8+3), uint8(((k>>5)&31)*8+3), uint8((k&31)*8+3)))
	}
	if len(colors) < 2 {
		colors = palette.Plan9
	}
	movie := gif.GIF{LoopCount: 0}
	for _, i := range all {
		f := image.NewPaletted(i.Bounds(), colors)
		draw.Draw(f, f.Bounds(), i, image.Point{}, draw.Src)
		movie.Image = append(movie.Image, f)
		movie.Delay = append(movie.Delay, 8)
	}
	out, err := os.OpenFile(filepath.Join(dir, "Signal-Yard-Gameplay.gif"), os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	err = gif.EncodeAll(out, &movie)
	cerr := out.Close()
	if err != nil {
		return err
	}
	if cerr != nil {
		return cerr
	}
	if err = writeArtPNG(filepath.Join(dir, "Signal-Yard-Action.png"), hero); err != nil {
		return err
	}
	fmt.Printf("MOTION PASS frames=%d flashes=%d impacts=%d movement_frames=%d peak_lights=%d\n", len(all), flashes, impacts, changed, peak)
	return nil
}
