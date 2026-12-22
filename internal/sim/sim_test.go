package sim

import (
	"math"
	"math/rand/v2"
	"reflect"
	"testing"

	"NecroticCommander/internal/geom"
)

func at(x, y float64) geom.Vec { return geom.Vec{X: x, Y: y} }

func newWorld() *World { return New(rand.New(rand.NewPCG(1, 2)), Endless) }

// quiet returns a world where no wave is about to arrive.
func quiet() *World {
	w := newWorld()
	w.waveTimer = math.MaxInt
	return w
}

// add places a unit that stays put, and returns its ID.
func add(w *World, k Kind, pos geom.Vec) int {
	u := w.addUnit(k, pos)
	u.speed = 0
	return u.ID
}

func steps(w *World, n int) {
	for range n {
		w.Step()
	}
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-6 }

func has(w *World, k EventKind) bool {
	for _, e := range w.TakeEvents() {
		if e.Kind == k {
			return true
		}
	}
	return false
}

func TestNewWorld(t *testing.T) {
	w := newWorld()
	if len(w.Graves) != 42 || w.Health != 100 || w.Mana != 100 {
		t.Errorf("graves %d, health %v, mana %v", len(w.Graves), w.Health, w.Mana)
	}
	for _, g := range w.Graves {
		if !g.Full || g.Pos.Y+touchReach > CastZoneTop {
			t.Errorf("grave %+v is empty or reaches into the casting zone", g)
		}
	}
}

func TestWaves(t *testing.T) {
	w := newWorld()
	steps(w, waveDelay-1)
	if w.Wave != 0 {
		t.Fatal("the first wave came early")
	}
	for wave := 1; wave <= 3; wave++ {
		w.Step()
		if w.Wave != wave || w.Count(Peasant) != wave {
			t.Fatalf("wave %d with %d peasants, want wave %d", w.Wave, w.Count(Peasant), wave)
		}
		steps(w, 10)
		if w.Wave != wave {
			t.Fatal("a wave started before the last was beaten")
		}
		w.Units = nil
		steps(w, waveDelay-1)
	}
}

func TestGravesRefillOnTheTenthWave(t *testing.T) {
	w := newWorld()
	for i := range w.Graves {
		w.Graves[i].Full = false
	}
	for _, tc := range []struct {
		before int
		full   bool
	}{{8, false}, {9, true}} {
		w.Wave, w.waveTimer, w.Units = tc.before, 1, nil
		w.Step()
		if w.Graves[0].Full != tc.full {
			t.Errorf("wave %d: full = %v, want %v", w.Wave, w.Graves[0].Full, tc.full)
		}
	}
}

func TestManaRegeneration(t *testing.T) {
	w := quiet()
	w.Mana = 50
	steps(w, regenEvery-1)
	if w.Mana != 50 {
		t.Fatalf("mana came early: %v", w.Mana)
	}
	w.Step()
	if w.Mana != 55 {
		t.Errorf("got %v, want 55", w.Mana)
	}
	w.Mana = 98
	steps(w, regenEvery)
	if w.Mana != MaxMana {
		t.Errorf("got %v, want it capped at %v", w.Mana, MaxMana)
	}
}

func TestBolt(t *testing.T) {
	w := quiet()
	id := add(w, Peasant, at(22, 20))
	w.Flick(at(0, -1))
	if w.Mana != 90 || len(w.Bolts) != 1 {
		t.Fatalf("mana %v, bolts %d", w.Mana, len(w.Bolts))
	}
	steps(w, 60)
	if u := w.unit(id); u == nil || u.Health != 50 || len(w.Bolts) != 0 {
		t.Errorf("after one bolt: unit %+v, bolts %d", u, len(w.Bolts))
	}
	w.Flick(at(0, -1))
	steps(w, 60)
	if w.unit(id) != nil {
		t.Error("two bolts should kill a peasant")
	}
}

func TestBoltHitsYourOwnZombieFirst(t *testing.T) {
	w := quiet()
	z := add(w, Zombie, at(22, 40))
	p := add(w, Peasant, at(22, 10))
	w.Flick(at(0, -1))
	steps(w, 60)
	if w.unit(z).Health != ZombieHealth-BoltDamage || w.unit(p).Health != PeasantHealth {
		t.Errorf("zombie %v, peasant %v", w.unit(z).Health, w.unit(p).Health)
	}
}

func TestBoltCooldownKeepsTheLatestFlick(t *testing.T) {
	w := quiet()
	w.Flick(at(0, -1))
	w.Flick(at(-1, 0))
	w.Flick(at(1, 0))
	if w.Mana != 90 {
		t.Fatalf("mana %v: the cooldown was ignored", w.Mana)
	}
	steps(w, boltCooldown-1)
	if w.Mana != 90 {
		t.Fatal("the waiting bolt was thrown early")
	}
	w.Step()
	if last := w.Bolts[len(w.Bolts)-1]; w.Mana != 80 || last.Dir != at(1, 0) {
		t.Errorf("mana %v, direction %v", w.Mana, last.Dir)
	}
	steps(w, boltCooldown*2)
	if w.boltReady > w.tick || w.queued != (geom.Vec{}) {
		t.Error("only one flick should have been kept")
	}
}

func TestAimAssist(t *testing.T) {
	for _, tc := range []struct {
		degrees float64
		snaps   bool
	}{{9.9, true}, {10.1, false}} {
		w := quiet()
		add(w, Peasant, at(22, 20)) // straight up from the tower
		sin, cos := math.Sincos(tc.degrees * math.Pi / 180)
		w.Flick(at(sin, -cos))
		if got := w.Bolts[0].Dir.Distance(at(0, -1)) < 1e-9; got != tc.snaps {
			t.Errorf("%v degrees off: snapped = %v", tc.degrees, got)
		}
	}
}

func TestTapRaisesAGrave(t *testing.T) {
	w := quiet()
	w.Tap(at(4+touchReach, 14))
	if w.Count(Zombie) != 1 || w.Mana != 90 || w.Graves[0].Full {
		t.Fatalf("zombies %d, mana %v", w.Count(Zombie), w.Mana)
	}
	w.Units = nil
	w.Tap(at(4, 14))
	if w.Count(Zombie) != 0 || w.Mana != 90 {
		t.Error("an empty grave was raised")
	}
	w.Tap(at(22, 30)) // the path
	if w.Mana != 90 {
		t.Error("tapping nothing cost mana")
	}
}

func TestDragRaisesWhileManaLasts(t *testing.T) {
	w := quiet()
	w.Drag(at(4, 14), at(16, 14))
	if w.Count(Zombie) != 3 || w.Mana != 70 {
		t.Fatalf("zombies %d, mana %v, want 3 and 70", w.Count(Zombie), w.Mana)
	}
	w.Mana = 10
	w.TakeEvents()
	w.Drag(at(4, 20), at(16, 20))
	if w.Count(Zombie) != 4 || w.Mana != 0 || !has(w, CannotAfford) {
		t.Errorf("zombies %d, mana %v, want 4 and 0", w.Count(Zombie), w.Mana)
	}
}

func TestDrain(t *testing.T) {
	w := quiet()
	w.Mana = 20
	a, b := add(w, Peasant, at(10, 30)), add(w, Peasant, at(30, 30))
	w.Hold(at(11, 31))
	if w.DrainID != a || w.Mana != 20 {
		t.Fatalf("draining %d, mana %v", w.DrainID, w.Mana)
	}
	steps(w, 60)
	if !near(w.unit(a).Health, 88) || !near(w.Mana, 30) || w.unit(b).Health != 100 {
		t.Errorf("health %v, mana %v", w.unit(a).Health, w.Mana)
	}
	w.Hold(at(30, 30))
	if w.DrainID != b {
		t.Error("the drain did not move to the second peasant")
	}
	w.unit(b).Health = 0.1
	w.Step()
	if w.DrainID != 0 || w.unit(b) != nil {
		t.Error("the drain should end when its peasant dies")
	}
	add(w, Zombie, at(4, 50))
	if w.Hold(at(4, 50)); w.DrainID != 0 {
		t.Error("a zombie cannot be drained")
	}
}

func TestDrainSlowsThePeasant(t *testing.T) {
	w := quiet()
	w.DrainID = w.addUnit(Peasant, at(22, 5)).ID
	steps(w, 120)
	before := w.Units[0].Pos
	steps(w, 60)
	if d := w.Units[0].Pos.Distance(before); math.Abs(d-drainedSpeed) > 0.1 {
		t.Errorf("moved %v units in a second, want %v", d, drainedSpeed)
	}
}

func TestCorpseBomb(t *testing.T) {
	w := quiet()
	w.Mana = BombCost // exactly enough
	z := add(w, Zombie, at(22, 30))
	inner := add(w, Peasant, at(26, 30))
	outer := add(w, Peasant, at(30, 30))
	outside := add(w, Peasant, at(30.1, 31))
	friend := add(w, Zombie, at(14, 30))

	w.Tap(at(22, 30))
	if w.Mana != BombCost || w.unit(z) == nil {
		t.Fatal("one tap should do nothing")
	}
	steps(w, 1)
	w.unit(z).Pos = at(22, 30)
	w.unit(inner).Pos, w.unit(outer).Pos = at(26, 30), at(30, 30)
	w.unit(outside).Pos, w.unit(friend).Pos = at(30.1, 31), at(14, 30)
	w.Tap(at(22, 30))

	if w.Mana != 0 || w.unit(z) != nil || w.unit(inner) != nil {
		t.Errorf("mana %v; the bomb and the closest peasant should be gone", w.Mana)
	}
	if got := w.unit(outer); got.Health != 25 || got.vel.X <= 0 {
		t.Errorf("outer peasant: %+v, want 25 health and a push away", got)
	}
	if got := w.unit(friend).Health; got != 75 {
		t.Errorf("other zombie has %v health, want 75", got)
	}
	if got := w.unit(outside).Health; got != 100 {
		t.Errorf("peasant out of range has %v health", got)
	}
}

func TestDoubleTapTiming(t *testing.T) {
	for _, tc := range []struct {
		gap   int
		bombs bool
	}{{doubleTapTicks, true}, {doubleTapTicks + 1, false}} {
		w := quiet()
		id := add(w, Zombie, at(22, 30))
		w.Tap(at(22, 30))
		steps(w, tc.gap)
		w.Tap(at(22, 30))
		if got := w.unit(id) == nil; got != tc.bombs {
			t.Errorf("second tap after %d ticks: bombed = %v", tc.gap, got)
		}
	}
}

func TestDoubleTapMustBeTheSameZombie(t *testing.T) {
	w := quiet()
	add(w, Zombie, at(10, 30))
	add(w, Zombie, at(30, 30))
	w.Tap(at(10, 30))
	w.Tap(at(30, 30))
	if w.Count(Zombie) != 2 {
		t.Error("tapping two different zombies set off a bomb")
	}
}

func TestUnitIsPickedBeforeTheGraveUnderIt(t *testing.T) {
	w := quiet()
	add(w, Zombie, at(5, 14))
	w.Tap(at(4, 14))
	if w.Count(Zombie) != 1 || !w.Graves[0].Full {
		t.Error("the grave was raised through the zombie")
	}
}

func TestContactHurtsBothSides(t *testing.T) {
	w := quiet()
	p, z := add(w, Peasant, at(20, 30)), add(w, Zombie, at(23, 30))
	steps(w, 60)
	if !near(w.unit(p).Health, 40) || !near(w.unit(z).Health, 90) {
		t.Errorf("after a second: peasant %v, zombie %v", w.unit(p).Health, w.unit(z).Health)
	}
}

func TestPeasantsHuddleWhenOutnumbered(t *testing.T) {
	w := quiet()
	a, b := w.addUnit(Peasant, at(5, 10)).ID, w.addUnit(Peasant, at(39, 10)).ID
	for _, x := range []float64{10, 20, 30} {
		add(w, Zombie, at(x, 60))
	}
	before := w.unit(a).Pos.Distance(w.unit(b).Pos)
	steps(w, 60)
	if after := w.unit(a).Pos.Distance(w.unit(b).Pos); after >= before-5 || w.unit(a).Pos.Y > 11 {
		t.Errorf("distance went from %v to %v, and one is at %v", before, after, w.unit(a).Pos)
	}
}

// Peasants arrive above the screen. Huddling there would leave them out of
// sight and out of reach.
func TestPeasantsHuddleOnScreen(t *testing.T) {
	w := quiet()
	for _, x := range []float64{15, 30} {
		w.addUnit(Peasant, at(x, -2))
	}
	for _, x := range []float64{10, 20, 30} {
		add(w, Zombie, at(x, 60))
	}
	steps(w, 3*TicksPerSecond)
	for _, u := range w.Units {
		if u.Kind == Peasant && u.Pos.Y < huddleTop-1 {
			t.Errorf("a peasant is huddling at %v, above y = %v", u.Pos, huddleTop)
		}
	}
}

func TestUndefendedTowerFalls(t *testing.T) {
	w := newWorld()
	for i := 0; i < 60*60 && !w.Over; i++ {
		w.Step()
	}
	if !w.Over || w.Health != 0 || w.Wave != 1 {
		t.Fatalf("over %v, health %v, wave %d", w.Over, w.Health, w.Wave)
	}
	if !has(w, GameOver) {
		t.Error("no game over event")
	}
	mana, tick := w.Mana, w.tick
	w.Flick(at(0, -1))
	w.Tap(at(4, 14))
	w.Drag(at(4, 14), at(40, 14))
	w.Step()
	if w.Mana != mana || w.tick != tick || w.Count(Zombie) != 0 {
		t.Error("the world changed after game over")
	}
}

func TestUnitsStayApartAndOnTheField(t *testing.T) {
	w := quiet()
	for range 20 {
		w.addUnit(Peasant, at(1, 64))
	}
	steps(w, 300)
	for i, a := range w.Units {
		if a.Pos.X < UnitRadius || a.Pos.Y > FieldBottom-UnitRadius || a.Pos.Distance(Tower) < TowerRadius {
			t.Errorf("unit out of place at %v", a.Pos)
		}
		for _, b := range w.Units[i+1:] {
			if a.Pos.Distance(b.Pos) < UnitRadius/2 {
				t.Errorf("units piled up at %v and %v", a.Pos, b.Pos)
			}
		}
	}
}

func TestSameSeedAndInputsGiveTheSameGame(t *testing.T) {
	play := func() *World {
		w := newWorld()
		for i := range 3000 {
			switch i % 200 {
			case 20:
				w.Drag(at(4, 38), at(16, 38))
			case 90:
				w.Flick(at(0.3, -1))
			case 150:
				w.Hold(at(22, 20))
			}
			w.Step()
		}
		return w
	}
	a, b := play(), play()
	if !reflect.DeepEqual(a.Units, b.Units) || a.Wave != b.Wave || a.Mana != b.Mana || a.Health != b.Health {
		t.Error("two identical games ended differently")
	}
}
