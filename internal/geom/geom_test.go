package geom

import "testing"

func TestUnit(t *testing.T) {
	if got := (Vec{3, 4}).Unit(); got.Distance(Vec{0.6, 0.8}) > 1e-9 {
		t.Errorf("got %v", got)
	}
	if got := (Vec{}).Unit(); got != (Vec{}) {
		t.Errorf("zero vector: got %v", got)
	}
}

func TestSegmentDistance(t *testing.T) {
	a, b := Vec{0, 0}, Vec{10, 0}
	for _, tc := range []struct {
		p    Vec
		want float64
	}{
		{Vec{5, 3}, 3},  // beside the middle
		{Vec{-4, 0}, 4}, // before the start
		{Vec{12, 0}, 2}, // past the end
	} {
		if got := SegmentDistance(tc.p, a, b); got != tc.want {
			t.Errorf("%v: got %v, want %v", tc.p, got, tc.want)
		}
	}
	if got := SegmentDistance(Vec{3, 4}, a, a); got != 5 {
		t.Errorf("empty segment: got %v, want 5", got)
	}
}
