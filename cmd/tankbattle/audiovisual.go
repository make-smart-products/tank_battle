package main

import (
	"bytes"
	"fmt"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/make-smart-products/tank_battle/internal/game"
	"github.com/make-smart-products/tank_battle/internal/presentation"
	"image/color"
	"log"
)

type particle struct {
	p   game.Point
	age int
	cue presentation.Cue
}
type soundboard struct {
	tread            treadVoice
	ctx              *audio.Context
	music            *audio.Player
	pcm              [4][]byte
	voices           []*audio.Player
	musicVol, sfxVol int
	enabled          bool
	initialized      bool
}

func (s *soundboard) update() {
	if inpututil.IsKeyJustPressed(ebiten.KeyF2) {
		s.musicVol = (s.musicVol + 25) % 125
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF3) {
		s.sfxVol = (s.sfxVol + 25) % 125
	}
	if !s.enabled {
		return
	}
	if !s.initialized {
		s.initialized = true
		s.ctx = audio.NewContext(presentation.Rate)
		m := presentation.Music()
		loop := audio.NewInfiniteLoop(bytes.NewReader(m), int64(len(m)))
		p, e := s.ctx.NewPlayer(loop)
		if e != nil {
			log.Print(e)
			return
		}
		s.music = p
		s.music.Play()
		for c := presentation.Fire; c <= presentation.Bonus; c++ {
			s.pcm[c] = presentation.Effect(c)
		}
	}
	if s.music != nil {
		s.music.SetVolume(float64(s.musicVol) / 100)
	}
	keep := s.voices[:0]
	for _, p := range s.voices {
		if p.IsPlaying() {
			p.SetVolume(float64(s.sfxVol) / 100)
			keep = append(keep, p)
		} else {
			_ = p.Close()
		}
	}
	s.voices = keep
}
func (s *soundboard) cue(c presentation.Cue) {
	if s.ctx == nil || len(s.pcm[c]) == 0 || s.sfxVol == 0 || len(s.voices) >= 12 {
		return
	}
	p := s.ctx.NewPlayerFromBytes(s.pcm[c])
	p.SetVolume(float64(s.sfxVol) / 100)
	p.Play()
	s.voices = append(s.voices, p)
}

type frame struct {
	p1, p2                     game.Tank
	world                      *game.World
	foes                       []game.Tank
	bricks                     []game.Point
	lives, lives2, tick, bonus int
	base                       bool
}

func before(w *game.World) frame {
	f := frame{world: w, foes: append([]game.Tank(nil), w.Foes...), lives: w.Lives, lives2: w.Second.Lives, tick: w.Tick, bonus: w.LastPickupUntil, base: w.BaseDestroyed, p1: w.Player, p2: w.Second.Tank}
	for y, row := range w.Tiles {
		for x, c := range row {
			if c == '+' {
				f.bricks = append(f.bricks, game.Point{X: x*16 + 8, Y: y*16 + 8})
			}
		}
	}
	return f
}
func (a *app) after(f frame) {
	w := f.world
	if w.Tick == f.tick {
		return
	}
	add := func(p game.Point, c presentation.Cue) {
		a.effects = append(a.effects, particle{p, 0, c})
		a.audio.cue(c)
	}
	keep := a.effects[:0]
	for _, p := range a.effects {
		p.age++
		if p.age < 24 {
			keep = append(keep, p)
		}
	}
	a.effects = keep
	flash := func(prior, current game.Tank, alive bool) {
		if alive && prior.Cooldown <= 1 && (current.Cooldown == 20 || current.Cooldown == 9) {
			add(game.Delta(current.Pos, current.Facing, 8), presentation.Fire)
		}
	}
	flash(f.p1, w.Player, w.Lives == f.lives && w.Lives > 0)
	flash(f.p2, w.Second.Tank, w.Second.Lives == f.lives2 && w.Second.Lives > 0)
	if len(w.Foes) < len(f.foes) {
		for _, e := range f.foes {
			match := false
			for _, left := range w.Foes {
				dx, dy := left.Pos.X-e.Pos.X, left.Pos.Y-e.Pos.Y
				if dx*dx+dy*dy <= 4 {
					match = true
					break
				}
			}
			if !match {
				add(e.Pos, presentation.Blast)
			}
		}
	}
	if w.Lives < f.lives {
		add(f.p1.Pos, presentation.Blast)
	}
	if w.Second.Lives < f.lives2 {
		add(f.p2.Pos, presentation.Blast)
	}
	if w.BaseDestroyed && !f.base {
		add(w.Base, presentation.Blast)
	}
	for _, p := range f.bricks {
		if w.Tiles[p.Y/16][p.X/16] != '+' {
			add(p, presentation.Impact)
		}
	}
	if w.LastPickupUntil != f.bonus {
		a.audio.cue(presentation.Bonus)
	}
}
func (a *app) drawEffects(s *ebiten.Image) {
	for _, p := range a.effects {
		if p.cue == presentation.Fire && p.age > 5 {
			continue
		}
		r := 2 + p.age/2
		c := rgb(248, 185, 78)
		if p.age > 12 {
			c = rgb(234, 111, 73)
		}
		for _, v := range [][2]int{{-1, 0}, {1, 0}, {0, 1}, {0, -1}, {1, 1}, {-1, -1}} {
			rect(s, p.p.X+v[0]*r, p.p.Y+bar+v[1]*r, 2, 2, c)
		}
	}
}
func sprite(s *ebiten.Image, t game.Tank, c color.Color, tick int) {
	phase := tick / 4 % 2
	for y := 0; y < 12; y++ {
		for x := 0; x < 12; x++ {
			var v color.Color
			switch {
			case x < 2 || x > 9:
				if (y+phase)%3 == 0 {
					v = rgb(56, 66, 79)
				} else {
					v = rgb(16, 22, 31)
				}
			case y >= 1 && y <= 10:
				v = c
			}
			if v != nil {
				rect(s, t.Pos.X+x-6, t.Pos.Y+bar+y-6, 1, 1, v)
			}
		}
	}
	rect(s, t.Pos.X-2, t.Pos.Y+bar-2, 5, 5, rgb(224, 230, 205))
	for k := 3; k <= 7; k++ {
		p := game.Delta(t.Pos, t.Facing, k)
		rect(s, p.X-1, p.Y+bar-1, 2, 2, c)
	}
}
func (a *app) DrawFinalScreen(screen ebiten.FinalScreen, offscreen *ebiten.Image, _ ebiten.GeoM) {
	b, src := screen.Bounds(), offscreen.Bounds()
	scale, x, y := presentation.Viewport(b.Dx(), b.Dy(), src.Dx()/artScale, src.Dy()/artScale)
	screen.Fill(rgb(12, 17, 24))
	o := &ebiten.DrawImageOptions{Filter: ebiten.FilterNearest}
	o.GeoM.Scale(scale/artScale, scale/artScale)
	o.GeoM.Translate(float64(x), float64(y))
	screen.DrawImage(offscreen, o)
}
func (a *app) audioStatus(s *ebiten.Image, y int) {
	label := "F2 MUSIC %d  F3 SFX %d"
	if a.profile.Language == "ru" {
		label = "F2 МУЗЫКА %d  F3 ЭФФЕКТЫ %d"
	}
	a.label(s, fmt.Sprintf(label, a.audio.musicVol, a.audio.sfxVol), 32, y)
}
