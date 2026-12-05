package game

// BonusKind identifies one of the seven prototype campaign pickups.
type BonusKind uint8

const (
	ExtraLife BonusKind = 1 + iota
	Shield
	Power
	Speed
	Freeze
	Blast
	Fortify
)

// All durations are simulation ticks at 60 TPS, not wall-clock time.
const (
	ShieldTicks  = 8 * 60
	PowerTicks   = 12 * 60
	SpeedTicks   = 10 * 60
	FreezeTicks  = 6 * 60
	FortifyTicks = 10 * 60
)

type Pickup struct {
	Kind BonusKind
	Pos  Point
}

func (b BonusKind) Label() string {
	switch b {
	case ExtraLife:
		return "LIFE"
	case Shield:
		return "SHIELD"
	case Power:
		return "POWER"
	case Speed:
		return "SPEED"
	case Freeze:
		return "FREEZE"
	case Blast:
		return "BLAST"
	case Fortify:
		return "FORTIFY"
	default:
		return "?"
	}
}

func (w *World) collect() {
	w.collectFor(false)
}

func (w *World) collectSecond() { w.collectFor(true) }

func (w *World) collectFor(second bool) {
	tank, lives, shield, power, speed := &w.Player, &w.Lives, &w.ShieldUntil, &w.PowerUntil, &w.SpeedUntil
	if second {
		tank, lives, shield, power, speed = &w.Second.Tank, &w.Second.Lives, &w.Second.ShieldUntil, &w.Second.PowerUntil, &w.Second.SpeedUntil
	}
	keep := w.Pickups[:0]
	for _, pickup := range w.Pickups {
		if !overlaps(tank.Pos, pickup.Pos, 6) {
			keep = append(keep, pickup)
			continue
		}
		switch pickup.Kind {
		case ExtraLife:
			(*lives)++
		case Shield:
			*shield = w.Tick + ShieldTicks
		case Power:
			*power = w.Tick + PowerTicks
		case Speed:
			*speed = w.Tick + SpeedTicks
		case Freeze:
			w.FreezeUntil = w.Tick + FreezeTicks
		case Blast:
			w.Score += len(w.Foes) * 100
			clear(w.Foes)
			w.Foes = w.Foes[:0]
		case Fortify:
			w.FortifyUntil = w.Tick + FortifyTicks
		}
		w.Score += 25
		w.LastPickup = pickup.Kind
		w.LastPickupUntil = w.Tick + 2*60
	}
	w.Pickups = keep
}
