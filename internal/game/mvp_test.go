package game

import (
	"github.com/make-smart-products/tank_battle/assets"
	"testing"
)

func bundled(t *testing.T) []Level {
	t.Helper()
	levels := make([]Level, 0, 5)
	for _, data := range assets.Campaign() {
		l, err := Parse(data)
		if err != nil {
			t.Fatal(err)
		}
		levels = append(levels, l)
	}
	return levels
}
func TestMVPCampaignMaps(t *testing.T) {
	levels := bundled(t)
	if len(levels) != 5 {
		t.Fatal("expected five levels")
	}
	names, patterns := map[string]bool{}, map[string]bool{}
	kinds, bonuses := map[EnemyKind]bool{}, map[BonusKind]bool{}
	for _, l := range levels {
		pattern := ""
		for _, row := range l.Rows {
			pattern += row
		}
		if names[l.Name] || patterns[pattern] {
			t.Fatalf("duplicate map %s", l.Name)
		}
		names[l.Name], patterns[pattern] = true, true
		if len(l.Rows) != 13 || len(l.Rows[0]) != 15 {
			t.Fatalf("unexpected dimensions in %s", l.Name)
		}
		w := New(l)
		// Approximate potential accessibility after breakable walls are removed.
		start := Point{w.Player.Pos.X / Cell, w.Player.Pos.Y / Cell}
		seen := map[Point]bool{start: true}
		pending := []Point{start}
		for len(pending) > 0 {
			p := pending[0]
			pending = pending[1:]
			for _, q := range []Point{{p.X - 1, p.Y}, {p.X + 1, p.Y}, {p.X, p.Y - 1}, {p.X, p.Y + 1}} {
				c := w.tile(Point{q.X*Cell + 8, q.Y*Cell + 8})
				if !seen[q] && c != '#' && c != '~' && c != 'B' {
					seen[q] = true
					pending = append(pending, q)
				}
			}
		}
		for _, p := range w.Pickups {
			bonuses[p.Kind] = true
			if !seen[Point{p.Pos.X / Cell, p.Pos.Y / Cell}] {
				t.Errorf("%s contains unreachable pickup %s", l.Name, p.Kind.Label())
			}
		}
		for _, e := range w.Foes {
			kinds[e.Kind] = true
		}
	}
	if len(kinds) != 4 || len(bonuses) != 7 {
		t.Fatalf("classes=%d, bonuses=%d", len(kinds), len(bonuses))
	}
}
func TestCampaignAdvancePreservesAndRetryRollsBack(t *testing.T) {
	if _, err := NewCampaign(nil); err == nil {
		t.Fatal("accepted empty campaign")
	}
	c, err := NewCampaign(bundled(t))
	if err != nil {
		t.Fatal(err)
	}
	if c.Count() != 5 || c.Index != 0 || c.World.Lives != 3 || c.Advance() {
		t.Fatal("invalid initial game")
	}
	c.World.Status, c.World.Lives, c.World.Score = Won, 2, 325
	if !c.Advance() || c.Index != 1 || c.World.Status != Playing || c.World.Lives != 2 || c.World.Score != 325 {
		t.Fatal("transition lost state")
	}
	c.World.Status, c.World.Lives, c.World.Score = Lost, 0, 999
	if c.Advance() {
		t.Fatal("advance on loss")
	}
	c.Retry()
	if c.World.Lives != 2 || c.World.Score != 325 || c.World.Status != Playing {
		t.Fatal("retry failed")
	}
	for c.Index < c.Count()-1 {
		c.World.Status = Won
		if !c.Advance() {
			t.Fatal("advance failed")
		}
	}
	c.World.Status = Won
	if !c.Advance() || !c.Finished || c.Advance() {
		t.Fatal("campaign completion incorrect")
	}
}
func TestAllPickupsAndScoring(t *testing.T) {
	for kind := ExtraLife; kind <= Fortify; kind++ {
		t.Run(kind.Label(), func(t *testing.T) {
			w := arena(t)
			w.Tick = 12
			w.Pickups = []Pickup{{kind, w.Player.Pos}}
			w.collect()
			want := 25
			if kind == Blast {
				want += 300
			}
			if len(w.Pickups) != 0 || w.Score != want || w.LastPickup != kind {
				t.Fatalf("collection score=%d", w.Score)
			}
			switch kind {
			case ExtraLife:
				if w.Lives != 4 {
					t.Fatal(w.Lives)
				}
			case Shield:
				if w.ShieldUntil != 12+ShieldTicks {
					t.Fatal(w.ShieldUntil)
				}
			case Power:
				if w.PowerUntil != 12+PowerTicks {
					t.Fatal(w.PowerUntil)
				}
			case Speed:
				if w.SpeedUntil != 12+SpeedTicks {
					t.Fatal(w.SpeedUntil)
				}
			case Freeze:
				if w.FreezeUntil != 12+FreezeTicks {
					t.Fatal(w.FreezeUntil)
				}
			case Blast:
				if len(w.Foes) != 0 {
					t.Fatal("opponents survive blast")
				}
			case Fortify:
				if w.FortifyUntil != 12+FortifyTicks {
					t.Fatal(w.FortifyUntil)
				}
			}
			w.collect()
			if w.Score != want {
				t.Fatal("bonus scored twice")
			}
		})
	}
}
func TestShieldAndFortifyDuration(t *testing.T) {
	t.Run("tank", func(t *testing.T) {
		w := arena(t)
		w.ShieldUntil = 50
		for _, tick := range []int{49, 50} {
			w.Tick = tick
			p := w.Player.Pos
			w.Shots = []Shot{{Pos: Point{p.X - 6, p.Y}, Heading: East}}
			w.shots()
			if want := 3 - (tick - 49); w.Lives != want {
				t.Fatalf("tick %d lives=%d want=%d", tick, w.Lives, want)
			}
		}
	})
	t.Run("base", func(t *testing.T) {
		w := arena(t)
		w.FortifyUntil = 50
		for _, tick := range []int{49, 50} {
			w.Tick = tick
			p := w.Base
			w.Shots = []Shot{{Pos: Point{p.X - 9, p.Y}, Heading: East}}
			w.shots()
			if w.BaseDestroyed != (tick == 50) || (w.Status == Lost) != (tick == 50) {
				t.Fatalf("tick %d status=%d", tick, w.Status)
			}
		}
	})
}
func TestActivePowerSpeedAndFreeze(t *testing.T) {
	w := arena(t)
	w.Pickups = nil
	w.PowerUntil, w.SpeedUntil, w.FreezeUntil = 2, 2, 2
	before, foe := w.Player.Pos, w.Foes[1].Pos
	w.Step(Input{Move: West, Fire: true})
	if w.Player.Pos != Delta(before, West, 3) || w.Player.Cooldown != 9 || w.Foes[1].Pos != foe {
		t.Fatal("at least one active bonus is not applied")
	}
	before = w.Player.Pos
	w.Player.Cooldown = 0
	w.Step(Input{Move: West, Fire: true})
	if w.Player.Pos != Delta(before, West, 2) || w.Player.Cooldown != 20 {
		t.Fatal("power/speed did not expire")
	}
	w.Step(Input{})
	if w.Foes[1].Pos == foe {
		t.Fatal("freeze did not expire")
	}
}
func TestTerrainBehaviors(t *testing.T) {
	w := arena(t)
	w.Pickups = nil
	start := w.Player.Pos
	w.Tiles[start.Y/Cell][start.X/Cell-1] = '~'
	for range 10 {
		w.Step(Input{Move: West})
	}
	if w.Player.Pos.X < 101 {
		t.Fatal("tank entered water")
	}
	w.Shots = []Shot{{Pos: Point{94, start.Y}, Heading: West, Friendly: true}}
	w.shots()
	if len(w.Shots) != 1 || w.Shots[0].Pos.X != 91 {
		t.Fatal("shot failed to cross water")
	}
	w.Tiles[start.Y/Cell][start.X/Cell-1] = '^'
	if !w.walkable(Point{start.X - 16, start.Y}) {
		t.Fatal("forest is not traversable")
	}
	w.Player.Pos = start
	w.Tiles[start.Y/Cell][start.X/Cell] = '='
	w.Step(Input{Move: West})
	before := w.Player.Pos
	w.Step(Input{})
	if w.Player.Pos.X >= before.X {
		t.Fatal("no ice carry-through")
	}
}
func TestArmorGunnerAndScout(t *testing.T) {
	w := arena(t)
	w.Pickups = nil
	w.Foes = w.Foes[:1]
	w.Foes[0].Kind, w.Foes[0].Health = Armor, 2
	p := w.Foes[0].Pos
	for i := 1; i <= 2; i++ {
		w.Shots = []Shot{{Pos: Point{p.X - 6, p.Y}, Heading: East, Friendly: true}}
		w.shots()
		if want := 2 - i; len(w.Foes) != want {
			t.Fatalf("shot %d: enemies %d", i, len(w.Foes))
		}
	}
	w = arena(t)
	e := Tank{Pos: Point{40, 40}, Facing: South, Kind: Gunner}
	w.fire(&e, false)
	if e.Cooldown != 50 {
		t.Fatal("gunner fire interval was not applied")
	}
	w = arena(t)
	w.Foes = []Tank{{Pos: Point{40, 40}, Facing: South, Kind: Scout}}
	w.Step(Input{})
	w.Step(Input{})
	if w.Foes[0].Pos.Y != 42 {
		t.Fatalf("scout pos=%+v", w.Foes[0].Pos)
	}
}
