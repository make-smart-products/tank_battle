//go:build artcapture

package main

import (
	"crypto/sha256"
	"fmt"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/make-smart-products/tank_battle/internal/game"
	"image"
	"path/filepath"
)

func (a *app) renderCampaignSurvey(dir string) error {
	levels := a.levels
	if len(levels) != 35 {
		return fmt.Errorf("invalid campaign size")
	}
	names := map[int]string{0: "01-Foundry", 3: "04-Signal-Yard", 12: "13-Silos", 13: "14-Ice-Basin", 14: "15-Cedar-Pass", 28: "29-Iron-Lagoon", 34: "35-Last-Signal"}
	hashes := map[[32]byte]bool{}
	looks := map[landscape]bool{}
	w, h := a.Layout(0, 0)
	frame := ebiten.NewImage(w, h)
	defer frame.Dispose()
	for mode := 0; mode < 2; mode++ {
		for n := 0; n < len(levels); n++ {
			c, err := game.NewCampaign(levels)
			if mode == 1 {
				c, err = game.NewCoopCampaign(levels)
			}
			if err != nil {
				return err
			}
			c.Index = n
			c.Retry()
			copy := *a
			copy.menu, copy.records, copy.settings, copy.selectLevel = false, false, false, false
			copy.effects = nil
			copy.campaign = c
			copy.drawFrame(frame, true)
			im := image.NewRGBA(image.Rect(0, 0, w, h))
			frame.ReadPixels(im.Pix)
			sum := sha256.Sum256(im.Pix)
			if hashes[sum] || c.World.Tick != 0 || c.World.Status != game.Playing {
				return fmt.Errorf("invalid render %d mode %d", n+1, mode)
			}
			hashes[sum] = true
			looks[mapLook(n)] = true
			if f, ok := names[n]; mode == 1 && ok {
				out := image.NewRGBA(image.Rect(0, 0, w*2, h*2))
				for y := 0; y < h*2; y++ {
					for x := 0; x < w*2; x++ {
						out.SetRGBA(x, y, im.RGBAAt(x/2, y/2))
					}
				}
				if err := writeArtPNG(filepath.Join(dir, f+".png"), out); err != nil {
					return err
				}
			}
			fmt.Printf("RENDER mode=%d map=%02d look=%s sha=%x\n", mode, n+1, lookNames[mapLook(n)], sum)
		}
	}
	if len(looks) != 6 {
		return fmt.Errorf("missing palette")
	}
	fmt.Printf("CAMPAIGN_VISUAL_PASS frames=%d palettes=%d cached_tiles=%d\n", len(hashes), len(looks), len(yardAtlas))
	return nil
}
