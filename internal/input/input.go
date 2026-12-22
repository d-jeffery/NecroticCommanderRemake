// Package input reads touches and the mouse's left button as one kind of
// pointer event, in world units.
package input

import (
	"github.com/hajimehoshi/ebiten/v2"

	"NecroticCommander/internal/geom"
	"NecroticCommander/internal/gesture"
	"NecroticCommander/internal/screen"
)

// mouseID cannot clash with a touch, whose IDs are never negative.
const mouseID = -1

// contact is a finger, or the pressed mouse button.
type contact struct {
	id  int
	pos geom.Vec
}

// Reader finds presses and releases by comparing what is down now with the tick
// before. inpututil offers the same for touches, but it looks before
// go-ebiten-mcp adds its simulated ones, and so never sees them.
type Reader struct {
	ids       []ebiten.TouchID
	last, now []contact
	events    []gesture.PointerEvent
	escDown   bool
	back      bool
}

// Back reports whether Esc went down on the last Poll. It is read the same way
// as the pointers, so that go-ebiten-mcp's simulated keys work too.
func (r *Reader) Back() bool { return r.back }

// Poll returns this tick's events. Call it once per Update. The slice is only
// valid until the next call.
func (r *Reader) Poll() []gesture.PointerEvent {
	r.last, r.now = r.now, r.last[:0]
	r.ids = ebiten.AppendTouchIDs(r.ids[:0])
	for _, id := range r.ids {
		x, y := ebiten.TouchPosition(id)
		r.now = append(r.now, contact{int(id), screen.ToWorld(float64(x), float64(y))})
	}
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		x, y := ebiten.CursorPosition()
		r.now = append(r.now, contact{mouseID, screen.ToWorld(float64(x), float64(y))})
	}
	r.events = compare(r.events[:0], r.last, r.now)
	esc := ebiten.IsKeyPressed(ebiten.KeyEscape)
	r.back, r.escDown = esc && !r.escDown, esc
	return r.events
}

// compare appends the events that lead from last to now. A finished touch no
// longer has a position, so its release uses the last known one.
func compare(events []gesture.PointerEvent, last, now []contact) []gesture.PointerEvent {
	for _, c := range last {
		if !contains(now, c.id) {
			events = append(events, gesture.PointerEvent{ID: c.id, Phase: gesture.Up, Pos: c.pos})
		}
	}
	for _, c := range now {
		phase := gesture.Down
		if contains(last, c.id) {
			phase = gesture.Move
		}
		events = append(events, gesture.PointerEvent{ID: c.id, Phase: phase, Pos: c.pos})
	}
	return events
}

func contains(cs []contact, id int) bool {
	for _, c := range cs {
		if c.id == id {
			return true
		}
	}
	return false
}
