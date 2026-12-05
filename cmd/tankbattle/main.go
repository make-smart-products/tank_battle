package main

import (
	"fmt"
	"image/color"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/make-smart-products/tank_battle/assets"
	"github.com/make-smart-products/tank_battle/internal/game"
)

const bar = 20

type app struct {
	nightPreviewOff                             bool
	spritePreviewOff                            bool
	profile                                     game.Profile
	practice, selectLevel                       bool
	practiceLevel                               int
	progressPath, progressNotice                string
	records, recorded                           bool
	recordsMode                                 int
	audio                                       soundboard
	effects                                     []particle
	campaign                                    *game.Campaign
	levels                                      []game.Level
	menu                                        bool
	menuDraws                                   int
	age, smokeFrames, draws                     int
	settings, capture, smokeCoop, suppressEnter bool
	selected                                    int
	keyMessage                                  string
	keyConfigPath                               string
	keys                                        game.Keys
}

func (a *app) Layout(_, _ int) (int, int) {
	return len(a.levels[0].Rows[0]) * game.Cell * artScale, (len(a.levels[0].Rows)*game.Cell + bar) * artScale
}
func (a *app) start(coop bool) {
	a.effects = nil
	if coop {
		a.campaign, _ = game.NewCoopCampaign(a.levels)
	} else {
		a.campaign, _ = game.NewCampaign(a.levels)
	}
	a.menu = false
	a.recorded = false
	a.practice = false
	a.progressNotice = ""
	a.suppressEnter = ebiten.IsKeyPressed(ebiten.KeyEnter)
}
func (a *app) Update() error {
	a.audio.update()
	beforeMotion := a.motionBefore()
	defer func() { a.audio.updateTread(motionCount(beforeMotion, a.motionBefore())) }()
	if inpututil.IsKeyJustPressed(ebiten.KeyF11) {
		ebiten.SetFullscreen(!ebiten.IsFullscreen())
	}
	if a.selectLevel {
		a.updatePractice()
		return nil
	}
	if a.records {
		a.updateRecords()
		return nil
	}
	if a.settings {
		a.updateSettings()
		return nil
	}
	confirm := inpututil.IsKeyJustPressed(ebiten.KeyEnter)
	if a.menu {
		switch {
		case inpututil.IsKeyJustPressed(ebiten.KeyL):
			if a.profile.Language == "ru" {
				a.profile.Language = "en"
			} else {
				a.profile.Language = "ru"
			}
			a.saveProfile()
		case inpututil.IsKeyJustPressed(ebiten.KeyC):
			a.resume(0)
		case inpututil.IsKeyJustPressed(ebiten.KeyV):
			a.resume(1)
		case inpututil.IsKeyJustPressed(ebiten.KeyP):
			a.selectLevel = true
			a.practiceLevel = 0
		case inpututil.IsKeyJustPressed(ebiten.KeyF4):
			a.records = true
		case inpututil.IsKeyJustPressed(ebiten.KeyF1):
			a.settings = true
			if a.keyMessage == "" {
				a.keyMessage = "ARROWS TO SELECT"
			}
		case a.smokeFrames > 0 && a.menuDraws > 0:
			a.start(a.smokeCoop)
		case inpututil.IsKeyJustPressed(ebiten.KeyDigit2):
			a.start(true)
		case confirm:
			a.start(false)
		}
		return nil
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyM) {
		a.menu = true
		return nil
	}
	if a.campaign.Finished {
		return nil
	}
	w := a.campaign.World
	if confirm && w.Status == game.Won && !a.practice {
		a.campaign.Advance()
		if a.campaign.Finished {
			a.profile.Saves[a.mode()] = nil
			a.record(true)
		} else {
			s := a.campaign.Checkpoint()
			a.profile.Saves[a.mode()] = &s
			a.saveProfile()
		}
		a.effects = nil
		a.suppressEnter = true
		return nil
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyR) {
		a.campaign.Retry()
		a.recorded = false
		a.effects = nil
		return nil
	}
	if !ebiten.IsKeyPressed(ebiten.KeyEnter) {
		a.suppressEnter = false
	}
	first, second := a.readInput(0), a.readInput(1)
	first.Pause = inpututil.IsKeyJustPressed(ebiten.KeyEscape)
	if a.suppressEnter {
		if a.keys[0][game.Fire] == "ENTER" {
			first.Fire = false
		}
		if a.keys[1][game.Fire] == "ENTER" {
			second.Fire = false
		}
	}
	if a.smokeFrames > 0 {
		first.Move, first.Fire = game.West, true
		second.Move, second.Fire = game.North, true
		a.age++
		if a.age >= a.smokeFrames && w.Tick >= a.smokeFrames-1 && a.draws > 0 {
			if a.smokeCoop {
				fmt.Printf("COOP SMOKE OK levels=%d menuDraws=%d updates=%d draws=%d p1x=%d p2y=%d p1=%d p2=%d\n", a.campaign.Count(), a.menuDraws, w.Tick, a.draws, w.Player.Pos.X, w.Second.Tank.Pos.Y, w.Lives, w.Second.Lives)
			} else {
				fmt.Printf("MVP SMOKE OK levels=%d menuDraws=%d updates=%d draws=%d playerX=%d\n", a.campaign.Count(), a.menuDraws, w.Tick, a.draws, w.Player.Pos.X)
			}
			return ebiten.Termination
		}
	}
	f := before(w)
	if w.Coop {
		w.StepCoop(first, second)
	} else {
		w.Step(first)
	}
	a.after(f)
	if w.Status == game.Lost && !a.practice {
		a.record(false)
	}
	return nil
}
func rgb(r, g, b uint8) color.RGBA { return color.RGBA{R: r, G: g, B: b, A: 255} }
func rect(s *ebiten.Image, x, y, w, h int, c color.Color) {
	vector.FillRect(s, float32(x*artScale), float32(y*artScale), float32(w*artScale), float32(h*artScale), c, false)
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
	a.captureSignalArt()
	a.drawFrame(s, true)
}
func (a *app) drawFrame(s *ebiten.Image, detail bool) {
	a.draws++
	w := a.campaign.World
	night := detail && !a.nightPreviewOff
	look := mapLook(a.campaign.Index)
	drawStyledTile := pilotArt.cell
	drawStyledTank := pilotArt.tank
	if w.Level.Name == visualPilotLevel && a.spritePreviewOff {
		drawStyledTank = drawReliefTank
	}
	if w.Level.Name == visualPilotLevel && !a.spritePreviewOff {
		drawStyledTank = drawArcadeTank
		drawStyledTile = drawArcadeTerrain
	}
	s.Fill(rgb(32, 39, 50))
	if a.selectLevel {
		a.drawPractice(s)
		return
	}
	if a.records {
		a.drawRecords(s)
		return
	}
	if a.settings {
		a.drawSettings(s)
		return
	}
	if a.menu {
		a.menuDraws++
		rect(s, 27, 52, 186, 113, rgb(19, 28, 37))
		a.label(s, "TANK BATTLE - 8-BIT", 57, 65)
		a.label(s, "35 ORIGINAL MAPS", 45, 79)
		a.label(s, "ENTER: SOLO   2: CO-OP", 34, 93)
		a.label(s, "C: CONTINUE SOLO  V: CO-OP", 35, 108)
		a.label(s, "F1: KEYS   F4: RECORDS   L: RU", 35, 123)
		a.label(s, "P: LEVEL SELECT", 35, 137)
		a.label(s, a.progressNotice, 4, 205)
		a.audioStatus(s, 175)
		return
	}
	for y, row := range w.Tiles {
		for x, c := range row {
			if detail {
				if night {
					drawNightYard(s, w, c, x, y, w.Tick, look)
				} else {
					drawStyledTile(s, c, x, y, w.Tick)
				}
				continue
			}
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
	if night {
		drawActionLights(s, a.effects)
		drawStyledTank = drawChassisShadow
	}
	for _, p := range w.Pickups {
		x, y := p.Pos.X, p.Pos.Y+bar
		rect(s, x-6, y-6, 12, 12, rgb(237, 185, 74))
		rect(s, x-4, y-4, 8, 8, rgb(35, 45, 53))
		a.label(s, fmt.Sprint(p.Kind), x-3, y-6)
	}
	if w.Tick < w.FortifyUntil {
		rect(s, w.Base.X-8, w.Base.Y+bar-8, 16, 2, rgb(105, 222, 224))
		rect(s, w.Base.X-8, w.Base.Y+bar+6, 16, 2, rgb(105, 222, 224))
	}
	if w.Tick < w.ShieldUntil {
		rect(s, w.Player.Pos.X-7, w.Player.Pos.Y+bar-7, 14, 14, rgb(105, 222, 224))
	}
	if w.Lives > 0 {
		if detail {
			drawStyledTank(s, w.Player, artP1, false)
		} else {
			sprite(s, w.Player, rgb(104, 206, 164), w.Tick)
		}
	}
	if w.Coop && w.Second.Lives > 0 {
		t := w.Second.Tank
		if w.Tick < w.Second.ShieldUntil {
			rect(s, t.Pos.X-7, t.Pos.Y+bar-7, 14, 14, rgb(105, 222, 224))
		}
		if detail {
			drawStyledTank(s, t, artP2, false)
		} else {
			sprite(s, t, rgb(89, 157, 245), w.Tick)
		}
	}
	for _, e := range w.Foes {
		if detail {
			drawStyledTank(s, e, int(e.Kind), w.Tiles[e.Pos.Y/game.Cell][e.Pos.X/game.Cell] == '^')
			continue
		}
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
		sprite(s, e, c, w.Tick)
	}
	if night {
		drawActionSparks(s, a.effects)
	} else {
		a.drawEffects(s)
	}
	for _, b := range w.Shots {
		if detail {
			pilotArt.shot(s, b)
			continue
		}
		rect(s, b.Pos.X-1, b.Pos.Y+bar-1, 3, 3, rgb(255, 229, 140))
	}
	if detail {
		if night {
			nightHUD(s, w.Lives, w.Second.Lives, a.campaign.Index+1, a.campaign.Count(), len(w.Foes), w.Coop)
		} else {
			drawSignalHUD(s)
		}
	}
	if w.Coop {
		a.label(s, fmt.Sprintf("%d/%d P1:%d P2:%d S:%d E:%d", a.campaign.Index+1, a.campaign.Count(), w.Lives, w.Second.Lives, w.Score, len(w.Foes)), 4, 0)
	} else {
		a.label(s, fmt.Sprintf("%d/%d L:%d S:%d E:%d", a.campaign.Index+1, a.campaign.Count(), w.Lives, w.Score, len(w.Foes)), 4, 0)
	}
	second := a.levelName(a.campaign.Index) + " | " + a.tr("BASE OK")
	if w.BaseDestroyed {
		second = a.levelName(a.campaign.Index) + " | " + a.tr("BASE LOST")
	}
	if w.Tick < w.LastPickupUntil {
		second = a.tr("BONUS: ") + a.tr(w.LastPickup.Label())
	}
	a.label(s, second, 4, 9)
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
		a.label(s, active, 4, bar)
	}
	label := ""
	switch w.Status {
	case game.Paused:
		label = "PAUSED | ESC OR R"
	case game.Won:
		if a.practice {
			label = "PRACTICE CLEAR | R OR M"
			break
		}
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
		a.drawLabel(s, label, 120, 113, true)
	}
}
func main() {
	var levels []game.Level
	if e := initFont(); e != nil {
		log.Fatal(e)
	}
	maps, e := assets.FullCampaign()
	if e != nil {
		log.Fatal(e)
	}
	for _, raw := range maps {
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
	config, configErr := game.KeyConfigPath()
	keys, loadErr := game.LoadKeyConfig(config)
	progress, pathErr := game.ProgressPath()
	profile, profileErr := game.LoadProgress(progress, len(levels))
	a := &app{campaign: c, levels: levels, menu: true, keys: keys, keyConfigPath: config, profile: profile, progressPath: progress}
	if pathErr != nil || profileErr != nil {
		a.progressPath = ""
		a.progressNotice = "SAVE UNAVAILABLE"
	}
	if configErr != nil || loadErr != nil {
		a.keyMessage = "DEFAULTS: SETTINGS UNAVAILABLE"
	}
	for _, s := range args() {
		if s == "--signal-preview" {
			for idx, l := range levels {
				if l.Name == visualPilotLevel {
					a.campaign.Index = idx
					a.campaign.Retry()
					a.menu = false
					a.practice = true
					a.progressPath = ""
					a.keyConfigPath = ""
					break
				}
			}
		}
		if s == "--smoke" || s == "--smoke-coop" {
			a.smokeFrames = 36
			a.smokeCoop = s == "--smoke-coop"
		}
	}
	a.audio.enabled = a.smokeFrames == 0
	for _, arg := range args() {
		if arg == "--mute" {
			a.audio.enabled = false
		}
	}
	a.audio.musicVol, a.audio.sfxVol = 50, 75
	w, h := a.Layout(0, 0)
	ebiten.SetTPS(60)
	ebiten.SetWindowSize(w*2, h*2)
	ebiten.SetWindowTitle("TANK BATTLE | v1.0.0")
	if err := ebiten.RunGame(a); err != nil {
		log.Fatal(err)
	}
}
