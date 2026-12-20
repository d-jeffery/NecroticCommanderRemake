// Package geom holds the 2D vector shared by the rest of the game.
package geom

import "math"

// Vec is a position or direction in world units. Y points down.
type Vec struct{ X, Y float64 }

func (v Vec) Add(o Vec) Vec          { return Vec{v.X + o.X, v.Y + o.Y} }
func (v Vec) Sub(o Vec) Vec          { return Vec{v.X - o.X, v.Y - o.Y} }
func (v Vec) Scale(f float64) Vec    { return Vec{v.X * f, v.Y * f} }
func (v Vec) Dot(o Vec) float64      { return v.X*o.X + v.Y*o.Y }
func (v Vec) Len() float64           { return math.Hypot(v.X, v.Y) }
func (v Vec) Distance(o Vec) float64 { return v.Sub(o).Len() }

// Unit returns v scaled to length 1, or the zero vector if v has no length.
func (v Vec) Unit() Vec {
	l := v.Len()
	if l == 0 {
		return Vec{}
	}
	return v.Scale(1 / l)
}

// SegmentDistance returns how far p is from the line segment between a and b.
func SegmentDistance(p, a, b Vec) float64 {
	ab := b.Sub(a)
	l2 := ab.Dot(ab)
	if l2 == 0 {
		return p.Distance(a)
	}
	t := min(1, max(0, p.Sub(a).Dot(ab)/l2))
	return p.Distance(a.Add(ab.Scale(t)))
}
