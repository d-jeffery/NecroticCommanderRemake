// Package session runs one sitting: it feeds gestures to the world and starts a
// new game after a loss. It does not need a window.
package session

import (
	"math/rand/v2"

	"NecroticCommander/internal/gesture"
	"NecroticCommander/internal/sim"
)

// RestartDelay is how long the result stays up before a tap can dismiss it, so
// that a tap meant for the game doesn't.
const RestartDelay = sim.TicksPerSecond

type Session struct {
	World *sim.World

	rng       *rand.Rand
	gestures  *gesture.Recognizer
	overTicks int
}

func New(rng *rand.Rand) *Session {
	return &Session{
		World:    sim.New(rng),
		rng:      rng,
		gestures: gesture.New(sim.CastZoneTop),
	}
}

// Pointers returns the fingers that are down.
func (s *Session) Pointers() []gesture.Pointer { return s.gestures.Pointers() }

// CanRestart reports whether a tap would start a new game.
func (s *Session) CanRestart() bool { return s.World.Over && s.overTicks >= RestartDelay }

// Update advances the session by one tick.
func (s *Session) Update(events []gesture.PointerEvent) {
	for _, g := range s.gestures.Update(events) {
		switch g.Kind {
		case gesture.Tap:
			if s.CanRestart() {
				s.World, s.overTicks = sim.New(s.rng), 0
				return
			}
			s.World.Tap(g.Pos)
		case gesture.Hold:
			s.World.Hold(g.Pos)
		case gesture.Flick:
			s.World.Flick(g.Dir)
		case gesture.Drag:
			s.World.Drag(g.From, g.Pos)
		}
	}
	if s.World.Over {
		s.overTicks++
	}
	s.World.Step()
}
