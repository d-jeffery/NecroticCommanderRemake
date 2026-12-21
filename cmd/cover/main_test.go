package main

import (
	"testing"

	"NecroticCommander/internal/sim"
)

// The scene is placed by hand, so check that nothing is centred behind the
// title or cut off at an edge.
func TestSceneFitsBelowTitle(t *testing.T) {
	g := newGame("")
	const margin = sim.UnitRadius * 16 * scale // a unit's radius in cover pixels
	check := func(what string, x, y float64) {
		if x < margin || x > W-margin || y < titleBottom || y > H-margin {
			t.Errorf("%s is at %.0f,%.0f, outside the area below the title", what, x, y)
		}
	}
	for _, u := range g.w.Units {
		x, y := toCover(u.Pos)
		check("a unit", x, y)
	}
	for _, b := range g.w.Bolts {
		x, y := toCover(b.Pos)
		check("a bolt", x, y)
	}
	x, y := toCover(sim.Tower)
	check("the tower", x, y)
	if g.w.DrainID == 0 {
		t.Error("the scene should show a peasant being drained")
	}
}
