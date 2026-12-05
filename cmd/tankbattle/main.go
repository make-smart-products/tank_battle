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
	world                   *game.World
	age, smokeFrames, draws int
}

func (a *app) Layout(_, _ int) (int, int) {
	return len(a.world.Tiles[0]) * game.Cell, len(a.world.Tiles)*game.Cell + bar
}
func (a *app) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyF11) {
		ebiten.SetFullscreen(!ebiten.IsFullscreen())
	}
	in := game.Input{Fire: ebiten.IsKeyPressed(ebiten.KeySpace), Pause: inpututil.IsKeyJustPressed(ebiten.KeyEscape), Restart: inpututil.IsKeyJustPressed(ebiten.KeyR)}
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
		if a.age >= a.smokeFrames && a.world.Tick >= a.smokeFrames-1 && a.draws > 0 {
			fmt.Printf("SMOKE OK updates=%d draws=%d playerX=%d\n", a.world.Tick, a.draws, a.world.Player.Pos.X)
			return ebiten.Termination
		}
	}
	a.world.Step(in)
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
	w := a.world
	s.Fill(rgb(32, 39, 50))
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
	tank(s, w.Player, rgb(104, 206, 164))
	for _, e := range w.Foes {
		tank(s, e, rgb(239, 144, 116))
	}
	for _, b := range w.Shots {
		rect(s, b.Pos.X-1, b.Pos.Y+bar-1, 3, 3, rgb(255, 229, 140))
	}
	ebitenutil.DebugPrintAt(s, fmt.Sprintf("FOUNDRY  L:%d  S:%03d  E:%d", w.Lives, w.Score, len(w.Foes)), 4, 0)
	ebitenutil.DebugPrintAt(s, "WASD  SPACE  ESC  R  F11", 4, 9)
	label := ""
	switch w.Status {
	case game.Paused:
		label = "PAUSED | ESC OR R"
	case game.Won:
		label = "YOU WIN | R"
	case game.Lost:
		label = "GAME OVER | R"
	}
	if label != "" {
		rect(s, 54, 107, 134, 22, rgb(16, 22, 31))
		ebitenutil.DebugPrintAt(s, label, 60, 113)
	}
}
func main() {
	l, err := game.Parse(assets.Arena)
	if err != nil {
		log.Fatal(err)
	}
	a := &app{world: game.New(l)}
	for _, s := range args() {
		if s == "--smoke" {
			a.smokeFrames = 36
		}
	}
	w, h := a.Layout(0, 0)
	ebiten.SetTPS(60)
	ebiten.SetWindowSize(w*3, h*3)
	ebiten.SetWindowTitle("TANK BATTLE - 8-BIT | Prototype")
	if err := ebiten.RunGame(a); err != nil {
		log.Fatal(err)
	}
}
