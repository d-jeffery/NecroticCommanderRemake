package session

import (
	"math/rand/v2"
	"testing"

	"NecroticCommander/internal/geom"
	"NecroticCommander/internal/gesture"
	"NecroticCommander/internal/sim"
)

func newSession(mode sim.Mode) *Session { return New(rand.New(rand.NewPCG(1, 2)), mode) }

// tap is a press and release on the same tick.
var tap = []gesture.PointerEvent{{Phase: gesture.Down}, {Phase: gesture.Up}}

// waitAndTap waits until a tap can dismiss what is on screen, then taps.
func waitAndTap(s *Session) {
	for !s.CanContinue() {
		s.Update(nil)
	}
	s.Update(tap)
}

// stroke presses, moves and releases over a few ticks.
func stroke(s *Session, from, to geom.Vec) {
	s.Update([]gesture.PointerEvent{{Phase: gesture.Down, Pos: from}})
	s.Update([]gesture.PointerEvent{{Phase: gesture.Move, Pos: to}})
	s.Update([]gesture.PointerEvent{{Phase: gesture.Up, Pos: to}})
}

func TestGesturesCastSpells(t *testing.T) {
	grave := geom.Vec{X: 4, Y: 14}

	s := newSession(sim.Endless)
	stroke(s, grave, grave)
	if s.World.Count(sim.Zombie) != 1 {
		t.Error("a tap on a grave should raise it")
	}
	s = newSession(sim.Endless)
	stroke(s, grave, geom.Vec{X: 40, Y: 14})
	if s.World.Count(sim.Zombie) != 6 {
		t.Errorf("a drag along a row raised %d, want 6", s.World.Count(sim.Zombie))
	}
	s = newSession(sim.Endless)
	stroke(s, geom.Vec{X: 22, Y: 64}, geom.Vec{X: 22, Y: 54})
	if len(s.World.Bolts) != 1 {
		t.Error("a flick by the tower should throw a bolt")
	}
	s = newSession(sim.Endless)
	for s.World.Count(sim.Peasant) == 0 {
		s.Update(nil)
	}
	s.Update([]gesture.PointerEvent{{Phase: gesture.Down, Pos: s.World.Units[0].Pos}})
	for range gesture.HoldTicks {
		s.Update(nil)
	}
	if s.World.DrainID != s.World.Units[0].ID {
		t.Error("holding a peasant should drain it")
	}
}

func TestPauseForgetsFingers(t *testing.T) {
	s := newSession(sim.Endless)
	s.Update([]gesture.PointerEvent{{ID: 1, Phase: gesture.Down, Pos: geom.Vec{X: 22, Y: 30}}})
	s.Pause()
	if len(s.Pointers()) != 0 {
		t.Fatal("a paused session still has a finger down")
	}
	s.Update([]gesture.PointerEvent{{ID: 1, Phase: gesture.Up, Pos: geom.Vec{X: 22, Y: 30}}})
	if len(s.Pointers()) != 0 {
		t.Error("a release from before the pause brought the finger back")
	}
}

func TestRestart(t *testing.T) {
	s := newSession(sim.Endless)
	s.World.Health = 0
	s.Update(nil)
	lost := s.World
	if !lost.Over {
		t.Fatal("the game should be over")
	}
	s.Update(tap)
	if s.World != lost {
		t.Fatal("restarted without a pause")
	}
	waitAndTap(s)
	if s.World == lost || s.World.Over || s.World.Health != sim.MaxHealth || s.CanContinue() {
		t.Error("a tap after the pause should start a new game")
	}
}

func TestLessonWaitsForTap(t *testing.T) {
	s := newSession(sim.Guided)
	for s.World.Lesson == sim.NoLesson {
		s.Update(nil)
	}
	if s.World.Lesson != sim.LearnBolt {
		t.Fatalf("first lesson %d, want Nether Bolt", s.World.Lesson)
	}
	s.Update(tap)
	if s.World.Lesson == sim.NoLesson {
		t.Fatal("a tap dismissed the lesson without a pause")
	}
	waitAndTap(s)
	if s.World.Lesson != sim.NoLesson || s.CanContinue() {
		t.Fatal("a tap after the pause should dismiss the lesson")
	}

	// A new game after a loss is guided again.
	s.World.Health = 0
	s.Update(nil)
	waitAndTap(s)
	if s.World.Over || s.World.Mode != sim.Guided {
		t.Fatal("the restart should be guided too")
	}
}

// A tap that dismisses a lesson must not swallow another finger's gesture from
// the same tick. A hold fires only once, so it would be lost for good.
func TestDismissKeepsOtherGestures(t *testing.T) {
	s := newSession(sim.Guided)
	for s.World.Lesson != sim.LearnDrain {
		if s.World.Lesson != sim.NoLesson {
			waitAndTap(s)
		}
		for i := range s.World.Units {
			s.World.Units[i].Health = 0 // clear the wave, to reach the next lesson
		}
		s.Update(nil)
	}
	for !s.CanContinue() {
		s.Update(nil)
	}

	peasant := s.World.Units[0]
	s.Update([]gesture.PointerEvent{{ID: 1, Phase: gesture.Down, Pos: peasant.Pos}})
	for range gesture.HoldTicks - 1 {
		s.Update(nil)
	}
	// The hold becomes due on the same tick as the other finger's tap.
	s.Update([]gesture.PointerEvent{{ID: 2, Phase: gesture.Down}, {ID: 2, Phase: gesture.Up}})
	if s.World.Lesson != sim.NoLesson {
		t.Fatal("the tap should dismiss the lesson")
	}
	if s.World.DrainID != peasant.ID {
		t.Error("the hold on the same tick should start draining")
	}
}
