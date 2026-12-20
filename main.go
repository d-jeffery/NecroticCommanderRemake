// Necrotic Commander for PC and the browser.
package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"

	"NecroticCommander/internal/app"
	"NecroticCommander/internal/screen"
)

func main() {
	ebiten.SetWindowTitle("Necrotic Commander")
	ebiten.SetWindowSize(screen.Width*5/8, screen.Height*5/8)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)

	// The same as ebiten.RunGame unless EBITEN_MCP_ADDR is set.
	newGame := func() ebiten.Game { return app.New() }

	// if err := ebitenmcp.RunGame(newGame(), ebitenmcp.WithFactory(newGame)); err != nil {
	if err := ebiten.RunGame(newGame()); err != nil {
		log.Fatal(err)
	}
}
