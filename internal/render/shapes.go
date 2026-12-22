package render

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"NecroticCommander/internal/geom"
	"NecroticCommander/internal/screen"
)

func circle(dst *ebiten.Image, pos geom.Vec, radius float64, c color.Color) {
	x, y := screen.ToPixels(pos)
	vector.FillCircle(dst, x, y, float32(radius*screen.PixelsPerUnit), c, true)
}

func ring(dst *ebiten.Image, pos geom.Vec, radius float64, width float32, c color.Color) {
	x, y := screen.ToPixels(pos)
	vector.StrokeCircle(dst, x, y, float32(radius*screen.PixelsPerUnit), width, c, true)
}

func line(dst *ebiten.Image, a, b geom.Vec, width float32, c color.Color) {
	ax, ay := screen.ToPixels(a)
	bx, by := screen.ToPixels(b)
	vector.StrokeLine(dst, ax, ay, bx, by, width, c, true)
}

// bar draws a bar that is filled from the left; full is from 0 to 1.
func bar(dst *ebiten.Image, x, y, width, height float32, full float64, c color.Color) {
	vector.FillRect(dst, x, y, width, height, barBack, false)
	vector.FillRect(dst, x, y, width*float32(min(1, max(0, full))), height, c, false)
}

// fade makes a colour more transparent; alpha is from 0 to 1.
func fade(c color.RGBA, alpha float64) color.RGBA {
	f := func(v uint8) uint8 { return uint8(float64(v) * alpha) }
	return color.RGBA{f(c.R), f(c.G), f(c.B), f(c.A)}
}

// The debug font's size in pixels, before scaling.
const (
	charWidth  = 6
	charHeight = 16
)

// text draws one line of the built-in debug font, centred on x and y.
func (v *View) text(dst *ebiten.Image, s string, x, y, scale float64) {
	img, ok := v.labels[s]
	if !ok {
		// Each wave adds a label or two, so the cache stays small.
		img = ebiten.NewImage(len(s)*charWidth+2, charHeight+2)
		ebitenutil.DebugPrint(img, s)
		v.labels[s] = img
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-float64(len(s)*charWidth)/2, -charHeight/2)
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(x, y)
	dst.DrawImage(img, op)
}

// centred draws one line of text across the middle of the screen, centred on y.
func (v *View) centred(dst *ebiten.Image, s string, y, scale float64) {
	v.text(dst, s, screen.Width/2, y, scale)
}

// Text draws one line of the built-in debug font, centred on x and y, for
// pictures made outside the game, such as the cover.
func (v *View) Text(dst *ebiten.Image, s string, x, y, scale float64) { v.text(dst, s, x, y, scale) }
