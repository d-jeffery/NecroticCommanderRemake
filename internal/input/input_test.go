package input

import (
	"slices"
	"testing"

	"NecroticCommander/internal/geom"
	"NecroticCommander/internal/gesture"
)

func TestCompare(t *testing.T) {
	a, b, c := geom.Vec{X: 1}, geom.Vec{X: 2}, geom.Vec{X: 3}
	for _, tc := range []struct {
		name      string
		last, now []contact
		want      []gesture.PointerEvent
	}{
		{"press", nil, []contact{{1, a}}, []gesture.PointerEvent{{ID: 1, Phase: gesture.Down, Pos: a}}},
		{"move", []contact{{1, a}}, []contact{{1, b}}, []gesture.PointerEvent{{ID: 1, Phase: gesture.Move, Pos: b}}},
		{"release uses the last position", []contact{{1, a}}, nil, []gesture.PointerEvent{{ID: 1, Phase: gesture.Up, Pos: a}}},
		{"one finger replaces another", []contact{{1, a}, {2, b}}, []contact{{2, b}, {mouseID, c}}, []gesture.PointerEvent{
			{ID: 1, Phase: gesture.Up, Pos: a},
			{ID: 2, Phase: gesture.Move, Pos: b},
			{ID: mouseID, Phase: gesture.Down, Pos: c},
		}},
	} {
		if got := compare(nil, tc.last, tc.now); !slices.Equal(got, tc.want) {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}
