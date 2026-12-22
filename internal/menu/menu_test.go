package menu

import (
	"testing"

	"NecroticCommander/internal/geom"
	"NecroticCommander/internal/gesture"
	"NecroticCommander/internal/screen"
)

func centre(b Button) geom.Vec { return b.Min.Add(b.Max).Scale(0.5) }

func send(m *Menu, id int, phase gesture.Phase, pos geom.Vec) {
	m.Update([]gesture.PointerEvent{{ID: id, Phase: phase, Pos: pos}})
}

func click(t *testing.T, m *Menu, label string) {
	t.Helper()
	for _, b := range m.Buttons() {
		if b.Label == label {
			send(m, 0, gesture.Down, centre(b))
			send(m, 0, gesture.Up, centre(b))
			return
		}
	}
	t.Fatalf("no %s button", label)
}

func TestNavigation(t *testing.T) {
	for _, play := range []struct {
		label string
		want  Scene
	}{{"GUIDED", Guided}, {"ENDLESS", Endless}} {
		var m Menu
		for _, step := range []struct {
			label string
			want  Scene
		}{{"HELP", Help}, {"BACK", Intro}, play} {
			click(t, &m, step.label)
			if m.Scene != step.want {
				t.Fatalf("%s led to scene %d, want %d", step.label, m.Scene, step.want)
			}
		}
		if !m.Scene.Playing() {
			t.Errorf("%s should start a game", play.label)
		}
	}
	for _, s := range []Scene{Intro, Help} {
		if s.Playing() {
			t.Errorf("scene %d is a menu, not a game", s)
		}
	}
}

func TestBack(t *testing.T) {
	for _, label := range []string{"HELP", "GUIDED", "ENDLESS"} {
		var m Menu
		click(t, &m, label)
		if bs := m.Buttons(); len(bs) > 0 {
			send(&m, 0, gesture.Down, centre(bs[0])) // a press left over from help
		}
		m.Back()
		if m.Scene != Intro || m.Pressed(0) {
			t.Errorf("back from %s: scene %d, pressed %v", label, m.Scene, m.Pressed(0))
		}
	}
}

func TestPressMustStartAndEndOnButton(t *testing.T) {
	var m Menu
	on, off := centre(m.Buttons()[0]), geom.Vec{}

	send(&m, 0, gesture.Down, on)
	if !m.Pressed(0) || m.Pressed(1) || m.Scene != Intro {
		t.Fatal("pressing should only highlight the button")
	}
	send(&m, 0, gesture.Move, off)
	if m.Pressed(0) {
		t.Error("sliding off should remove the highlight")
	}
	send(&m, 0, gesture.Up, off)
	if m.Scene != Intro {
		t.Error("sliding off should cancel")
	}

	send(&m, 0, gesture.Down, off)
	send(&m, 0, gesture.Move, on)
	send(&m, 0, gesture.Up, on)
	if m.Scene != Intro {
		t.Error("a press that starts elsewhere should do nothing")
	}
}

func TestSecondFingerDoesNotCarryOver(t *testing.T) {
	var m Menu
	help := centre(m.Buttons()[2])
	send(&m, 1, gesture.Down, help)
	send(&m, 2, gesture.Down, help)
	send(&m, 1, gesture.Up, help)
	if m.Scene != Help || m.Pressed(0) {
		t.Fatal("the first release should open help with nothing pressed")
	}
	send(&m, 2, gesture.Up, centre(m.Buttons()[0]))
	if m.Scene != Help {
		t.Error("a finger from the old scene should not press a new button")
	}
}

func TestButtonsFitScreenWithoutOverlap(t *testing.T) {
	for scene, bs := range buttons {
		bottom := 0.0
		for _, b := range bs {
			x0, y0 := screen.ToPixels(b.Min)
			x1, y1 := screen.ToPixels(b.Max)
			if x0 < 0 || y0 < 0 || x1 > screen.Width || y1 > screen.Height || b.Min.Y < bottom {
				t.Errorf("scene %d: %s is misplaced", scene, b.Label)
			}
			bottom = b.Max.Y
		}
	}
}
