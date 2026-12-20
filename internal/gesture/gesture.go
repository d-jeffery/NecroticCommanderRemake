// Package gesture turns pointer events into taps, holds, flicks and drags. It
// knows what a finger did and where, but nothing about what it touched.
package gesture

import "NecroticCommander/internal/geom"

// Recognition thresholds. Distances are in world units, times in ticks (60 per
// second).
const (
	HoldTicks     = 15 // pressed this long without moving is a hold; released sooner is a tap
	FlickMaxTicks = 18
	MoveDistance  = 2.0 // moving this far from the start is no longer a tap or hold
	FlickDistance = 4.0
)

type Phase int

const (
	Down Phase = iota
	Move
	Up
)

// PointerEvent is one change to a finger or to the mouse's left button.
type PointerEvent struct {
	ID    int
	Phase Phase
	Pos   geom.Vec
}

type Kind int

const (
	Tap   Kind = iota
	Hold       // sent once, while the finger is still down
	Flick      // Dir is set
	Drag       // sent for every movement, from From to Pos
)

type Gesture struct {
	Kind Kind
	Pos  geom.Vec
	From geom.Vec
	Dir  geom.Vec
}

// Pointer is a finger that is currently down.
type Pointer struct {
	ID    int
	Pos   geom.Vec
	start geom.Vec

	ticks        int
	inCastZone   bool
	moved        bool
	held         bool
	dragging     bool
	lastDragSent geom.Vec
}

// Recognizer follows every finger separately.
type Recognizer struct {
	castZoneTop float64
	pointers    []Pointer // a slice, so that gestures come out in a fixed order
}

// New returns a Recognizer. Presses that start at or below castZoneTop can
// become flicks; presses above it can become drags.
func New(castZoneTop float64) *Recognizer {
	return &Recognizer{castZoneTop: castZoneTop}
}

// Pointers returns the fingers that are down. The slice is only valid until the
// next Update.
func (r *Recognizer) Pointers() []Pointer { return r.pointers }

// Update handles one tick's events. Call it exactly once per tick, even when
// there are none, because holds depend on time passing.
func (r *Recognizer) Update(events []PointerEvent) []Gesture {
	var out []Gesture
	for i := range r.pointers {
		r.pointers[i].ticks++
	}
	for _, e := range events {
		i := r.find(e.ID)
		if e.Phase == Down {
			p := Pointer{ID: e.ID, Pos: e.Pos, start: e.Pos, lastDragSent: e.Pos, inCastZone: e.Pos.Y >= r.castZoneTop}
			if i >= 0 {
				r.pointers[i] = p
			} else {
				r.pointers = append(r.pointers, p)
			}
			continue
		}
		if i < 0 {
			continue
		}
		p := &r.pointers[i]
		out = p.move(e.Pos, out)
		if e.Phase == Up {
			out = p.release(out)
			r.pointers = append(r.pointers[:i], r.pointers[i+1:]...)
		}
	}
	for i := range r.pointers {
		p := &r.pointers[i]
		if !p.moved && !p.held && p.ticks >= HoldTicks {
			p.held = true
			out = append(out, Gesture{Kind: Hold, Pos: p.Pos})
		}
	}
	return out
}

func (r *Recognizer) find(id int) int {
	for i := range r.pointers {
		if r.pointers[i].ID == id {
			return i
		}
	}
	return -1
}

func (p *Pointer) move(pos geom.Vec, out []Gesture) []Gesture {
	p.Pos = pos
	if !p.moved && pos.Distance(p.start) >= MoveDistance {
		p.moved = true
		p.dragging = !p.inCastZone && !p.held
	}
	if p.dragging && pos != p.lastDragSent {
		out = append(out, Gesture{Kind: Drag, From: p.lastDragSent, Pos: pos})
		p.lastDragSent = pos
	}
	return out
}

func (p *Pointer) release(out []Gesture) []Gesture {
	switch {
	case p.held || p.dragging:
	case !p.moved && p.ticks < HoldTicks:
		out = append(out, Gesture{Kind: Tap, Pos: p.Pos})
	case p.inCastZone && p.ticks <= FlickMaxTicks && p.Pos.Distance(p.start) >= FlickDistance:
		out = append(out, Gesture{Kind: Flick, Pos: p.Pos, From: p.start, Dir: p.Pos.Sub(p.start).Unit()})
	}
	return out
}
