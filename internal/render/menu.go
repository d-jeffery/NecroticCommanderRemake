package render

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"NecroticCommander/internal/geom"
	"NecroticCommander/internal/menu"
	"NecroticCommander/internal/screen"
	"NecroticCommander/internal/sim"
)

// helpSpells explains each spell. It is indexed by sim.Spell, which follows the
// order the design lists them in.
var helpSpells = [...]struct{ name, gesture, effect string }{
	{"NETHER BOLT", "Flick from around your tower", "Hits the first unit, even your zombies"},
	{"DRAIN SOUL", "Hold a peasant", "Slowly kills them and refills your mana"},
	{"RAISE DEAD", "Tap a grave, or drag across several", "Turns corpses into zombies"},
	{"CORPSE BOMB", "Double-tap a zombie", "Blows it up, hurting everything nearby"},
}

// The lesson card looks up every spell here; this fails to compile if one is
// missing.
var _ = helpSpells[sim.CorpseBomb]

// DrawMenu draws the intro or help scene.
func (v *View) DrawMenu(dst *ebiten.Image, m *menu.Menu) {
	dst.Fill(Background)
	switch m.Scene {
	case menu.Intro:
		v.drawIntro(dst)
	case menu.Help, menu.GameHelp:
		v.drawHelp(dst)
	}
	v.DrawButtons(dst, m)
}

// DrawButtons draws the current scene's buttons, which in a game go over it.
func (v *View) DrawButtons(dst *ebiten.Image, m *menu.Menu) {
	for i, b := range m.Buttons() {
		v.drawButton(dst, b, m.Pressed(i))
	}
}

func (v *View) drawIntro(dst *ebiten.Image) {
	v.centred(dst, "NECROTIC", 200, 10)
	v.centred(dst, "COMMANDER", 330, 10)

	necromancer := geom.Vec{X: 22, Y: 33}
	circle(dst, necromancer, 4, robe)
	circle(dst, necromancer.Add(geom.Vec{Y: -1.2}), 1.8, white)
	for _, dx := range []float64{-13, -8, 8, 13} {
		circle(dst, necromancer.Add(geom.Vec{X: dx, Y: 2}), 1.5, zombie)
	}
}

func (v *View) drawHelp(dst *ebiten.Image) {
	v.centred(dst, "HOW TO PLAY", 100, 7)
	v.centred(dst, "Survive the waves of peasants", 200, 3)
	for i, s := range helpSpells {
		y := 300 + float64(i)*190
		v.centred(dst, s.name, y, 4)
		v.centred(dst, s.gesture, y+54, 3)
		v.centred(dst, s.effect, y+98, 2.5)
	}
}

func (v *View) drawButton(dst *ebiten.Image, b menu.Button, pressed bool) {
	x0, y0 := screen.ToPixels(b.Min)
	x1, y1 := screen.ToPixels(b.Max)
	fill := castZone
	if pressed {
		fill = robe
	}
	vector.FillRect(dst, x0, y0, x1-x0, y1-y0, fill, false)
	vector.StrokeRect(dst, x0, y0, x1-x0, y1-y0, 4, trailColor, false)
	// Shrink the label to fit a small button.
	scale := min(5, 0.75*float64(x1-x0)/float64(len(b.Label)*charWidth))
	v.text(dst, b.Label, float64(x0+x1)/2, float64(y0+y1)/2, scale)
}
