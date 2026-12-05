package game

// Teammate holds state that is not shared with the first player.
type Teammate struct {
	Tank                                Tank
	Lives                               int
	ShieldUntil, PowerUntil, SpeedUntil int
	Slide                               Dir
	SlideTicks                          int
}

// EnableCoop adds a second player on a clear tile next to the first spawn.
func (w *World) EnableCoop() {
	if w.Coop {
		return
	}
	w.Coop = true
	w.Second.Lives = 3
	var protect *Tank
	if w.Lives > 0 {
		protect = &w.Player
	}
	if p, ok := w.respawnNear(Delta(w.spawn(), East, Cell), protect); ok {
		w.Second.Tank = Tank{Pos: p, Facing: North}
	} else {
		w.Second.Lives = 0
	}
}

// StepCoop advances one simulation tick with simultaneous inputs. The movement
// update order alternates so neither player owns a contested tile every tick.
func (w *World) StepCoop(first, second Input) {
	w.step(first, second)
}

func (w *World) stepPlayer(t *Tank, in Input, speedUntil int, slide *Dir, slideTicks *int) {
	if t.Cooldown > 0 {
		t.Cooldown--
	}
	speed := 2
	if w.Tick < speedUntil {
		speed = 3
	}
	direction := in.Move
	if direction == Stay && *slideTicks > 0 {
		direction = *slide
		(*slideTicks)--
	}
	if w.move(t, direction, speed, -1) {
		if w.tile(t.Pos) == '=' && in.Move != Stay {
			*slide, *slideTicks = direction, 6
		}
	} else {
		*slideTicks = 0
	}
}

func (w *World) hitPlayer(second bool) {
	t, lives, shield, skid := &w.Player, &w.Lives, w.ShieldUntil, &w.SlideTicks
	var protect *Tank
	target := w.spawn()
	if second {
		t, lives, shield, skid = &w.Second.Tank, &w.Second.Lives, w.Second.ShieldUntil, &w.Second.SlideTicks
		if w.Lives > 0 {
			protect = &w.Player
		}
		target = Delta(target, East, Cell)
	} else if w.Coop && w.Second.Lives > 0 {
		protect = &w.Second.Tank
	}
	if w.Tick < shield {
		return
	}
	(*lives)--
	*skid = 0
	if *lives > 0 {
		if p, ok := w.respawnNear(target, protect); ok {
			*t = Tank{Pos: p, Facing: North, Cooldown: 20}
		} else {
			*lives = 0
		}
	}
	if w.Lives == 0 && (!w.Coop || w.Second.Lives == 0) {
		w.Status = Lost
	}
}
