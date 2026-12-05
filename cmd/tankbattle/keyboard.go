package main

import (
	"fmt"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/make-smart-products/tank_battle/internal/game"
)

var playableKeys = map[string]ebiten.Key{
	"A": ebiten.KeyA, "B": ebiten.KeyB, "C": ebiten.KeyC, "D": ebiten.KeyD, "E": ebiten.KeyE, "F": ebiten.KeyF,
	"G": ebiten.KeyG, "H": ebiten.KeyH, "I": ebiten.KeyI, "J": ebiten.KeyJ, "K": ebiten.KeyK, "L": ebiten.KeyL,
	"M": ebiten.KeyM, "N": ebiten.KeyN, "O": ebiten.KeyO, "P": ebiten.KeyP, "Q": ebiten.KeyQ, "R": ebiten.KeyR,
	"S": ebiten.KeyS, "T": ebiten.KeyT, "U": ebiten.KeyU, "V": ebiten.KeyV, "W": ebiten.KeyW, "X": ebiten.KeyX, "Y": ebiten.KeyY, "Z": ebiten.KeyZ,
	"UP": ebiten.KeyArrowUp, "RIGHT": ebiten.KeyArrowRight, "DOWN": ebiten.KeyArrowDown, "LEFT": ebiten.KeyArrowLeft,
	"SPACE": ebiten.KeySpace, "ENTER": ebiten.KeyEnter,
}

func (a *app) readInput(player int) game.Input {
	k := a.keys[player]
	in := game.Input{Fire: ebiten.IsKeyPressed(playableKeys[k[game.Fire]])}
	switch {
	case ebiten.IsKeyPressed(playableKeys[k[game.Up]]):
		in.Move = game.North
	case ebiten.IsKeyPressed(playableKeys[k[game.Right]]):
		in.Move = game.East
	case ebiten.IsKeyPressed(playableKeys[k[game.Down]]):
		in.Move = game.South
	case ebiten.IsKeyPressed(playableKeys[k[game.Left]]):
		in.Move = game.West
	}
	return in
}
func (a *app) updateSettings() {
	const total = 2 * int(game.ActionCount)
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		if a.capture {
			a.capture = false
			a.keyMessage = "NO CHANGE"
		} else {
			a.settings = false
		}
		return
	}
	if a.capture {
		keys := inpututil.AppendJustPressedKeys(nil)
		if len(keys) == 0 {
			return
		}
		a.capture = false
		selected := ""
		if len(keys) == 1 {
			for name, key := range playableKeys {
				if key == keys[0] {
					selected = name
					break
				}
			}
		}
		player, action := a.selected/int(game.ActionCount), game.Action(a.selected%int(game.ActionCount))
		if err := a.keys.Bind(player, action, selected); err != nil {
			a.keyMessage = err.Error() + " / NO CHANGE"
		} else {
			a.saveKeys("SAVED: " + selected)
		}
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) {
		a.selected = (a.selected + total - 1) % total
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowDown) {
		a.selected = (a.selected + 1) % total
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyBackspace) {
		a.keys = game.DefaultKeys()
		a.saveKeys("DEFAULTS RESTORED")
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
		a.capture = true
		a.keyMessage = "PRESS ONE KEY (ESC CANCELS)"
	}
}
func (a *app) saveKeys(success string) {
	if err := game.SaveKeyConfig(a.keyConfigPath, a.keys); err != nil {
		a.keyMessage = "CHANGED FOR THIS SESSION"
	} else {
		a.keyMessage = success
	}
}

func (a *app) drawSettings(s *ebiten.Image) {
	rect(s, 15, 18, 210, 185, rgb(19, 28, 37))
	ebitenutil.DebugPrintAt(s, "KEYBOARD SETTINGS", 26, 25)
	for p, keys := range a.keys {
		for action, key := range keys {
			row := p*int(game.ActionCount) + action
			y := 44 + row*12
			if row == a.selected {
				rect(s, 22, y-1, 196, 11, rgb(46, 81, 99))
			}
			ebitenutil.DebugPrintAt(s, fmt.Sprintf("P%d %-5s %s", p+1, game.Action(action).Label(), key), 28, y)
		}
	}
	ebitenutil.DebugPrintAt(s, a.keyMessage, 25, 167)
	ebitenutil.DebugPrintAt(s, "ENTER CHANGE | BACKSPACE RESET", 25, 181)
	ebitenutil.DebugPrintAt(s, "ESC: BACK", 25, 192)
}
