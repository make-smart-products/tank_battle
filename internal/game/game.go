// Package game implements the deterministic simulation without a graphics dependency.
package game

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
)

const Cell = 16

type Point struct{ X, Y int }
type Dir uint8

const (
	Stay Dir = iota
	North
	East
	South
	West
)

var offsets = [...]Point{{0, 0}, {0, -1}, {1, 0}, {0, 1}, {-1, 0}}

type Status uint8

const (
	Playing Status = iota
	Paused
	Won
	Lost
)

type Input struct {
	Move                 Dir
	Fire, Pause, Restart bool
}
type EnemyKind uint8

const (
	Standard EnemyKind = iota
	Scout
	Armor
	Gunner
)

type Tank struct {
	Kind     EnemyKind
	Health   int
	Pos      Point
	Facing   Dir
	Cooldown int
}
type Shot struct {
	Pos      Point
	Heading  Dir
	Friendly bool
}
type Level struct {
	Name string
	Rows []string
}
type World struct {
	Coop                                                           bool
	Second                                                         Teammate
	Level                                                          Level
	Tiles                                                          [][]byte
	Player                                                         Tank
	Foes                                                           []Tank
	Shots                                                          []Shot
	Base                                                           Point
	Status                                                         Status
	Lives, Score, Tick                                             int
	Pickups                                                        []Pickup
	ShieldUntil, PowerUntil, SpeedUntil, FreezeUntil, FortifyUntil int
	LastPickup                                                     BonusKind
	BaseDestroyed                                                  bool
	Slide                                                          Dir
	SlideTicks                                                     int
	LastPickupUntil                                                int
}

func Parse(raw []byte) (Level, error) {
	var l Level
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(&l); err != nil {
		return l, fmt.Errorf("decode level: %w", err)
	}
	if err := d.Decode(new(any)); err != io.EOF {
		return l, fmt.Errorf("unexpected data after level")
	}
	if l.Name == "" || len(l.Rows) < 5 || len(l.Rows) > 60 {
		return l, fmt.Errorf("invalid level name or height")
	}
	width := len(l.Rows[0])
	if width < 5 || width > 60 {
		return l, fmt.Errorf("invalid level width")
	}
	var player, base, foes int
	for y, row := range l.Rows {
		if len(row) != width {
			return l, fmt.Errorf("ragged row %d", y)
		}
		for x, c := range []byte(row) {
			if (x == 0 || x == width-1 || y == 0 || y == len(l.Rows)-1) && c != '#' {
				return l, fmt.Errorf("open perimeter")
			}
			switch c {
			case '#', '+', '.', '1', '2', '3', '4', '5', '6', '7', '~', '^', '=':
			case 'p':
				player++
			case 'B':
				base++
			case 'e', 'f', 'h', 'g':
				foes++
			default:
				return l, fmt.Errorf("unknown tile %q", c)
			}
		}
	}
	if player != 1 || base != 1 || foes < 1 || foes > 20 {
		return l, fmt.Errorf("need one player, one base, and 1-20 enemies")
	}
	return l, nil
}
func New(l Level) *World {
	w := &World{Level: l, Lives: 3}
	for y, row := range l.Rows {
		tiles := []byte(row)
		for x, c := range tiles {
			p := Point{x*Cell + Cell/2, y*Cell + Cell/2}
			switch c {
			case 'p':
				w.Player = Tank{Pos: p, Facing: North}
				tiles[x] = '.'
			case 'e', 'f', 'h', 'g':
				kind, hp := Standard, 1
				switch c {
				case 'f':
					kind = Scout
				case 'h':
					kind, hp = Armor, 2
				case 'g':
					kind = Gunner
				}
				w.Foes = append(w.Foes, Tank{Pos: p, Facing: South, Cooldown: 20 + 20*len(w.Foes), Kind: kind, Health: hp})
				tiles[x] = '.'
			case '1', '2', '3', '4', '5', '6', '7':
				w.Pickups = append(w.Pickups, Pickup{Kind: BonusKind(c - '0'), Pos: p})
				tiles[x] = '.'
			case 'B':
				w.Base = p
			}
		}
		w.Tiles = append(w.Tiles, tiles)
	}
	return w
}
func Delta(p Point, d Dir, n int) Point {
	if d > West {
		return p
	}
	o := offsets[d]
	return Point{p.X + n*o.X, p.Y + n*o.Y}
}
func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
func overlaps(p, q Point, n int) bool { return abs(p.X-q.X) <= n && abs(p.Y-q.Y) <= n }
func (w *World) tile(p Point) byte {
	if p.X < 0 || p.Y < 0 || p.Y/Cell >= len(w.Tiles) || p.X/Cell >= len(w.Tiles[0]) {
		return '#'
	}
	return w.Tiles[p.Y/Cell][p.X/Cell]
}
func (w *World) walkable(p Point) bool {
	for _, dx := range []int{-5, 5} {
		for _, dy := range []int{-5, 5} {
			if c := w.tile(Point{p.X + dx, p.Y + dy}); c != '.' && c != '^' && c != '=' {
				return false
			}
		}
	}
	return true
}
func (w *World) move(t *Tank, d Dir, speed, enemyIndex int) bool {
	if d == Stay || d > West {
		return false
	}
	t.Facing = d
	p := Delta(t.Pos, d, speed)
	if !w.walkable(p) {
		return false
	}
	if t != &w.Player && w.Lives > 0 && overlaps(p, w.Player.Pos, 10) {
		return false
	}
	if w.Coop && w.Second.Lives > 0 && t != &w.Second.Tank && overlaps(p, w.Second.Tank.Pos, 10) {
		return false
	}
	for i, e := range w.Foes {
		if i != enemyIndex && overlaps(p, e.Pos, 10) {
			return false
		}
	}
	t.Pos = p
	return true
}
func (w *World) fire(t *Tank, friendly bool) {
	if t.Cooldown > 0 {
		return
	}
	t.Cooldown = 20
	if !friendly {
		t.Cooldown = 80
		if t.Kind == Gunner {
			t.Cooldown = 50
		}
		if w.Coop {
			t.Cooldown = t.Cooldown * 3 / 4
		}
	} else if (t == &w.Second.Tank && w.Tick < w.Second.PowerUntil) || (t != &w.Second.Tank && w.Tick < w.PowerUntil) {
		t.Cooldown = 9
	}
	w.Shots = append(w.Shots, Shot{Pos: Delta(t.Pos, t.Facing, 5), Heading: t.Facing, Friendly: friendly})
}
func (w *World) spawn() Point {
	for y, row := range w.Level.Rows {
		for x, c := range []byte(row) {
			if c == 'p' {
				return Point{x*Cell + Cell/2, y*Cell + Cell/2}
			}
		}
	}
	return w.Player.Pos
}
func (w *World) respawn() (Point, bool) {
	var teammate *Tank
	if w.Coop && w.Second.Lives > 0 {
		teammate = &w.Second.Tank
	}
	return w.respawnNear(w.spawn(), teammate)
}
func (w *World) respawnNear(preferred Point, teammate *Tank) (Point, bool) {
	best, found, distance := Point{}, false, 0
	for y, row := range w.Tiles {
		for x := range row {
			p := Point{x*Cell + Cell/2, y*Cell + Cell/2}
			if !w.walkable(p) || (teammate != nil && overlaps(p, teammate.Pos, 10)) {
				continue
			}
			occupied := false
			for _, e := range w.Foes {
				if overlaps(p, e.Pos, 10) {
					occupied = true
					break
				}
			}
			if occupied {
				continue
			}
			d := abs(p.X-preferred.X) + abs(p.Y-preferred.Y)
			if !found || d < distance {
				best, found, distance = p, true, d
			}
		}
	}
	return best, found
}

func (w *World) shots() {
	survivors := w.Shots[:0]
	for _, s := range w.Shots {
		alive := true
		for range 3 {
			s.Pos = Delta(s.Pos, s.Heading, 1)
			switch w.tile(s.Pos) {
			case '#':
				alive = false
			case '+':
				w.Tiles[s.Pos.Y/Cell][s.Pos.X/Cell] = '.'
				alive = false
			case 'B':
				if !s.Friendly && w.Tick >= w.FortifyUntil {
					w.Status = Lost
					w.BaseDestroyed = true
				}
				alive = false

			}
			if !alive {
				break
			}
			if s.Friendly {
				for i, e := range w.Foes {
					if overlaps(s.Pos, e.Pos, 5) {
						if e.Health > 1 {
							w.Foes[i].Health--
						} else {
							w.Foes = append(w.Foes[:i], w.Foes[i+1:]...)
							w.Score += 100
						}
						alive = false
						break
					}
				}
			} else if w.Lives > 0 && overlaps(s.Pos, w.Player.Pos, 5) {
				alive = false
				w.hitPlayer(false)
			} else if w.Coop && w.Second.Lives > 0 && overlaps(s.Pos, w.Second.Tank.Pos, 5) {
				alive = false
				w.hitPlayer(true)

			}
			if !alive {
				break
			}
		}
		if alive {
			survivors = append(survivors, s)
		}
		if w.Status == Lost {
			break
		}
	}
	w.Shots = survivors
}
func (w *World) Step(in Input) { w.step(in, Input{}) }

func (w *World) step(in, second Input) {
	if in.Restart {
		coop := w.Coop
		*w = *New(w.Level)
		if coop {
			w.EnableCoop()
		}
		return
	}
	if in.Pause || second.Pause {
		switch w.Status {
		case Playing:
			w.Status = Paused
		case Paused:
			w.Status = Playing
		}
		return
	}
	if w.Status != Playing {
		return
	}
	w.Tick++

	firstTurn := func() {
		if w.Lives > 0 {
			w.stepPlayer(&w.Player, in, w.SpeedUntil, &w.Slide, &w.SlideTicks)
			w.collect()
			if in.Fire {
				w.fire(&w.Player, true)
			}
		}
	}
	secondTurn := func() {
		if w.Coop && w.Second.Lives > 0 {
			w.stepPlayer(&w.Second.Tank, second, w.Second.SpeedUntil, &w.Second.Slide, &w.Second.SlideTicks)
			w.collectSecond()
			if second.Fire {
				w.fire(&w.Second.Tank, true)
			}
		}
	}
	if w.Coop && w.Tick%2 == 0 {
		secondTurn()
		firstTurn()
	} else {
		firstTurn()
		secondTurn()
	}
	if len(w.Foes) == 0 {
		w.Status = Won
		w.Shots = nil
		return
	}
	if w.Tick >= w.FreezeUntil {
		for i := range w.Foes {
			e := &w.Foes[i]
			if e.Cooldown > 0 {
				e.Cooldown--
			}
			if (w.Tick+i)%2 == 0 {
				speed := 1
				if e.Kind == Scout {
					speed = 2
				}
				for k := range 4 {
					if w.move(e, Dir(1+(int(e.Facing)-1+k)%4), speed, i) {
						break
					}
				}
			}
			if w.Tick > 45 {
				w.fire(e, false)
			}
		}
	}
	w.shots()
	if w.Status == Playing && len(w.Foes) == 0 {
		w.Status = Won
	}
}
