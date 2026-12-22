// Package session runs one sitting: it feeds gestures to the world and starts a
// new game after a loss. It does not need a window.
package session

import (
	"math/rand/v2"

	"NecroticCommander/internal/gesture"
	"NecroticCommander/internal/sim"
)

// ContinueDelay is how long a lesson or the result stays up before a tap can
// dismiss it, so that a tap meant for the game doesn't.
const ContinueDelay = sim.TicksPerSecond

type Session struct {
	World *sim.World

	rng       *rand.Rand
	mode      sim.Mode
	gestures  *gesture.Recognizer
	waitTicks int // how long the game has been waiting for a tap
}

func New(rng *rand.Rand, mode sim.Mode) *Session {
	return &Session{
		World:    sim.New(rng, mode),
		rng:      rng,
		mode:     mode,
		gestures: gesture.New(sim.CastZoneTop),
	}
}

// Pointers returns the fingers that are down.
func (s *Session) Pointers() []gesture.Pointer { return s.gestures.Pointers() }

// Waiting reports whether the game is stopped until a tap: for a lesson, or
// because it is over.
func (s *Session) Waiting() bool { return s.World.Over || s.World.Lesson != sim.NoLesson }

// CanContinue reports whether a tap would dismiss the lesson or start a new
// game.
func (s *Session) CanContinue() bool { return s.Waiting() && s.waitTicks >= ContinueDelay }

// Pause forgets the fingers that are down, before the game stops reading
// them. A finger lifted while it waits would otherwise stay down, and become a
// hold when the game goes on.
func (s *Session) Pause() { s.gestures = gesture.New(sim.CastZoneTop) }

// Update advances the session by one tick.
func (s *Session) Update(events []gesture.PointerEvent) {
	for _, g := range s.gestures.Update(events) {
		switch g.Kind {
		case gesture.Tap:
			if s.CanContinue() {
				if s.World.Over {
					s.World = sim.New(s.rng, s.mode)
				} else {
					s.World.Dismiss()
				}
				s.waitTicks = 0
				// Other fingers' gestures from this tick still count.
				continue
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
	if s.Waiting() {
		s.waitTicks++
	}
	s.World.Step()
}
