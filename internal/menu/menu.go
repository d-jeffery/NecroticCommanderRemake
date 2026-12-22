// Package menu holds the scenes and the buttons that lead from one to another.
// It does not need a window.
package menu

import (
	"slices"

	"NecroticCommander/internal/geom"
	"NecroticCommander/internal/gesture"
)

type Scene int

const (
	Intro Scene = iota
	Help
	Guided   // the game, teaching the spells
	Endless  // the game, with every spell from the start
	GameHelp // help, opened from a game, which waits behind it

	// resume is where a button goes to return to the game that GameHelp
	// paused.
	resume Scene = -1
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
	GameHelp: {
		{Label: "BACK", Min: geom.Vec{X: 10, Y: 68}, Max: geom.Vec{X: 34, Y: 75}, To: resume},
	},
	Guided:  gameButtons,
	Endless: gameButtons,
}

// gameButtons are for touch screens, which have no Esc key. The top corners
// are clear of the wave number, and peasants enter further in.
var gameButtons = []Button{
	{Label: "MENU", Min: geom.Vec{X: 0.5, Y: 1}, Max: geom.Vec{X: 7.5, Y: 5.5}, To: Intro},
	{Label: "HELP", Min: geom.Vec{X: 36.5, Y: 1}, Max: geom.Vec{X: 43.5, Y: 5.5}, To: GameHelp},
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
	rest    []gesture.PointerEvent
	game    Scene // the game GameHelp returns to
}

// Back returns from help to the game it paused. From anywhere else, it returns
// to the intro.
func (m *Menu) Back() {
	if m.Scene == GameHelp {
		m.goTo(resume)
		return
	}
	m.goTo(Intro)
}

// goTo changes the scene. Other fingers' presses belong to the old one.
func (m *Menu) goTo(s Scene) {
	switch {
	case s == resume:
		s = m.game
	case m.Scene.Playing():
		m.game = m.Scene
	}
	m.Scene, m.presses = s, nil
}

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
//
// It returns the events of fingers that did not go down on a button, for the
// game to read. The slice is only valid until the next call. After a button
// changes the scene, it returns none.
func (m *Menu) Update(events []gesture.PointerEvent) []gesture.PointerEvent {
	m.rest = m.rest[:0]
	for _, e := range events {
		if e.Phase == gesture.Down {
			m.release(e.ID)
			for i, b := range m.Buttons() {
				if b.contains(e.Pos) {
					m.presses = append(m.presses, press{id: e.ID, button: i, over: true})
				}
			}
			if !m.pressing(e.ID) {
				m.rest = append(m.rest, e)
			}
			continue
		}
		i := slices.IndexFunc(m.presses, func(p press) bool { return p.id == e.ID })
		if i < 0 {
			m.rest = append(m.rest, e)
			continue
		}
		p := &m.presses[i]
		b := m.Buttons()[p.button]
		p.over = b.contains(e.Pos)
		if e.Phase == gesture.Up {
			if p.over {
				// Other fingers' events belong to the old scene, too.
				m.goTo(b.To)
				return nil
			}
			m.release(e.ID)
		}
	}
	return m.rest
}

func (m *Menu) pressing(id int) bool {
	return slices.ContainsFunc(m.presses, func(p press) bool { return p.id == id })
}

func (m *Menu) release(id int) {
	m.presses = slices.DeleteFunc(m.presses, func(p press) bool { return p.id == id })
}
