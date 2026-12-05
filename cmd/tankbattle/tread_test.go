package main

import (
	"github.com/make-smart-products/tank_battle/internal/game"
	"testing"
)

func TestTreadActualDisplacement(t *testing.T) {
	w := &game.World{Coop: true}
	a := motionFrame{world: w, p1: game.Point{X: 24, Y: 24}, p2: game.Point{X: 40, Y: 24}, l1: 3, l2: 3, tick: 4, playable: true}
	b := a
	b.tick++
	if motionCount(a, b) != 0 {
		t.Fatal("idle")
	}
	b.p1.X++
	b.p2.Y++
	if motionCount(a, b) != 2 {
		t.Fatal("two moving players")
	}
	b.l2 = 2
	if motionCount(a, b) != 1 {
		t.Fatal("respawn mistaken for motion")
	}
	b.playable = false
	if motionCount(a, b) != 0 {
		t.Fatal("paused or ended")
	}
	b = a
	b.tick = 0
	if motionCount(a, b) != 0 {
		t.Fatal("restart")
	}
	b = a
	b.world = &game.World{}
	b.tick++
	if motionCount(a, b) != 0 {
		t.Fatal("new stage")
	}
}
