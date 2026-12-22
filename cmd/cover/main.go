// Command cover draws a hand-placed battle as the 630x500 cover image for
// itch.io, using the game's own drawing code. Run it from the repository root:
//
//	go run ./cmd/cover [out.png]
//
// It writes to promo/cover.png by default. It briefly opens a window, because
// Ebitengine can only draw while the game loop runs.
package main

import (
	"image"
	"image/color"
	"image/png"
	"log"
	"math/rand/v2"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"NecroticCommander/internal/geom"
	"NecroticCommander/internal/render"
	"NecroticCommander/internal/screen"
	"NecroticCommander/internal/sim"
)

const (
	W, H = 630, 500
	top  = 480 // the field's pixel row at the cover's top edge
	band = 200 // height of the dark band behind the title

	// titleBottom is roughly where the title's letters end; the action goes
	// below it.
	titleBottom = 160

	// scale fits the field's width to the cover's.
	scale = float64(W) / screen.Width
)

// toCover converts a world position to the cover's pixels.
func toCover(p geom.Vec) (x, y float64) {
	px, py := screen.ToPixels(p)
	return float64(px) * scale, (float64(py) - top) * scale
}

type game struct {
	w    *sim.World
	v    *render.View
	done bool
	out  string
}

// stage places a battle by hand: peasants coming down the path, zombies from
// the lower graves meeting them, one peasant drained, a bolt in flight and a
// corpse bomb going off on the right.
func (g *game) stage() {
	w := g.w
	id := 0
	add := func(k sim.Kind, x, y, health float64) int {
		id++
		w.Units = append(w.Units, sim.Unit{ID: id, Kind: k, Pos: geom.Vec{X: x, Y: y}, Health: health})
		return id
	}
	add(sim.Peasant, 21.6, 44.5, 70)
	w.DrainID = add(sim.Peasant, 26, 43, 45)
	add(sim.Peasant, 18.5, 42.6, 100)
	add(sim.Peasant, 13.2, 46.6, 55)
	add(sim.Peasant, 30.8, 47.2, 100)
	add(sim.Peasant, 8, 43.4, 100)
	add(sim.Peasant, 37.2, 42.8, 25)
	add(sim.Peasant, 41.2, 49.6, 35)
	add(sim.Zombie, 10.4, 48.4, 110)
	add(sim.Zombie, 33.4, 48.9, 80)
	add(sim.Zombie, 16.8, 51.6, 150)
	add(sim.Zombie, 27.6, 52.4, 150)
	for i := range w.Graves {
		gr := &w.Graves[i]
		raised := (gr.Pos.Y == 50 && gr.Pos.X != 4) || gr.Pos == geom.Vec{X: 40, Y: 44}
		gr.Full = !raised
	}
	w.Bolts = append(w.Bolts, sim.Bolt{Pos: geom.Vec{X: 21.9, Y: 50.5}, Dir: geom.Vec{Y: -1}})

	// Effects start in this order, each a few ticks after the one before.
	at := func(k sim.EventKind, pos geom.Vec, age int) {
		g.v.Update([]sim.Event{{Kind: k, Pos: pos}}, nil)
		for range age {
			g.v.Update(nil, nil)
		}
	}
	at(sim.Exploded, geom.Vec{X: 39, Y: 46}, 3)
	at(sim.GraveRaised, geom.Vec{X: 27.6, Y: 52.4}, 3)
	at(sim.DrainStarted, geom.Vec{X: 26, Y: 43}, 2)
	at(sim.BoltCast, sim.Tower, 2)
}

func (g *game) Update() error {
	if g.done {
		return ebiten.Termination
	}
	return nil
}

func (g *game) Draw(*ebiten.Image) {
	if g.done {
		return
	}
	field := ebiten.NewImage(screen.Width, screen.Height)
	g.v.Draw(field, g.w, nil, false)

	// The lower field, down to the tower, scaled to the cover's width.
	cover := ebiten.NewImage(W, H)
	cover.Fill(render.Background)
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Translate(0, -top)
	op.GeoM.Scale(scale, scale)
	cover.DrawImage(field, op)

	// Darken behind the title. Colours here are premultiplied.
	for y := range band {
		f := 1 - float64(y)/band
		a := 250 * min(1, 1.4*f*f)
		vector.FillRect(cover, 0, float32(y), W, 1, color.RGBA{0, uint8(10 * a / 255), uint8(10 * a / 255), uint8(a)}, false)
	}
	g.v.Text(cover, "NECROTIC", W/2+4, 52, 7)
	g.v.Text(cover, "COMMANDER", W/2+4, 128, 7)

	img := image.NewRGBA(image.Rect(0, 0, W, H))
	cover.ReadPixels(img.Pix)
	f, err := os.Create(g.out)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		log.Fatal(err)
	}
	log.Printf("wrote %s", g.out)
	g.done = true
}

func newGame(out string) *game {
	g := &game{w: sim.New(rand.New(rand.NewPCG(1, 2)), sim.Endless), v: render.New(), out: out}
	g.stage()
	return g
}

func (g *game) Layout(int, int) (int, int) { return W, H }

func main() {
	out := "promo/cover.png"
	if len(os.Args) > 1 {
		out = os.Args[1]
	}
	g := newGame(out)
	ebiten.SetWindowSize(W, H)
	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}
