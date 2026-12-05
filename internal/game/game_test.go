package game

import (
	"github.com/make-smart-products/tank_battle/assets"
	"reflect"
	"testing"
)

func arena(t *testing.T) *World {
	t.Helper()
	l, e := Parse(assets.Arena)
	if e != nil {
		t.Fatal(e)
	}
	return New(l)
}
func TestArenaValidation(t *testing.T) {
	w := arena(t)
	if len(w.Foes) != 3 || w.Lives != 3 || w.tile(w.Base) != 'B' {
		t.Fatal("bad bundled arena")
	}
	for _, bad := range []string{
		"{}", `{"name":"x","rows":["#####","#p..#","#Be.#","##x##","#####"]}`,
		`{"name":"x","rows":["#####","#p..#","#Be.#","#####","#####"]}{ }`,
		`{"name":"x","rows":["#####","#...#","#Be.#","#####","#####"]}`,
		`{"name":"x","rows":["#####","#p..#","#Be.#","####","#####"]}`,
		`{"name":"x","rows":["#####","#p..#","#Be.#","#####","####."]}`,
	} {
		if _, e := Parse([]byte(bad)); e == nil {
			t.Errorf("accepted invalid level: %s", bad)
		}
	}
}
func TestTravelPauseRestartAndWall(t *testing.T) {
	w := arena(t)
	start := w.Player.Pos
	for range 30 {
		w.Step(Input{Move: West})
	}
	if w.Player.Pos.X >= start.X || w.Player.Pos.X < 21 {
		t.Fatalf("movement/perimeter: %+v", w.Player.Pos)
	}
	n := w.Tick
	w.Step(Input{Pause: true})
	w.Step(Input{Fire: true})
	if w.Status != Paused || w.Tick != n {
		t.Fatal("pause did not freeze")
	}
	w.Step(Input{Pause: true})
	if w.Status != Playing {
		t.Fatal("did not resume")
	}
	w.Step(Input{Restart: true})
	if w.Player.Pos != start || w.Tick != 0 {
		t.Fatal("reset incomplete")
	}
}
func TestWallsAndCooldown(t *testing.T) {
	w := arena(t)
	w.Tiles[3][3] = '+'
	w.Shots = []Shot{{Pos: Point{47, 56}, Heading: East, Friendly: true}}
	w.shots()
	if w.tile(Point{48, 56}) != '.' || len(w.Shots) != 0 {
		t.Fatal("brick survived")
	}
	w.Shots = []Shot{{Pos: Point{16, 56}, Heading: West, Friendly: true}}
	w.shots()
	if w.Tiles[3][0] != '#' || len(w.Shots) != 0 {
		t.Fatal("steel/perimeter failed")
	}
	w.fire(&w.Player, true)
	w.fire(&w.Player, true)
	if len(w.Shots) != 1 {
		t.Fatal("cooldown did not prevent second shot")
	}
}
func TestScoreVictoryAndBaseDefeat(t *testing.T) {
	w := arena(t)
	w.Foes = w.Foes[:1]
	f := w.Foes[0].Pos
	w.Shots = []Shot{{Pos: Point{f.X - 6, f.Y}, Heading: East, Friendly: true}}
	w.Step(Input{})
	if w.Status != Won || w.Score != 100 {
		t.Fatalf("victory=%v score=%d", w.Status, w.Score)
	}
	w = arena(t)
	b := w.Base
	w.Shots = []Shot{{Pos: Point{b.X - 9, b.Y}, Heading: East}}
	w.Step(Input{})
	if w.Status != Lost {
		t.Fatal("base loss should end the level")
	}
}
func TestDeterministic(t *testing.T) {
	a, b := arena(t), arena(t)
	for i := range 300 {
		in := Input{Move: Dir(1 + i%4), Fire: i%3 == 0}
		a.Step(in)
		b.Step(in)
	}
	if !reflect.DeepEqual(a, b) {
		t.Fatal("simulation diverged")
	}
}

func TestRespawnAvoidsOccupiedSpawn(t *testing.T) {
	w := arena(t)
	home := w.Player.Pos
	w.Foes[0].Pos = home
	w.Player.Pos = Point{40, 40}
	w.Shots = []Shot{{Pos: Point{34, 40}, Heading: East}}
	w.shots()
	if w.Lives != 2 || w.Player.Pos == home || w.Status != Playing || !w.walkable(w.Player.Pos) {
		t.Fatalf("unsafe respawn: %+v", w.Player)
	}
	for _, e := range w.Foes {
		if overlaps(w.Player.Pos, e.Pos, 10) {
			t.Fatal("enemy overlaps respawn")
		}
	}
}

func TestFourDirections(t *testing.T) {
	for _, d := range []Dir{North, East, South, West} {
		w := arena(t)
		w.Player.Pos = Point{24, 168}
		p := w.Player.Pos
		w.Step(Input{Move: d})
		if w.Player.Pos != Delta(p, d, 2) || w.Player.Facing != d {
			t.Errorf("direction %v: %+v", d, w.Player)
		}
	}
}
