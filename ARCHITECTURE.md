# Architecture

How the code is organised and why. For game rules and gestures, see [docs/design.md](docs/design.md).

> **Status:** this describes the code as it is, except where something is marked *planned*.

## Goals

- **One game, three platforms.** Phone, browser and PC share everything except a small entry point.
- **Testable without a window.** Rules and gesture recognition are plain Go and never import Ebitengine.
- **Repeatable.** The same inputs and random seed always produce the same game.

## Packages

| Package | Job | Uses Ebitengine |
|---|---|---|
| `main` (root) | PC and browser entry point: sets up the window and starts the game | Yes |
| `cmd/cover` | Draws the itch.io cover image, `promo/cover.png`, from a hand-placed scene | Yes |
| `mobile` *(planned)* | Android and iOS entry point: passes the game to `mobile.SetGame` | Yes |
| `internal/app` | Implements `ebiten.Game` and connects the packages below | Yes |
| `internal/menu` | Intro and help scenes: their buttons, and which scene is showing | No |
| `internal/session` | Passes gestures to the simulation, and starts a new game after a loss | No |
| `internal/input` | Reads touches, mouse and keys into one kind of pointer event | Yes |
| `internal/gesture` | Turns pointer events into gestures | No |
| `internal/sim` | All game rules: waves, units, spells, collisions | No |
| `internal/render` | Draws the menu scenes, simulation, effects and HUD. Sound is *planned*. | Yes |
| `internal/screen` | Screen size, and conversion between pixels and world units | No |
| `internal/geom` | The 2D vector the others share | No |

`ebitenmobile` can't bind a `main` package, so the game lives in `internal/app` and both entry points stay tiny.

## What happens each tick

Ebitengine calls `Update` 60 times per second:

```
touch / mouse / keys
        |
  internal/input      pointer events: ID, position, down/move/up
        |
  internal/session
        |
  internal/gesture    tap, hold, drag, flick
        |
  internal/sim        pick target, cast spell, advance one tick
        |
  events              bolt hit, unit died, grave raised...
        |
  internal/render     effects (sounds planned)
```

Pointer events pass through `internal/menu` first. On the intro and help scenes it uses them all. In a game it keeps the fingers that went down on the Menu or Help button, and passes the rest on to the session. Help from a game keeps the session, which is neither updated nor drawn until Back returns to it. The session is created when the player picks Guided or Endless, so no game runs behind the menu. In Guided mode the simulation itself pauses for each lesson, and the session dismisses it on a tap.

`Draw` runs separately, at the display's frame rate. It reads the menu or simulation and never changes it.

## Key decisions

**Gestures don't know about the game.** The recogniser reports what the finger did and where, and the simulation decides what was touched. The recogniser is given the casting zone's boundary, because where a press starts decides whether it can become a flick. For a double-tap, the simulation remembers which zombie the previous tap picked, because the zombie may have moved between taps.

**Spells are checked in one place.** Gestures call methods on the simulation such as `Tap` and `Flick`, and it alone checks targets, mana and cooldowns. The *planned* 1 to 4 keys should go through the same checks.

**Time is counted in ticks.** Rules are written per second and converted using a fixed 60 ticks per second. Nothing in the simulation reads the clock.

**Randomness is passed in.** The simulation receives its random source when created, so tests can use a fixed seed.

**The simulation reports events.** It never plays sounds or creates particles. It returns what happened on each tick, and the renderer reacts.

## Drawing performance

These follow Ebitengine's [performance tips](https://ebitengine.org/en/documents/performancetips.html). Phones in a browser are the slowest place the game runs, and the GPU's cost there is mostly the number of draw commands.

- **Draw similar things one after another.** Ebitengine merges consecutive draws into one command when they share the target, blend and filter. Shapes drawn with `vector` and antialiasing are merged too, but each run of them costs 4 commands, and a plain rectangle in between starts a new run. That is why `View.Draw` draws everything antialiased, from the tower to the effects, before the health bars. A busy wave takes 9 commands; drawing each unit's bar with the unit took 44.
- **Measure, don't guess.** `go run -tags ebitenginedebug .` logs every frame's real draw commands, with the line that started each one. Count `draw-triangles` lines in a frame after the first 30 or so, by which time text images have joined Ebitengine's shared texture.
- **Don't read pixels back, or change an image after drawing from it.** `At`, `ReadPixels` and `WritePixels` wait for the GPU. Text labels are drawn once, cached in `View`, and only read after that. Never draw from the screen. `cmd/cover` reads pixels once, at the end, which is fine for a program that isn't the game.
- **Don't create images every frame.** Cache them, as the text labels are.
- **Sound** (*planned*): a new `audio.Player` for each short effect is fine, but music should reuse one player.

The page's tip about preferring the discrete GPU on Windows needs Cgo, and this game is far too light to need it.

## Coordinates

The world is 44x80 units, with 16 pixels to a unit. `Layout` always returns 720x1280, and Ebitengine scales that to fit the device, so input positions arrive in the same 720x1280 space.

The origin is top left and y points down, as in Ebitengine. The original game's y axis points up, so positions copied from its source must be converted with `y = 80 - y`.

Only `internal/input`, `internal/render` and `internal/screen` deal with pixels. Everything else uses world units.

## Platform notes

| Platform | Build | Watch for |
|---|---|---|
| PC | `go build .` | Resizable window in portrait shape |
| Browser | `sh scripts/build-web.sh`, also run by `.github/workflows/web.yml`, which publishes `main` to GitHub Pages and itch.io once `scripts/check.sh` passes | The host page, `web/index.html`, must include `wasm_exec.js` from the same Go version, and block scrolling, pinch zoom and long-press menus. Browsers allow sound only after the first touch or click. |
| Android, iOS | `ebitenmobile bind -target android ./mobile` (or `-target ios`) | Needs the platform's SDK. Keep gestures clear of system edge swipes, and pause when the app goes to the background. |

In Ebitengine, a touch's position is no longer available on the tick it is released, so `internal/input` remembers the last one. It finds presses and releases by comparing touches with the tick before. Don't use `inpututil` for touches: it can't see the simulated ones from `go-ebiten-mcp`.

## Testing

- **`gesture`:** feed in pointer events and check the gestures, including the limits of each threshold.
- **`sim`:** set up a small scene, advance it, and check health, mana and unit counts.
- **`menu`:** check where each button leads, and that sliding off one cancels.
- **`session`:** check that gestures reach the right spell, and that restarting works.
- **`input`, `render`, `app`:** keep these thin and check them by running the game. Gesture feel has to be tested on a real phone.
