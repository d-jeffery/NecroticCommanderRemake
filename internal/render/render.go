// Package render draws the game with placeholder shapes. It reads the world and
// never changes it.
package render

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"NecroticCommander/internal/geom"
	"NecroticCommander/internal/gesture"
	"NecroticCommander/internal/screen"
	"NecroticCommander/internal/sim"
)

// Background also fills the space beside the game on wide screens.
var Background = color.RGBA{0, 26, 26, 255}

var (
	castZone   = color.RGBA{8, 40, 42, 255}
	path       = color.RGBA{70, 45, 45, 255}
	stone      = color.RGBA{102, 102, 102, 255}
	stoneDark  = color.RGBA{52, 52, 56, 255}
	soil       = color.RGBA{58, 36, 32, 255}
	robe       = color.RGBA{122, 60, 190, 255}
	peasant    = color.RGBA{226, 172, 118, 255}
	zombie     = color.RGBA{92, 178, 84, 255}
	drained    = color.RGBA{0, 220, 220, 255}
	boltColor  = color.RGBA{90, 255, 120, 255}
	blood      = color.RGBA{210, 40, 40, 255}
	fire       = color.RGBA{255, 150, 40, 255}
	manaColor  = color.RGBA{70, 110, 255, 255}
	white      = color.RGBA{255, 255, 255, 255}
	barBack    = color.RGBA{30, 30, 34, 255}
	trailColor = color.RGBA{190, 120, 255, 255}
	overlay    = color.RGBA{0, 0, 0, 200}
)

const (
	trailLength = 12 // ticks
	flashTicks  = 24
)

// effect is an expanding ring that fades out.
type effect struct {
	pos       geom.Vec
	radius    float64
	color     color.RGBA
	age, life int
}

type View struct {
	effects   []effect
	trails    map[int][]geom.Vec
	manaFlash int
	labels    map[string]*ebiten.Image
}

func New() *View {
	return &View{trails: map[int][]geom.Vec{}, labels: map[string]*ebiten.Image{}}
}

// Update advances the effects by one tick and starts new ones.
func (v *View) Update(events []sim.Event, pointers []gesture.Pointer) {
	kept := v.effects[:0]
	for _, e := range v.effects {
		if e.age++; e.age < e.life {
			kept = append(kept, e)
		}
	}
	v.effects = kept
	v.manaFlash = max(0, v.manaFlash-1)

	ring := func(pos geom.Vec, radius float64, c color.RGBA, life int) {
		v.effects = append(v.effects, effect{pos: pos, radius: radius, color: c, life: life})
	}
	for _, e := range events {
		switch e.Kind {
		case sim.BoltCast:
			ring(e.Pos, 3, boltColor, 12)
		case sim.BoltHit:
			ring(e.Pos, 2, boltColor, 14)
		case sim.UnitDied:
			ring(e.Pos, 2.5, blood, 20)
		case sim.GraveRaised:
			ring(e.Pos, 2.5, zombie, 18)
		case sim.DrainStarted:
			ring(e.Pos, 3, drained, 16)
		case sim.Exploded:
			ring(e.Pos, sim.BombInnerRadius, blood, 20)
			ring(e.Pos, sim.BombOuterRadius, fire, 26)
		case sim.CannotAfford:
			v.manaFlash = flashTicks
		case sim.GameOver:
			ring(e.Pos, 12, blood, 45)
		}
	}

	down := map[int]bool{}
	for _, p := range pointers {
		down[p.ID] = true
		t := append(v.trails[p.ID], p.Pos)
		v.trails[p.ID] = t[max(0, len(t)-trailLength):]
	}
	for id := range v.trails {
		if !down[id] {
			delete(v.trails, id)
		}
	}
}

// Draw draws one frame. canContinue tells it to offer a tap to go on from a
// lesson or the result.
func (v *View) Draw(dst *ebiten.Image, w *sim.World, pointers []gesture.Pointer, canContinue bool) {
	dst.Fill(Background)
	v.drawField(dst, w)
	v.drawUnits(dst, w)
	for _, b := range w.Bolts {
		circle(dst, b.Pos, sim.BoltRadius, boltColor)
	}
	for _, e := range v.effects {
		done := float64(e.age+1) / float64(e.life)
		ring(dst, e.pos, e.radius*done, 5, fade(e.color, 1-done))
	}
	if !w.Over && w.Lesson == sim.NoLesson {
		v.drawPointers(dst, w, pointers)
	}
	v.drawHUD(dst, w)
	if w.Over {
		v.drawGameOver(dst, w, canContinue)
	} else if w.Lesson != sim.NoLesson {
		v.drawLesson(dst, w.Lesson, canContinue)
	}
}

func (v *View) drawField(dst *ebiten.Image, w *sim.World) {
	_, zoneY := screen.ToPixels(geom.Vec{Y: sim.CastZoneTop})
	vector.FillRect(dst, 0, zoneY, screen.Width, screen.Height-zoneY, castZone, false)
	_, towerY := screen.ToPixels(sim.Tower)
	vector.FillRect(dst, screen.Width/2-28, 0, 56, towerY, path, false)

	for _, g := range w.Graves {
		x, y := screen.ToPixels(g.Pos)
		vector.FillRect(dst, x-22, y+12, 44, 12, soil, false)
		if g.Full {
			vector.FillRect(dst, x-18, y-20, 36, 34, stone, false)
			vector.FillRect(dst, x-3, y-13, 6, 20, stoneDark, false)
			vector.FillRect(dst, x-9, y-8, 18, 6, stoneDark, false)
		} else {
			vector.StrokeRect(dst, x-18, y-20, 36, 34, 2, stoneDark, false)
		}
	}

	x, y := screen.ToPixels(sim.Tower)
	vector.FillRect(dst, x-34, y+8, 68, 84, stone, false)
	for _, dx := range []float32{-34, -10, 14} {
		vector.FillRect(dst, x+dx, y-4, 20, 14, stone, false)
	}
	vector.FillRect(dst, x-12, y+50, 24, 42, stoneDark, false)
	if !w.Over {
		circle(dst, sim.Tower, sim.TowerRadius, robe)
		circle(dst, sim.Tower.Add(geom.Vec{Y: -0.6}), 0.9, white)
	}
}

func (v *View) drawUnits(dst *ebiten.Image, w *sim.World) {
	for i := range w.Units {
		u := &w.Units[i]
		c := peasant
		if u.Kind == sim.Zombie {
			c = zombie
		}
		if u.ID == w.DrainID {
			c = drained
			line(dst, u.Pos, sim.Tower, 3, fade(drained, 0.5))
		}
		circle(dst, u.Pos, sim.UnitRadius, c)
		if left := u.Health / u.MaxHealth(); left < 1 {
			x, y := screen.ToPixels(u.Pos)
			bar(dst, x-22, y-36, 44, 6, left, c)
		}
	}
}

func (v *View) drawPointers(dst *ebiten.Image, w *sim.World, pointers []gesture.Pointer) {
	for _, t := range v.trails {
		for i := 1; i < len(t); i++ {
			line(dst, t[i-1], t[i], float32(i), fade(trailColor, float64(i)/trailLength))
		}
	}
	for _, p := range pointers {
		if pos, ok := w.TargetAt(p.Pos); ok {
			ring(dst, pos, 2.3, 4, white)
		}
	}
}

func (v *View) drawHUD(dst *ebiten.Image, w *sim.World) {
	v.text(dst, fmt.Sprintf("WAVE %d", w.Wave), screen.Width/2, 60, 4)

	// The bars sit below the field, clear of the casting zone where thumbs rest
	// and of the system gesture area at the bottom edge of phones.
	const barWidth, barHeight, top = 320, 28, screen.Height - 100
	bar(dst, 24, top, barWidth, barHeight, w.Health/sim.MaxHealth, blood)
	bar(dst, screen.Width-24-barWidth, top, barWidth, barHeight, w.Mana/sim.MaxMana, manaColor)
	if v.manaFlash/6%2 == 1 {
		vector.StrokeRect(dst, screen.Width-24-barWidth, top, barWidth, barHeight, 6, white, false)
	}
	v.text(dst, "HEALTH", 24+barWidth/2, top+barHeight/2, 2)
	v.text(dst, "MANA", screen.Width-24-barWidth/2, top+barHeight/2, 2)
}

// drawLesson shows what Guided mode is teaching, over the paused field.
func (v *View) drawLesson(dst *ebiten.Image, l sim.Lesson, canContinue bool) {
	vector.FillRect(dst, 40, 400, screen.Width-80, 460, overlay, false)
	vector.StrokeRect(dst, 40, 400, screen.Width-80, 460, 4, trailColor, false)
	if s, ok := l.Spell(); ok {
		h := helpSpells[s]
		v.text(dst, "NEW SPELL", screen.Width/2, 460, 3)
		v.text(dst, h.name, screen.Width/2, 550, 6)
		v.text(dst, h.gesture, screen.Width/2, 640, 2.5)
		v.text(dst, h.effect, screen.Width/2, 700, 2.5)
	} else {
		v.text(dst, "GRAVES REFILLED", screen.Width/2, 520, 5)
		v.text(dst, "Every 10 waves,", screen.Width/2, 620, 2.5)
		v.text(dst, "the dead return to their graves", screen.Width/2, 670, 2.5)
	}
	if canContinue {
		v.text(dst, "TAP TO START", screen.Width/2, 800, 4)
	}
}

func (v *View) drawGameOver(dst *ebiten.Image, w *sim.World, canRestart bool) {
	vector.FillRect(dst, 60, 420, screen.Width-120, 340, overlay, false)
	v.text(dst, "YOU SURVIVED", screen.Width/2, 500, 5)
	v.text(dst, fmt.Sprintf("TO WAVE %d", w.Wave), screen.Width/2, 590, 5)
	if canRestart {
		v.text(dst, "TAP TO PLAY AGAIN", screen.Width/2, 690, 4)
	}
}
