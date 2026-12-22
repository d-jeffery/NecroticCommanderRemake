// Package app is the game as Ebitengine sees it. Every platform's entry point
// runs this.
package app

import (
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"

	"NecroticCommander/internal/input"
	"NecroticCommander/internal/menu"
	"NecroticCommander/internal/render"
	"NecroticCommander/internal/screen"
	"NecroticCommander/internal/session"
	"NecroticCommander/internal/sim"
)

// modes gives the game that each playing scene starts.
var modes = map[menu.Scene]sim.Mode{menu.Guided: sim.Guided, menu.Endless: sim.Endless}

type Game struct {
	menu    menu.Menu
	session *session.Session // nil until play starts
	input   input.Reader
	view    *render.View
}

var _ ebiten.FinalScreenDrawer = (*Game)(nil)

func New() *Game {
	return &Game{view: render.New()}
}

func (g *Game) Update() error {
	events := g.input.Poll()
	was := g.menu.Scene
	if g.input.Back() && g.menu.Scene != menu.Intro {
		g.menu.Back()
		events = nil
	} else {
		// Fingers on a button, such as the menu button in a game, stay out of
		// the game.
		events = g.menu.Update(events)
	}
	switch mode, playing := modes[g.menu.Scene]; {
	case !playing:
		switch {
		case g.session == nil:
		case g.menu.Scene == menu.GameHelp:
			if was.Playing() {
				g.session.Pause() // it waits, unchanged, behind help
			}
		default:
			// The game is thrown away, along with its effects and trails.
			g.session, g.view = nil, render.New()
		}
	case g.session == nil:
		g.session = session.New(rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())), mode)
	default:
		g.session.Update(events)
		g.view.Update(g.session.World.TakeEvents(), g.session.Pointers())
	}
	return nil
}

func (g *Game) Draw(dst *ebiten.Image) {
	if !g.menu.Scene.Playing() {
		g.view.DrawMenu(dst, &g.menu)
		return
	}
	g.view.Draw(dst, g.session.World, g.session.Pointers(), g.session.CanContinue())
	g.view.DrawButtons(dst, &g.menu)
}

// DrawFinalScreen fills the space around the game, which would be black.
func (g *Game) DrawFinalScreen(dst ebiten.FinalScreen, offscreen *ebiten.Image, geo ebiten.GeoM) {
	dst.Fill(render.Background)
	dst.DrawImage(offscreen, &ebiten.DrawImageOptions{GeoM: geo, Filter: ebiten.FilterLinear})
}

func (g *Game) Layout(int, int) (int, int) { return screen.Width, screen.Height }
