# Necrotic Commander

You are the Necrotic Commander, an ancient master of death and decay. The local peasantry want to dethrone you. Throw dark fire, drain their souls, and raise the dead to fight for you, for as many waves as you can survive.

This is a remake of the js13kGames 2022 entry [Necrotic Commander](https://js13kgames.com/2022/games/necrotic-commander) ([original source](https://github.com/js13kGames/necrotic-commander)), written in Go with [Ebitengine](https://ebitengine.org). It is designed for touchscreens first, and is also meant to run in the browser and on PC.

> **Status:** early development. The design is written, but the game isn't playable yet: the program only opens a "Hello, World!" window.

## Planned controls

| Gesture | Spell |
|---|---|
| Flick from the area around your tower | **Nether Bolt:** throw a bolt in that direction. It hits your own zombies too. |
| Hold a peasant | **Drain Soul:** slowly kill them to refill your mana |
| Tap a grave, or drag across several | **Raise Dead:** bring corpses back as zombies |
| Double-tap a zombie | **Corpse Bomb:** blow it up, damaging everything nearby |

With a mouse, make the same gestures using the left button, or press 1 to 4 to ready a spell and click a target.

## Running it

You need [Go](https://go.dev/dl/) 1.25 or later. Linux and macOS also need a C compiler and some system libraries; see the [Ebitengine install guide](https://ebitengine.org/en/documents/install.html).

**On PC:**

```sh
go run .
```

**In a browser:** run this, then open http://localhost:8080.

```sh
go run github.com/hajimehoshi/wasmserve@latest .
```

To try it on a phone, connect the phone to the same network and open port 8080 at your computer's IP address. Your firewall may ask you to allow the connection.

## Contributing

Turn on the pre-commit hook once after cloning. It blocks commits that have unformatted Go code or failing tests.

```sh
git config core.hooksPath .githooks
```

New code needs unit tests. Run them with `go test ./...`, and fix formatting with `gofmt -w .`.

- [docs/design.md](docs/design.md): game rules, gestures and screen layout
- [ARCHITECTURE.md](ARCHITECTURE.md): how the code is organised
