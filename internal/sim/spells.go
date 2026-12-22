package sim

import (
	"math"

	"NecroticCommander/internal/geom"
)

// Spells are cast by gesture. Each method takes what the finger did, and finds
// out here what it touched.

// Tap raises the grave at p, or blows up a zombie tapped twice in a row.
func (w *World) Tap(p geom.Vec) {
	if w.paused() {
		return
	}
	// The second tap only has to land on the same zombie, even if another one
	// is now closer.
	if z := w.unit(w.tappedID); z != nil && w.tick-w.tappedAt <= doubleTapTicks && inReach(z.Pos, p) {
		w.tappedID = 0
		w.bomb(z)
		return
	}
	w.tappedID = 0
	if u := w.unitAt(p); u != nil {
		if u.Kind == Zombie && w.Knows(CorpseBomb) {
			w.tappedID, w.tappedAt = u.ID, w.tick
		}
		return
	}
	if g := w.graveAt(p); g != nil {
		w.raise(g)
	}
}

// Drag raises every full grave the finger crossed between from and to.
func (w *World) Drag(from, to geom.Vec) {
	if w.paused() {
		return
	}
	for i := range w.Graves {
		g := &w.Graves[i]
		if g.Full && geom.SegmentDistance(g.Pos, from, to) <= touchReach {
			w.raise(g)
		}
	}
}

// Hold starts draining the peasant at p.
func (w *World) Hold(p geom.Vec) {
	if w.paused() || !w.Knows(DrainSoul) {
		return
	}
	u := w.nearest(p, func(u *Unit) bool { return u.Kind == Peasant && inReach(u.Pos, p) })
	if u != nil && u.ID != w.DrainID {
		w.DrainID = u.ID
		w.emit(DrainStarted, u.Pos)
	}
}

// Flick throws a bolt from the tower. During the cooldown it is remembered, and
// the latest one is thrown when the cooldown ends.
func (w *World) Flick(dir geom.Vec) {
	if w.paused() || !w.Knows(NetherBolt) || dir == (geom.Vec{}) {
		return
	}
	w.queued = dir
	w.stepQueuedBolt()
}

func (w *World) stepQueuedBolt() {
	if w.queued == (geom.Vec{}) || w.tick < w.boltReady {
		return
	}
	dir := w.aim(w.queued)
	w.queued = geom.Vec{}
	if !w.spend(BoltCost) {
		return
	}
	w.boltReady = w.tick + boltCooldown
	w.Bolts = append(w.Bolts, Bolt{Pos: Tower, Dir: dir})
	w.emit(BoltCast, Tower)
}

// aim turns dir towards the peasant closest to that line, if one is near enough.
func (w *World) aim(dir geom.Vec) geom.Vec {
	best, bestAngle := dir.Unit(), aimAssist
	for i := range w.Units {
		if w.Units[i].Kind != Peasant {
			continue
		}
		to := w.Units[i].Pos.Sub(Tower).Unit()
		angle := math.Acos(min(1, max(-1, to.Dot(dir.Unit()))))
		if angle <= bestAngle {
			best, bestAngle = to, angle
		}
	}
	return best
}

func (w *World) raise(g *Grave) {
	// A spell not yet taught does nothing: it isn't a lack of mana.
	if !w.Knows(RaiseDead) || !w.spend(RaiseCost) {
		return
	}
	g.Full = false
	w.addUnit(Zombie, g.Pos)
	w.emit(GraveRaised, g.Pos)
}

func (w *World) bomb(z *Unit) {
	if !w.spend(BombCost) {
		return
	}
	for i := range w.Units {
		u := &w.Units[i]
		away := u.Pos.Sub(z.Pos)
		switch d := away.Len(); {
		case u.ID == z.ID:
		case d <= BombInnerRadius:
			u.Health -= BombInnerDamage
			u.vel = u.vel.Add(away.Unit().Scale(knockInner))
		case d <= BombOuterRadius:
			u.Health -= BombOuterDamage
			u.vel = u.vel.Add(away.Unit().Scale(knockOuter))
		}
	}
	w.emit(Exploded, z.Pos)
	z.Health = 0
	w.removeDead()
}

func (w *World) spend(cost float64) bool {
	if w.Mana < cost {
		w.emit(CannotAfford, Tower)
		return false
	}
	w.Mana -= cost
	return true
}

// TargetAt returns the position of what a finger at p would pick.
func (w *World) TargetAt(p geom.Vec) (pos geom.Vec, ok bool) {
	if u := w.unitAt(p); u != nil {
		return u.Pos, true
	}
	if g := w.graveAt(p); g != nil {
		return g.Pos, true
	}
	return geom.Vec{}, false
}

func (w *World) unitAt(p geom.Vec) *Unit {
	return w.nearest(p, func(u *Unit) bool { return inReach(u.Pos, p) })
}

// graveAt returns the full grave at p. Graves' touch areas don't overlap.
func (w *World) graveAt(p geom.Vec) *Grave {
	for i := range w.Graves {
		if g := &w.Graves[i]; g.Full && inReach(g.Pos, p) {
			return g
		}
	}
	return nil
}

// inReach reports whether p is inside the square touch area around target.
func inReach(target, p geom.Vec) bool {
	return math.Abs(target.X-p.X) <= touchReach && math.Abs(target.Y-p.Y) <= touchReach
}
