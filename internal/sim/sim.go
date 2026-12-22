// Package sim holds the rules of the game. It advances one tick at a time and
// never reads a clock, so the same seed and inputs always give the same game.
package sim

import (
	"math"
	"math/rand/v2"
	"slices"

	"NecroticCommander/internal/geom"
)

const TicksPerSecond = 60

// The field, in world units. Y points down.
const (
	FieldWidth  = 44.0
	FieldBottom = 66.0

	// CastZoneTop is the lower edge of the last row of graves' touch area.
	CastZoneTop = 52.5
)

// Tower is where the necromancer stands.
var Tower = geom.Vec{X: 22, Y: 58}

const (
	UnitRadius  = 1.5
	TowerRadius = 2.0

	MaxHealth     = 100.0
	MaxMana       = 100.0
	PeasantHealth = 100.0
	ZombieHealth  = 150.0

	BoltCost  = 10.0
	RaiseCost = 10.0
	BombCost  = 20.0

	BoltDamage = 50.0
	BoltRadius = 1.0
	BoltSpeed  = 60.0 // units per second

	BombInnerRadius = 4.0
	BombOuterRadius = 8.0
	BombInnerDamage = 175.0
	BombOuterDamage = 75.0
)

const (
	boltCooldown   = TicksPerSecond / 2
	doubleTapTicks = 18
	waveDelay      = 2 * TicksPerSecond
	refillEvery    = 10 // waves

	regenMana  = 5.0
	regenEvery = 2 * TicksPerSecond

	drainDamage = 12.0 // per second
	drainMana   = 10.0 // per second

	minSpeed     = 5.0 // units per second
	maxSpeed     = 6.0
	drainedSpeed = 3.0

	contactDamage = 60.0 // per second, to each side
	contactGap    = 0.3  // how close counts as touching

	knockInner = 60.0 // units per second
	knockOuter = 30.0

	// steering is the share of the gap between current and wanted velocity
	// closed on each tick. It is also how quickly a knockback wears off.
	steering = 0.08

	// huddleTop is the highest point outnumbered peasants gather at: on the
	// field, below the wave number. They arrive above the screen, and would
	// otherwise huddle out of sight.
	huddleTop = 10.5

	touchReach  = 2.5 // half the size of a target's touch area
	aimAssist   = 10 * math.Pi / 180
	wanderRange = 4.0
)

type Kind int

const (
	Peasant Kind = iota
	Zombie
)

type Unit struct {
	ID     int
	Kind   Kind
	Pos    geom.Vec
	Health float64

	vel    geom.Vec
	speed  float64
	wander geom.Vec
}

// MaxHealth returns the health the unit started with.
func (u *Unit) MaxHealth() float64 {
	if u.Kind == Zombie {
		return ZombieHealth
	}
	return PeasantHealth
}

type Grave struct {
	Pos  geom.Vec
	Full bool
}

type Bolt struct{ Pos, Dir geom.Vec }

type EventKind int

const (
	BoltCast EventKind = iota
	BoltHit
	UnitDied
	GraveRaised
	GravesRefilled
	Exploded
	DrainStarted
	CannotAfford
	WaveStarted
	GameOver
)

// Event tells the renderer that something happened.
type Event struct {
	Kind EventKind
	Pos  geom.Vec
}

type World struct {
	Health float64
	Mana   float64
	Wave   int
	Over   bool
	Mode   Mode

	// Lesson is the one on screen. The game waits while it is up.
	Lesson Lesson

	Units  []Unit
	Graves []Grave
	Bolts  []Bolt

	// DrainID is the unit being drained, or 0 for none.
	DrainID int

	rng       *rand.Rand
	tick      int
	nextID    int
	waveTimer int
	regen     int
	boltReady int      // the tick the next bolt can be cast
	queued    geom.Vec // direction of a flick waiting for the cooldown
	tappedID  int      // the zombie the last tap picked
	tappedAt  int
	known     int // how many spells, in order, can be cast
	events    []Event
}

func New(rng *rand.Rand, mode Mode) *World {
	w := &World{Health: MaxHealth, Mana: MaxMana, Mode: mode, rng: rng, waveTimer: waveDelay, known: spellCount}
	if mode == Guided {
		w.known = 0
	}
	for _, x := range []float64{4, 10, 16, 28, 34, 40} {
		for y := 14.0; y <= 50; y += 6 {
			w.Graves = append(w.Graves, Grave{Pos: geom.Vec{X: x, Y: y}, Full: true})
		}
	}
	return w
}

// TakeEvents returns what has happened since the last call.
func (w *World) TakeEvents() []Event {
	e := w.events
	w.events = nil
	return e
}

func (w *World) emit(k EventKind, pos geom.Vec) {
	w.events = append(w.events, Event{k, pos})
}

// Count returns how many units of a kind are alive.
func (w *World) Count(k Kind) int {
	n := 0
	for i := range w.Units {
		if w.Units[i].Kind == k {
			n++
		}
	}
	return n
}

func (w *World) unit(id int) *Unit {
	if i := slices.IndexFunc(w.Units, func(u Unit) bool { return u.ID == id }); i >= 0 {
		return &w.Units[i]
	}
	return nil
}

func (w *World) addUnit(k Kind, pos geom.Vec) *Unit {
	w.nextID++
	u := Unit{ID: w.nextID, Kind: k, Pos: pos, wander: pos}
	u.Health = u.MaxHealth()
	u.speed = minSpeed + w.rng.Float64()*(maxSpeed-minSpeed)
	w.Units = append(w.Units, u)
	return &w.Units[len(w.Units)-1]
}

// Step advances the game by one tick.
func (w *World) Step() {
	if w.paused() {
		return
	}
	w.tick++
	w.stepWaves()
	w.stepMana()
	w.stepQueuedBolt()
	w.stepBolts()
	w.removeDead()
	w.moveUnits()
	w.fight()
	w.removeDead()
	if w.Health <= 0 {
		w.Health = 0
		w.Over = true
		w.emit(GameOver, Tower)
	}
}

func (w *World) stepWaves() {
	if w.Count(Peasant) > 0 {
		w.waveTimer = waveDelay
		return
	}
	if w.waveTimer--; w.waveTimer > 0 {
		return
	}
	w.Wave++
	for range w.Wave {
		w.addUnit(Peasant, geom.Vec{X: 7 + w.rng.Float64()*30, Y: -2})
	}
	w.emit(WaveStarted, geom.Vec{})
	if w.Wave%refillEvery == 0 {
		for i := range w.Graves {
			w.Graves[i].Full = true
		}
		w.emit(GravesRefilled, geom.Vec{})
	}
	w.teach()
}

func (w *World) stepMana() {
	if u := w.unit(w.DrainID); u != nil {
		u.Health -= drainDamage / TicksPerSecond
		w.Mana += drainMana / TicksPerSecond
	}
	if w.Mana < MaxMana {
		if w.regen++; w.regen >= regenEvery {
			w.regen = 0
			w.Mana += regenMana
		}
	}
	w.Mana = min(w.Mana, MaxMana)
}

func (w *World) stepBolts() {
	w.Bolts = slices.DeleteFunc(w.Bolts, func(b Bolt) bool {
		return b.Pos.X < -2 || b.Pos.X > FieldWidth+2 || b.Pos.Y < -4 || b.Pos.Y > 82
	})
	kept := w.Bolts[:0]
	for _, b := range w.Bolts {
		b.Pos = b.Pos.Add(b.Dir.Scale(BoltSpeed / TicksPerSecond))
		if u := w.nearest(b.Pos, func(u *Unit) bool {
			return u.Health > 0 && u.Pos.Distance(b.Pos) < BoltRadius+UnitRadius
		}); u != nil {
			u.Health -= BoltDamage
			w.emit(BoltHit, b.Pos)
			continue
		}
		kept = append(kept, b)
	}
	w.Bolts = kept
}

// nearest returns the closest unit to p that ok accepts, or nil.
func (w *World) nearest(p geom.Vec, ok func(*Unit) bool) *Unit {
	var best *Unit
	for i := range w.Units {
		u := &w.Units[i]
		if ok(u) && (best == nil || u.Pos.Distance(p) < best.Pos.Distance(p)) {
			best = u
		}
	}
	return best
}

func (w *World) removeDead() {
	w.Units = slices.DeleteFunc(w.Units, func(u Unit) bool {
		if u.Health > 0 {
			return false
		}
		w.emit(UnitDied, u.Pos)
		if u.ID == w.DrainID {
			w.DrainID = 0
		}
		return true
	})
}

func (w *World) moveUnits() {
	peasants, zombies := w.Count(Peasant), w.Count(Zombie)
	var huddle geom.Vec
	for i := range w.Units {
		if w.Units[i].Kind == Peasant {
			huddle = huddle.Add(w.Units[i].Pos.Scale(1 / float64(peasants)))
		}
	}

	// Choose every target before anyone moves, so that order doesn't matter.
	targets := make([]geom.Vec, len(w.Units))
	for i := range w.Units {
		u := &w.Units[i]
		enemy := w.nearest(u.Pos, func(o *Unit) bool { return o.Kind != u.Kind })
		switch {
		case u.Kind == Peasant && zombies > peasants:
			targets[i] = geom.Vec{X: huddle.X, Y: max(huddleTop, huddle.Y)}
		case enemy != nil:
			targets[i] = enemy.Pos
		case u.Kind == Peasant:
			targets[i] = Tower
		default:
			if u.Pos.Distance(u.wander) < 0.5 {
				u.wander = inField(u.Pos.Add(geom.Vec{
					X: (w.rng.Float64()*2 - 1) * wanderRange,
					Y: (w.rng.Float64()*2 - 1) * wanderRange,
				}))
			}
			targets[i] = u.wander
		}
	}

	for i := range w.Units {
		u := &w.Units[i]
		speed := u.speed
		if u.ID == w.DrainID {
			speed = drainedSpeed
		}
		to := targets[i].Sub(u.Pos)
		// Slow down on arrival rather than jittering around the target.
		want := to.Unit().Scale(min(speed, to.Len()*TicksPerSecond*steering))
		u.vel = u.vel.Add(want.Sub(u.vel).Scale(steering))
		u.Pos = u.Pos.Add(u.vel.Scale(1.0 / TicksPerSecond))
	}
	w.separate()
}

// separate pushes overlapping units apart, and out of the tower.
func (w *World) separate() {
	for i := range w.Units {
		for j := i + 1; j < len(w.Units); j++ {
			a, b := &w.Units[i], &w.Units[j]
			gap := b.Pos.Sub(a.Pos)
			overlap := 2*UnitRadius - gap.Len()
			if overlap <= 0 {
				continue
			}
			dir := gap.Unit()
			if dir == (geom.Vec{}) {
				dir = geom.Vec{X: 1}
			}
			push := dir.Scale(overlap / 4)
			a.Pos = a.Pos.Sub(push)
			b.Pos = b.Pos.Add(push)
		}
	}
	for i := range w.Units {
		u := &w.Units[i]
		if away := u.Pos.Sub(Tower); away.Len() < TowerRadius+UnitRadius {
			dir := away.Unit()
			if dir == (geom.Vec{}) {
				dir = geom.Vec{Y: -1}
			}
			u.Pos = Tower.Add(dir.Scale(TowerRadius + UnitRadius))
		}
		u.Pos = inField(u.Pos)
	}
}

// inField keeps a position on the field. Units may be a little above the top,
// because that is where peasants arrive from.
func inField(p geom.Vec) geom.Vec {
	return geom.Vec{
		X: min(FieldWidth-UnitRadius, max(UnitRadius, p.X)),
		Y: min(FieldBottom-UnitRadius, max(-3, p.Y)),
	}
}

func (w *World) fight() {
	const damage = contactDamage / TicksPerSecond
	for i := range w.Units {
		a := &w.Units[i]
		if a.Kind == Peasant && a.Pos.Distance(Tower) < TowerRadius+UnitRadius+contactGap {
			w.Health -= damage
		}
		for j := i + 1; j < len(w.Units); j++ {
			b := &w.Units[j]
			if a.Kind != b.Kind && a.Pos.Distance(b.Pos) < 2*UnitRadius+contactGap {
				a.Health -= damage
				b.Health -= damage
			}
		}
	}
}
