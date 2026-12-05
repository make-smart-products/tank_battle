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
	}{{"signal-before.png", false}, {"signal-after.png", true}} {
		frame := ebiten.NewImage(w, h)
		paired.drawFrame(frame, v.art)
		rgba := image.NewRGBA(image.Rect(0, 0, w, h))
		frame.ReadPixels(rgba.Pix)
		frame.Dispose()
		full := image.NewRGBA(image.Rect(0, 0, w*3, h*3))
		for y := 0; y < h*3; y++ {
			for x := 0; x < w*3; x++ {
				full.SetRGBA(x, y, rgba.RGBAAt(x/3, y/3))
			}
		}
		if err := writeArtPNG(filepath.Join(dir, v.name), full); err != nil {
			log.Fatal(err)
		}
	}
	fmt.Printf("Signal Yard paired capture: %dx%d at 3x; exact same in-memory World and camera\n", w*3, h*3)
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
