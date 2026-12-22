// Package menu holds the scenes and the buttons that lead from one to another.
// It does not need a window.
package menu

import (
	"NecroticCommander/internal/geom"
	"NecroticCommander/internal/gesture"
)

type Scene int

const (
	Intro Scene = iota
	Help
	Guided  // the game, teaching the spells; it has no buttons
	Endless // the game, with every spell from the start
)

// Playing reports whether the scene is a game rather than a menu.
func (s Scene) Playing() bool { return s == Guided || s == Endless }

// Button is a rectangle, in world units, that leads to another scene.
type Button struct {
	Label    string
	Min, Max geom.Vec
	To       Scene
}

func (b Button) contains(p geom.Vec) bool {
	return p.X >= b.Min.X && p.X <= b.Max.X && p.Y >= b.Min.Y && p.Y <= b.Max.Y
}

var buttons = map[Scene][]Button{
	Intro: {
		{Label: "GUIDED", Min: geom.Vec{X: 10, Y: 44}, Max: geom.Vec{X: 34, Y: 51}, To: Guided},
		{Label: "ENDLESS", Min: geom.Vec{X: 10, Y: 54}, Max: geom.Vec{X: 34, Y: 61}, To: Endless},
		{Label: "HELP", Min: geom.Vec{X: 10, Y: 64}, Max: geom.Vec{X: 34, Y: 71}, To: Help},
	},
	Help: {
		{Label: "BACK", Min: geom.Vec{X: 10, Y: 68}, Max: geom.Vec{X: 34, Y: 75}, To: Intro},
	},
}

// press is a finger that went down on a button.
type press struct {
	id     int
	button int
	over   bool // still on the button
}

// Menu is the current scene. The zero value shows the intro.
type Menu struct {
	Scene   Scene
	presses []press
}

// Back returns to the intro, from help or a game.
func (m *Menu) Back() { m.Scene, m.presses = Intro, nil }

// Buttons returns the current scene's buttons.
func (m *Menu) Buttons() []Button { return buttons[m.Scene] }

// Pressed reports whether a finger is holding down the button at index i.
func (m *Menu) Pressed(i int) bool {
	for _, p := range m.presses {
		if p.button == i && p.over {
			return true
		}
	}
	return false
}

// Update handles one tick's events. A button works when a finger goes down on
// it and is released on it, however long that takes, so sliding off cancels.
func (m *Menu) Update(events []gesture.PointerEvent) {
	for _, e := range events {
		if e.Phase == gesture.Down {
			m.release(e.ID)
			for i, b := range m.Buttons() {
				if b.contains(e.Pos) {
					m.presses = append(m.presses, press{id: e.ID, button: i, over: true})
				}
			}
			continue
		}
		for i := range m.presses {
			p := &m.presses[i]
			if p.id != e.ID {
				continue
			}
			b := m.Buttons()[p.button]
			p.over = b.contains(e.Pos)
			if e.Phase == gesture.Up {
				if p.over {
					// Other fingers' presses belong to the old scene.
					m.Scene, m.presses = b.To, nil
					return
				}
				m.release(e.ID)
			}
			break
		}
	}
}

func (m *Menu) release(id int) {
	for i, p := range m.presses {
		if p.id == id {
			m.presses = append(m.presses[:i], m.presses[i+1:]...)
			return
		}
	}
}
