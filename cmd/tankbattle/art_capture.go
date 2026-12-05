//go:build artcapture

package main

import (
	"fmt"
	"image"
	"image/png"
	"log"
	"os"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/make-smart-products/tank_battle/internal/game"
)

func (a *app) captureSignalArt() {
	if dir := os.Getenv("TANK_CAMPAIGN_SURVEY"); dir != "" {
		if a.draws == 0 {
			if err := a.renderCampaignSurvey(dir); err != nil {
				log.Fatal(err)
			}
		}
		return
	}
	if motion := os.Getenv("TANK_YARD_MOTION_CAPTURE"); motion != "" {
		if a.draws == 0 {
			if err := a.captureYardMotion(motion); err != nil {
				log.Fatal(err)
			}
		}
		return
	}
	dir := os.Getenv("TANK_ART_CAPTURE_DIR")
	if a.draws != 0 || dir == "" {
		return
	}
	campaign, err := game.NewCoopCampaign(a.levels)
	if err != nil {
		log.Fatal(err)
	}
	for campaign.Index < campaign.Count() && a.levels[campaign.Index].Name != visualPilotLevel {
		campaign.Index++
	}
	if campaign.Index == campaign.Count() {
		log.Fatal("Signal Yard not found")
	}
	campaign.Retry()
	// Deterministic synthetic snapshot: real level, initial co-op positions,
	// plus neutral sample shots to compare rendering only. No simulation or save.
	campaign.World.Shots = []game.Shot{
		{Pos: game.Point{X: 104, Y: 153}, Friendly: true, Heading: game.North},
		{Pos: game.Point{X: 168, Y: 143}, Heading: game.South},
	}
	paired := *a
	paired.menu, paired.records, paired.settings, paired.selectLevel = false, false, false, false
	paired.effects = nil
	paired.campaign = campaign
	w, h := paired.Layout(0, 0)
	for _, v := range []struct {
		name string
		art  bool
	}{{"01-Signal-Yard-Arcade2x.png", false}, {"02-Signal-Yard-Night.png", true}} {
		frame := ebiten.NewImage(w, h)
		paired.spritePreviewOff = false
		paired.nightPreviewOff = !v.art
		paired.drawFrame(frame, true)
		rgba := image.NewRGBA(image.Rect(0, 0, w, h))
		frame.ReadPixels(rgba.Pix)
		frame.Dispose()
		full := image.NewRGBA(image.Rect(0, 0, w*2, h*2))
		for y := 0; y < h*2; y++ {
			for x := 0; x < w*2; x++ {
				full.SetRGBA(x, y, rgba.RGBAAt(x/2, y/2))
			}
		}
		if err := writeArtPNG(filepath.Join(dir, v.name), full); err != nil {
			log.Fatal(err)
		}
	}

	fmt.Printf("Signal Yard paired capture: %dx%d same 4x gameplay scale; exact same in-memory World and camera\n", w*2, h*2)
}

func writeArtPNG(path string, i image.Image) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	err = png.Encode(f, i)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	return closeErr
}

func captureReliefSheet(dir string) {
	sheet := image.NewRGBA(image.Rect(0, 0, 756, 238))
	pixelBlock(sheet, 0, 0, 756, 238, rgb(20, 28, 42))
	for row := 0; row < 2; row++ {
		for slot, kind := range []int{artP1, artP2, artStandard, artScout, artArmor, artGunner} {
			px, py := slot*126+13, row*119+9
			pixelBlock(sheet, px, py, 100, 100, rgb(39, 51, 67))
			spr := tankRelief(kind, int(game.North), 0, 0)
			scale := 6
			if row == 1 {
				spr = tankArcade(kind, int(game.North), 0, 0)
				scale = 3
			}
			for y := 0; y < spr.Bounds().Dy(); y++ {
				for x := 0; x < spr.Bounds().Dx(); x++ {
					c := spr.RGBAAt(x, y)
					if c.A != 0 {
						pixelBlock(sheet, px+5+x*scale, py+5+y*scale, scale, scale, c)
					}
				}
			}
		}
	}
	if err := writeArtPNG(filepath.Join(dir, "03-Tank-sprites-15-vs-30.png"), sheet); err != nil {
		log.Fatal(err)
	}
}
