package main

import (
	"fmt"
	"image/color"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/make-smart-products/tank_battle/assets"
	"github.com/make-smart-products/tank_battle/internal/game"
)

const bar = 20

type app struct {
	campaign                *game.Campaign
	levels                  []game.Level
	menu                    bool
	menuDraws               int
	age, smokeFrames, draws int
}

func (a *app) Layout(_, _ int) (int, int) {
	return len(a.levels[0].Rows[0]) * game.Cell, len(a.levels[0].Rows)*game.Cell + bar
}
func (a *app) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyF11) {
		ebiten.SetFullscreen(!ebiten.IsFullscreen())
	}
	confirm := inpututil.IsKeyJustPressed(ebiten.KeyEnter)
	if a.menu {
		if confirm || (a.smokeFrames > 0 && a.menuDraws > 0) {
			a.menu = false
		}
		return nil
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyM) {
		a.menu = true
		a.campaign, _ = game.NewCampaign(a.levels)
		return nil
	}
	if a.campaign.Finished {
		return nil
	}
	w := a.campaign.World
	if confirm && w.Status == game.Won {
		a.campaign.Advance()
		return nil
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyR) {
		a.campaign.Retry()
		return nil
	}
	in := game.Input{Fire: ebiten.IsKeyPressed(ebiten.KeySpace), Pause: inpututil.IsKeyJustPressed(ebiten.KeyEscape)}
	switch {
	case ebiten.IsKeyPressed(ebiten.KeyW):
		in.Move = game.North
	case ebiten.IsKeyPressed(ebiten.KeyD):
		in.Move = game.East
	case ebiten.IsKeyPressed(ebiten.KeyS):
		in.Move = game.South
	case ebiten.IsKeyPressed(ebiten.KeyA):
		in.Move = game.West
	}
	if a.smokeFrames > 0 {
		in.Move, in.Fire = game.West, true
		a.age++
		if a.age >= a.smokeFrames && w.Tick >= a.smokeFrames-1 && a.draws > 0 {
			fmt.Printf("MVP SMOKE OK levels=%d menuDraws=%d updates=%d draws=%d playerX=%d\n", a.campaign.Count(), a.menuDraws, w.Tick, a.draws, w.Player.Pos.X)
			return ebiten.Termination
		}
	}
	w.Step(in)
	return nil
}
func rgb(r, g, b uint8) color.RGBA { return color.RGBA{R: r, G: g, B: b, A: 255} }
func rect(s *ebiten.Image, x, y, w, h int, c color.Color) {
	vector.FillRect(s, float32(x), float32(y), float32(w), float32(h), c, false)
}
func tank(s *ebiten.Image, t game.Tank, c color.Color) {
	x, y := t.Pos.X, t.Pos.Y+bar
	rect(s, x-6, y-6, 12, 12, rgb(19, 28, 37))
	rect(s, x-4, y-5, 8, 10, c)
	rect(s, x-2, y-2, 4, 4, rgb(235, 226, 172))
	p := game.Delta(t.Pos, t.Facing, 5)
	rect(s, p.X-1, p.Y+bar-1, 3, 3, c)
}
func (a *app) Draw(s *ebiten.Image) {
	a.draws++
	w := a.campaign.World
	s.Fill(rgb(32, 39, 50))
	if a.menu {
		a.menuDraws++
		rect(s, 27, 52, 186, 113, rgb(19, 28, 37))
		ebitenutil.DebugPrintAt(s, "TANK BATTLE - 8-BIT", 57, 65)
		ebitenutil.DebugPrintAt(s, "CAMPAIGN: 5 ORIGINAL MAPS", 45, 83)
		ebitenutil.DebugPrintAt(s, "ENTER: START CAMPAIGN", 50, 105)
		ebitenutil.DebugPrintAt(s, "WASD: MOVE    SPACE: FIRE", 43, 127)
		ebitenutil.DebugPrintAt(s, "ESC: PAUSE   F11: FULLSCREEN", 36, 145)
		return
	}
	for y, row := range w.Tiles {
		for x, c := range row {
			sx, sy := x*game.Cell, y*game.Cell+bar
			switch c {
			case '#':
				rect(s, sx, sy, 16, 16, rgb(66, 81, 99))
				rect(s, sx+2, sy+2, 12, 2, rgb(109, 120, 136))
			case '+':
				rect(s, sx, sy, 16, 16, rgb(139, 73, 62))
				for i := 0; i < 3; i++ {
					rect(s, sx+(i%2)*3, sy+2+i*5, 13, 3, rgb(188, 105, 77))
				}
			case '~':
				rect(s, sx, sy, 16, 16, rgb(38, 86, 136))
				rect(s, sx+2, sy+4, 10, 2, rgb(81, 156, 203))
			case '^':
				rect(s, sx, sy, 16, 16, rgb(37, 95, 63))
				rect(s, sx+3, sy+3, 8, 8, rgb(57, 126, 76))
			case '=':
				rect(s, sx, sy, 16, 16, rgb(83, 146, 171))
				rect(s, sx+2, sy+3, 12, 2, rgb(132, 190, 207))
			case 'B':
				rect(s, sx+1, sy+1, 14, 14, rgb(124, 109, 62))
				rect(s, sx+5, sy+5, 6, 6, rgb(248, 203, 91))
			default:
				if (x+y)%2 == 0 {
					rect(s, sx, sy, 16, 16, rgb(35, 45, 53))
				}
			}
		}
	}
	for _, p := range w.Pickups {
		x, y := p.Pos.X, p.Pos.Y+bar
		rect(s, x-6, y-6, 12, 12, rgb(237, 185, 74))
		rect(s, x-4, y-4, 8, 8, rgb(35, 45, 53))
		ebitenutil.DebugPrintAt(s, fmt.Sprint(p.Kind), x-3, y-6)
	}
	if w.Tick < w.FortifyUntil {
		rect(s, w.Base.X-8, w.Base.Y+bar-8, 16, 2, rgb(105, 222, 224))
		rect(s, w.Base.X-8, w.Base.Y+bar+6, 16, 2, rgb(105, 222, 224))
	}
	if w.Tick < w.ShieldUntil {
		rect(s, w.Player.Pos.X-7, w.Player.Pos.Y+bar-7, 14, 14, rgb(105, 222, 224))
	}
	tank(s, w.Player, rgb(104, 206, 164))
	for _, e := range w.Foes {
		c := rgb(239, 144, 116)
		switch e.Kind {
		case game.Scout:
			c = rgb(236, 200, 90)
		case game.Armor:
			c = rgb(175, 156, 232)
		case game.Gunner:
			c = rgb(247, 95, 133)
		}
		if w.Tiles[e.Pos.Y/game.Cell][e.Pos.X/game.Cell] == '^' {
			c = rgb(79, 127, 96)
		}
		tank(s, e, c)
	}
	for _, b := range w.Shots {
		rect(s, b.Pos.X-1, b.Pos.Y+bar-1, 3, 3, rgb(255, 229, 140))
	}
	ebitenutil.DebugPrintAt(s, fmt.Sprintf("%d/%d L:%d S:%d E:%d", a.campaign.Index+1, a.campaign.Count(), w.Lives, w.Score, len(w.Foes)), 4, 0)
	second := w.Level.Name + " | BASE OK"
	if w.BaseDestroyed {
		second = w.Level.Name + " | BASE LOST"
	}
	if w.Tick < w.LastPickupUntil {
		second = "BONUS: " + w.LastPickup.Label()
	}
	ebitenutil.DebugPrintAt(s, second, 4, 9)
	active := ""
	if w.Tick < w.ShieldUntil {
		active += "SHIELD "
	}
	if w.Tick < w.PowerUntil {
		active += "POWER "
	}
	if w.Tick < w.SpeedUntil {
		active += "SPEED "
	}
	if w.Tick < w.FreezeUntil {
		active += "FREEZE "
	}
	if w.Tick < w.FortifyUntil {
		active += "BASE+ "
	}
	if active != "" {
		rect(s, 0, bar+1, 240, 10, rgb(19, 28, 37))
		ebitenutil.DebugPrintAt(s, active, 4, bar)
	}
	label := ""
	switch w.Status {
	case game.Paused:
		label = "PAUSED | ESC OR R"
	case game.Won:
		if a.campaign.Finished {
			label = "CAMPAIGN COMPLETE | M"
		} else if a.campaign.Index+1 == a.campaign.Count() {
			label = "FINAL CLEAR | ENTER"
		} else {
			label = "CLEAR | ENTER: NEXT"
		}
	case game.Lost:
		label = "GAME OVER | R: RETRY | M: MENU"
	}
	if label != "" {
		rect(s, 18, 107, 204, 22, rgb(16, 22, 31))
		ebitenutil.DebugPrintAt(s, label, (240-6*len(label))/2, 113)
	}
}
func main() {
	var levels []game.Level
	for _, raw := range assets.Campaign() {
		l, err := game.Parse(raw)
		if err != nil {
			log.Fatal(err)
		}
		levels = append(levels, l)
	}
	c, err := game.NewCampaign(levels)
	if err != nil {
		log.Fatal(err)
	}
	a := &app{campaign: c, levels: levels, menu: true}
	for _, s := range args() {
		if s == "--smoke" {
			a.smokeFrames = 36
		}
	}
	w, h := a.Layout(0, 0)
	ebiten.SetTPS(60)
	ebiten.SetWindowSize(w*3, h*3)
	ebiten.SetWindowTitle("TANK BATTLE - 8-BIT | MVP 0.1.0")
	if err := ebiten.RunGame(a); err != nil {
		log.Fatal(err)
	}
}
