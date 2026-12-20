package session

import (
	"math/rand/v2"
	"testing"

	"NecroticCommander/internal/geom"
	"NecroticCommander/internal/gesture"
	"NecroticCommander/internal/sim"
)

func newSession() *Session { return New(rand.New(rand.NewPCG(1, 2))) }

// stroke presses, moves and releases over a few ticks.
func stroke(s *Session, from, to geom.Vec) {
	s.Update([]gesture.PointerEvent{{Phase: gesture.Down, Pos: from}})
	s.Update([]gesture.PointerEvent{{Phase: gesture.Move, Pos: to}})
	s.Update([]gesture.PointerEvent{{Phase: gesture.Up, Pos: to}})
}

func TestGesturesCastSpells(t *testing.T) {
	grave := geom.Vec{X: 4, Y: 14}

	s := newSession()
	stroke(s, grave, grave)
	if s.World.Count(sim.Zombie) != 1 {
		t.Error("a tap on a grave should raise it")
	}
	s = newSession()
	stroke(s, grave, geom.Vec{X: 40, Y: 14})
	if s.World.Count(sim.Zombie) != 6 {
		t.Errorf("a drag along a row raised %d, want 6", s.World.Count(sim.Zombie))
	}
	s = newSession()
	stroke(s, geom.Vec{X: 22, Y: 64}, geom.Vec{X: 22, Y: 54})
	if len(s.World.Bolts) != 1 {
		t.Error("a flick by the tower should throw a bolt")
	}
	s = newSession()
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

func TestRestart(t *testing.T) {
	s := newSession()
	tap := []gesture.PointerEvent{{Phase: gesture.Down}, {Phase: gesture.Up}}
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
	for !s.CanRestart() {
		s.Update(nil)
	}
	s.Update(tap)
	if s.World == lost || s.World.Over || s.World.Health != sim.MaxHealth || s.CanRestart() {
		t.Error("a tap after the pause should start a new game")
	}
}
