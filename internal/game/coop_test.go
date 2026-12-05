package game

import "testing"

func TestCoopIndependentMovementAndFire(t *testing.T) {
	w := arena(t)
	w.Pickups = nil
	w.EnableCoop()
	a, b := w.Player.Pos, w.Second.Tank.Pos
	if overlaps(a, b, 10) || w.Second.Lives != 3 {
		t.Fatal("invalid second player spawn")
	}
	w.StepCoop(Input{Move: West, Fire: true}, Input{Move: North, Fire: true})
	if w.Player.Pos != Delta(a, West, 2) || w.Second.Tank.Pos != Delta(b, North, 2) || len(w.Shots) != 2 {
		t.Fatalf("independent input: %+v %+v %d", w.Player.Pos, w.Second.Tank.Pos, len(w.Shots))
	}
}
func TestCoopCollisionAndFriendlyFire(t *testing.T) {
	w := arena(t)
	w.Pickups = nil
	w.EnableCoop()
	w.Player.Pos = Point{40, 170}
	w.Second.Tank.Pos = Point{52, 170}
	w.StepCoop(Input{Move: East}, Input{Move: West})
	if overlaps(w.Player.Pos, w.Second.Tank.Pos, 10) {
		t.Fatal("players overlapped")
	}
	w.Shots = []Shot{{Pos: Point{46, 170}, Heading: East, Friendly: true}, {Pos: Point{46, 170}, Heading: West, Friendly: true}}
	w.shots()
	if w.Lives != 3 || w.Second.Lives != 3 {
		t.Fatal("friendly fire reduced lives")
	}
}
func TestCoopSurvivingPlayerAndSharedBase(t *testing.T) {
	w := arena(t)
	w.EnableCoop()
	w.Lives, w.Second.Lives = 1, 2
	w.hitPlayer(false)
	if w.Lives != 0 || w.Second.Lives != 2 || w.Status != Playing {
		t.Fatal("first elimination ended round")
	}
	w.hitPlayer(true)
	if w.Second.Lives != 1 || w.Status != Playing {
		t.Fatal("second life count was not independent")
	}
	w.hitPlayer(true)
	if w.Status != Lost || w.Second.Lives != 0 {
		t.Fatal("both eliminated without defeat")
	}
	w = arena(t)
	w.EnableCoop()
	p := w.Base
	w.Shots = []Shot{{Pos: Point{p.X - 9, p.Y}, Heading: East}}
	w.shots()
	if !w.BaseDestroyed || w.Status != Lost {
		t.Fatal("shared base loss failed")
	}
}
func TestCoopPersonalBonusSharedScoreAndBalance(t *testing.T) {
	w := arena(t)
	w.EnableCoop()
	w.Pickups = []Pickup{{ExtraLife, w.Second.Tank.Pos}, {Shield, w.Second.Tank.Pos}}
	w.collectSecond()
	if w.Lives != 3 || w.Second.Lives != 4 || w.Score != 50 || w.ShieldUntil != 0 || w.Second.ShieldUntil != ShieldTicks {
		t.Fatal("pickup not isolated/shared correctly")
	}
	w.hitPlayer(true)
	if w.Second.Lives != 4 {
		t.Fatal("second shield not active")
	}
	t1, t2 := Tank{Facing: South}, Tank{Facing: South, Kind: Gunner}
	w.fire(&t1, false)
	w.fire(&t2, false)
	if t1.Cooldown != 60 || t2.Cooldown != 37 {
		t.Fatal("coop balance not applied")
	}
	w = arena(t)
	t1 = Tank{Facing: South}
	w.fire(&t1, false)
	if t1.Cooldown != 80 {
		t.Fatal("solo balance changed")
	}
}
func TestCoopAdvanceAndRetryLifeState(t *testing.T) {
	c, e := NewCoopCampaign(bundled(t))
	if e != nil {
		t.Fatal(e)
	}
	c.World.Lives, c.World.Second.Lives, c.World.Score, c.World.Status = 0, 2, 380, Won
	if !c.Advance() || c.World.Lives != 0 || c.World.Second.Lives != 2 || c.World.Score != 380 {
		t.Fatal("advance did not preserve both players")
	}
	c.World.Second.Lives, c.World.Score = 0, 999
	c.Retry()
	if c.World.Lives != 0 || c.World.Second.Lives != 2 || c.World.Score != 380 {
		t.Fatal("retry did not restore checkpoint")
	}
}
