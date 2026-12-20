package gesture

import (
	"slices"
	"testing"

	"NecroticCommander/internal/geom"
)

const zoneTop = 50

func at(x, y float64) geom.Vec { return geom.Vec{X: x, Y: y} }

// stroke presses at from, waits, then releases at to on the given tick.
func stroke(r *Recognizer, from, to geom.Vec, ticks int) []Gesture {
	out := r.Update([]PointerEvent{{Phase: Down, Pos: from}})
	for range ticks - 1 {
		out = append(out, r.Update(nil)...)
	}
	return append(out, r.Update([]PointerEvent{{Phase: Up, Pos: to}})...)
}

func kinds(gs []Gesture) []Kind {
	var ks []Kind
	for _, g := range gs {
		ks = append(ks, g.Kind)
	}
	return ks
}

func TestThresholds(t *testing.T) {
	field, zone := at(10, 20), at(10, 60)
	for _, tc := range []struct {
		name     string
		from, to geom.Vec
		ticks    int
		want     []Kind
	}{
		{"quick press", field, field, 3, []Kind{Tap}},
		{"tap at the time limit", field, field, HoldTicks - 1, []Kind{Tap}},
		{"hold at the time limit", field, field, HoldTicks + 1, []Kind{Hold}},
		{"tap with a small slip", field, at(11.9, 20), 3, []Kind{Tap}},
		{"drag at the move distance", field, at(12, 20), 3, []Kind{Drag}},
		{"tap in the casting zone", zone, zone, 3, []Kind{Tap}},
		{"hold in the casting zone", zone, zone, HoldTicks + 1, []Kind{Hold}},
		{"flick at the distance limit", zone, at(10, 56), 5, []Kind{Flick}},
		{"too short to flick", zone, at(10, 56.1), 5, nil},
		{"flick out of the zone", zone, at(10, 30), 5, []Kind{Flick}},
		{"fast swipe outside the zone is a drag", field, at(10, 5), 5, []Kind{Drag}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := kinds(stroke(New(zoneTop), tc.from, tc.to, tc.ticks)); !slices.Equal(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

// A flick that starts moving at once can still be too slow.
func TestFlickTimeLimit(t *testing.T) {
	for _, tc := range []struct {
		ticks int
		want  []Kind
	}{{FlickMaxTicks, []Kind{Flick}}, {FlickMaxTicks + 1, nil}} {
		r := New(zoneTop)
		r.Update([]PointerEvent{{Phase: Down, Pos: at(10, 60)}})
		out := r.Update([]PointerEvent{{Phase: Move, Pos: at(10, 57)}})
		for range tc.ticks - 2 {
			out = append(out, r.Update(nil)...)
		}
		out = append(out, r.Update([]PointerEvent{{Phase: Up, Pos: at(10, 50)}})...)
		if got := kinds(out); !slices.Equal(got, tc.want) {
			t.Errorf("released after %d ticks: got %v, want %v", tc.ticks, got, tc.want)
		}
	}
}

func TestFlickDirection(t *testing.T) {
	gs := stroke(New(zoneTop), at(10, 60), at(16, 52), 5)
	if len(gs) != 1 || gs[0].Dir.Distance(at(0.6, -0.8)) > 1e-9 {
		t.Errorf("got %+v", gs)
	}
}

// Each piece of a drag has to join the last, or a fast finger skips graves.
func TestDragCoversTheWholePath(t *testing.T) {
	r := New(zoneTop)
	r.Update([]PointerEvent{{Phase: Down, Pos: at(4, 20)}})
	var out []Gesture
	for _, x := range []float64{5, 12, 30} {
		out = append(out, r.Update([]PointerEvent{{Phase: Move, Pos: at(x, 20)}})...)
	}
	if len(out) != 2 || out[0].From != at(4, 20) || out[1].From != out[0].Pos || out[1].Pos != at(30, 20) {
		t.Errorf("got %+v", out)
	}
}

func TestHoldIsSentOnceAndBlocksOtherGestures(t *testing.T) {
	r := New(zoneTop)
	out := r.Update([]PointerEvent{{Phase: Down, Pos: at(10, 20)}})
	for range 100 {
		out = append(out, r.Update(nil)...)
	}
	out = append(out, r.Update([]PointerEvent{{Phase: Move, Pos: at(30, 20)}})...)
	out = append(out, r.Update([]PointerEvent{{Phase: Up, Pos: at(30, 20)}})...)
	if got := kinds(out); !slices.Equal(got, []Kind{Hold}) {
		t.Errorf("got %v, want one hold", got)
	}
}

func TestFingersAreSeparate(t *testing.T) {
	r := New(zoneTop)
	out := r.Update([]PointerEvent{{ID: 1, Phase: Down, Pos: at(10, 20)}, {ID: 2, Phase: Down, Pos: at(30, 60)}})
	out = append(out, r.Update([]PointerEvent{{ID: 1, Phase: Move, Pos: at(20, 20)}, {ID: 2, Phase: Up, Pos: at(30, 50)}})...)
	if got := kinds(out); !slices.Equal(got, []Kind{Drag, Flick}) {
		t.Errorf("got %v, want a drag and a flick", got)
	}
	if ps := r.Pointers(); len(ps) != 1 || ps[0].ID != 1 {
		t.Errorf("fingers still down: %+v, want only 1", ps)
	}
}

func TestPressAndReleaseInOneTick(t *testing.T) {
	out := New(zoneTop).Update([]PointerEvent{{Phase: Down, Pos: at(1, 1)}, {Phase: Up, Pos: at(1, 1)}})
	if got := kinds(out); !slices.Equal(got, []Kind{Tap}) {
		t.Errorf("got %v, want a tap", got)
	}
}

func TestUnknownPointerIsIgnored(t *testing.T) {
	if out := New(zoneTop).Update([]PointerEvent{{ID: 9, Phase: Up}}); out != nil {
		t.Errorf("got %v", out)
	}
}
