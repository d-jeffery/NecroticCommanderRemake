package sim

import (
	"math/rand/v2"
	"testing"
)

func guided() *World { return New(rand.New(rand.NewPCG(1, 2)), Guided) }

// nextWave clears the field and steps until the next wave starts.
func nextWave(t *testing.T, w *World) {
	t.Helper()
	w.Units = nil
	wave := w.Wave
	for range waveDelay + 1 {
		w.Step()
		if w.Wave > wave {
			return
		}
	}
	t.Fatalf("wave %d never started", wave+1)
}

func TestGuidedTeachesOneSpellPerWave(t *testing.T) {
	w := guided()
	for s := range Spell(spellCount) {
		if w.Knows(s) {
			t.Fatalf("spell %d known before its wave", s)
		}
	}
	want := []Lesson{LearnBolt, LearnDrain, LearnRaise, LearnBomb}
	for i, lesson := range want {
		nextWave(t, w)
		if w.Lesson != lesson {
			t.Fatalf("wave %d: lesson %d, want %d", w.Wave, w.Lesson, lesson)
		}
		s, ok := lesson.Spell()
		if !ok || s != Spell(i) {
			t.Fatalf("lesson %d teaches %d, %v", lesson, s, ok)
		}
		for later := Spell(i + 1); later < spellCount; later++ {
			if w.Knows(later) {
				t.Fatalf("wave %d: spell %d known too early", w.Wave, later)
			}
		}
		if !w.Knows(s) {
			t.Fatalf("wave %d: spell %d not learned", w.Wave, s)
		}
		w.Dismiss()
	}
	for w.Wave < refillEvery-1 {
		nextWave(t, w)
		if w.Lesson != NoLesson {
			t.Fatalf("wave %d: unexpected lesson %d", w.Wave, w.Lesson)
		}
	}
	nextWave(t, w)
	if w.Lesson != LearnRefill {
		t.Fatalf("wave %d: lesson %d, want the refill", w.Wave, w.Lesson)
	}
	if _, ok := LearnRefill.Spell(); ok {
		t.Fatal("the refill lesson teaches a spell")
	}
}

func TestLessonPausesTheGame(t *testing.T) {
	w := guided()
	nextWave(t, w)
	if w.Lesson != LearnBolt || w.Count(Peasant) != 1 {
		t.Fatalf("lesson %d with %d peasants", w.Lesson, w.Count(Peasant))
	}
	pos, tick := w.Units[0].Pos, w.tick
	w.Flick(at(0, -1))
	steps(w, 60)
	if w.Units[0].Pos != pos || w.tick != tick || len(w.Bolts) != 0 {
		t.Fatal("the game moved during a lesson")
	}
	w.Dismiss()
	w.Flick(at(0, -1))
	steps(w, 2)
	if len(w.Bolts) != 1 || w.Units[0].Pos == pos {
		t.Fatal("the game didn't go on after the lesson")
	}
}

func TestUntaughtSpellsDoNothing(t *testing.T) {
	w := guided()
	nextWave(t, w)
	w.Dismiss()
	w.TakeEvents()
	mana := w.Mana
	grave := w.Graves[0].Pos
	w.Tap(grave)
	w.Drag(w.Graves[1].Pos, w.Graves[2].Pos)
	w.Hold(w.Units[0].Pos)
	if w.Count(Zombie) != 0 || w.DrainID != 0 || w.Mana != mana {
		t.Fatalf("untaught spells worked: %d zombies, drain %d, mana %v", w.Count(Zombie), w.DrainID, w.Mana)
	}
	if has(w, CannotAfford) {
		t.Fatal("an untaught spell flashed the mana bar")
	}

	// A double tap on a zombie does nothing until Corpse Bomb is taught.
	z := add(w, Zombie, at(10, 30))
	w.Tap(at(10, 30))
	w.Tap(at(10, 30))
	if w.unit(z) == nil {
		t.Fatal("a zombie blew up before Corpse Bomb was taught")
	}

	nextWave(t, w) // Drain Soul
	w.Dismiss()
	nextWave(t, w) // Raise Dead
	w.Dismiss()
	w.Tap(grave)
	if w.Count(Zombie) != 1 {
		t.Fatal("Raise Dead didn't work after its lesson")
	}
}

func TestEndlessHasNoLessons(t *testing.T) {
	w := newWorld()
	for s := range Spell(spellCount) {
		if !w.Knows(s) {
			t.Fatalf("spell %d not known in Endless", s)
		}
	}
	for range refillEvery {
		nextWave(t, w)
		if w.Lesson != NoLesson {
			t.Fatalf("wave %d: lesson %d in Endless", w.Wave, w.Lesson)
		}
	}
}
