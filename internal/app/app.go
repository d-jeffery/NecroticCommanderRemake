// Package app is the game as Ebitengine sees it. Every platform's entry point
// runs this.
package app

import (
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"

	"NecroticCommander/internal/input"
	"NecroticCommander/internal/render"
	"NecroticCommander/internal/screen"
	"NecroticCommander/internal/session"
)

type Game struct {
	session *session.Session
	input   input.Reader
	view    *render.View
}

var _ ebiten.FinalScreenDrawer = (*Game)(nil)

func New() *Game {
	return &Game{
		session: session.New(rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))),
		view:    render.New(),
	}
}

func (g *Game) Update() error {
	g.session.Update(g.input.Poll())
	g.view.Update(g.session.World.TakeEvents(), g.session.Pointers())
	return nil
}

func (g *Game) Draw(dst *ebiten.Image) {
	g.view.Draw(dst, g.session.World, g.session.Pointers(), g.session.CanRestart())
}

// DrawFinalScreen fills the space around the game, which would be black.
func (g *Game) DrawFinalScreen(dst ebiten.FinalScreen, offscreen *ebiten.Image, geo ebiten.GeoM) {
	dst.Fill(render.Background)
	dst.DrawImage(offscreen, &ebiten.DrawImageOptions{GeoM: geo, Filter: ebiten.FilterLinear})
}

func (g *Game) Layout(int, int) (int, int) { return screen.Width, screen.Height }
