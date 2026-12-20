package screen

import (
	"testing"

	"NecroticCommander/internal/geom"
)

func TestConversion(t *testing.T) {
	if got, want := ToWorld(Width/2, Height/2), (geom.Vec{X: 22, Y: 40}); got != want {
		t.Errorf("centre of the screen: got %v, want %v", got, want)
	}
	if x, y := ToPixels(geom.Vec{X: 22, Y: 40}); x != Width/2 || y != Height/2 {
		t.Errorf("centre of the field: got %v,%v", x, y)
	}
}
