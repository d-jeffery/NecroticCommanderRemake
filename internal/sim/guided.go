package sim

// Mode is the way a game is played.
type Mode int

const (
	// Endless starts with every spell and never stops to explain.
	Endless Mode = iota
	// Guided teaches one spell in each of the first waves, and keeps the
	// others locked until then.
	Guided
)

type Spell int

const (
	NetherBolt Spell = iota
	DrainSoul
	RaiseDead
	CorpseBomb

	spellCount = iota
)

// Lesson is what the game stops to explain.
type Lesson int

const (
	NoLesson Lesson = iota
	LearnBolt
	LearnDrain
	LearnRaise
	LearnBomb
	LearnRefill // the graves fill again
)

// Spell returns the spell a lesson teaches. ok is false for a lesson that
// teaches none.
func (l Lesson) Spell() (s Spell, ok bool) {
	if l >= LearnBolt && l <= LearnBomb {
		return Spell(l - LearnBolt), true
	}
	return 0, false
}

// Knows reports whether the necromancer can cast s yet.
func (w *World) Knows(s Spell) bool { return int(s) < w.known }

// Dismiss puts away the lesson, and the game goes on.
func (w *World) Dismiss() { w.Lesson = NoLesson }

// paused reports whether the game is waiting, for the player to read a lesson
// or because it is over. Nothing moves and no spell works while it is.
func (w *World) paused() bool { return w.Over || w.Lesson != NoLesson }

// teach shows the lesson for the wave that is starting, if it has one.
func (w *World) teach() {
	if w.Mode != Guided {
		return
	}
	switch {
	case w.Wave <= spellCount:
		w.known = w.Wave
		w.Lesson = LearnBolt + Lesson(w.Wave-1)
	case w.Wave == refillEvery:
		w.Lesson = LearnRefill
	}
}
