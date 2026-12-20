// Package screen converts between world units and the game's logical pixels.
package screen

import "NecroticCommander/internal/geom"

const (
	Width         = 720
	Height        = 1280
	PixelsPerUnit = 16

	// The 44-unit field is slightly narrower than the screen.
	marginX = 8
)

// ToWorld converts a logical pixel position to world units.
func ToWorld(x, y float64) geom.Vec {
	return geom.Vec{X: (x - marginX) / PixelsPerUnit, Y: y / PixelsPerUnit}
}

// ToPixels converts a world position to logical pixels.
func ToPixels(v geom.Vec) (x, y float32) {
	return float32(v.X*PixelsPerUnit + marginX), float32(v.Y * PixelsPerUnit)
}
