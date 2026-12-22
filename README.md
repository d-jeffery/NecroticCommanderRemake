# Necrotic Commander

[![Build](https://github.com/d-jeffery/NecroticCommanderRemake/actions/workflows/web.yml/badge.svg?branch=main)](https://github.com/d-jeffery/NecroticCommanderRemake/actions/workflows/web.yml?query=branch%3Amain)
[![Coverage](https://img.shields.io/endpoint?url=https%3A%2F%2Fdaniel-jeffery.me%2FNecroticCommanderRemake%2Fcoverage.json)](https://github.com/d-jeffery/NecroticCommanderRemake/actions/workflows/web.yml)

You are the Necrotic Commander, an ancient master of death and decay. The local peasantry want to dethrone you. Throw dark fire, drain their souls, and raise the dead to fight for you, for as many waves as you can survive.

This is a remake of the js13kGames 2022 entry [Necrotic Commander](https://js13kgames.com/2022/games/necrotic-commander) ([original source](https://github.com/js13kGames/necrotic-commander)), written in Go with [Ebitengine](https://ebitengine.org). It is designed for touchscreens first, and is also meant to run in the browser and on PC.

> **Status:** first playable version. It has an intro screen, a help screen, and Guided and Endless modes with all four spells, drawn with placeholder shapes. Sound, final art, the other modes and the mobile apps are still to come.

## Controls

| Gesture | Spell |
|---|---|
| Flick from the area around your tower | **Nether Bolt:** throw a bolt in that direction. It hits your own zombies too. |
| Hold a peasant | **Drain Soul:** slowly kill them to refill your mana |
| Tap a grave, or drag across several | **Raise Dead:** bring corpses back as zombies |
| Double-tap a zombie | **Corpse Bomb:** blow it up, damaging everything nearby |

With a mouse, make the same gestures using the left button.

## Running it

You need [Go](https://go.dev/dl/) 1.27.5 or later. Linux and macOS also need a C compiler and some system libraries; see the [Ebitengine install guide](https://ebitengine.org/en/documents/install.html).

**On PC:**

```sh
go run .
```

**In a browser:** run this, then open http://localhost:8080.

```sh
go run github.com/hajimehoshi/wasmserve@latest .
```

To make a copy you can host, run `sh scripts/build-web.sh` (in Git Bash on Windows). It writes to `build/web`. GitHub Actions makes the same build on every pull request and push to `main`; download it from the run's page, under Artifacts.

To try it on a phone, connect the phone to the same network and open port 8080 at your computer's IP address. Your firewall may ask you to allow the connection.

## Publishing

Every push to `main` publishes the browser version, once the checks in `scripts/check.sh` pass, to:

- GitHub Pages: https://d-jeffery.github.io/NecroticCommanderRemake/
- itch.io: https://slothlikeman.itch.io/necrotic-commander

This needs some setup once:

1. **GitHub Pages:** in the repository's Settings > Pages, set Source to **GitHub Actions**. A private repository needs a paid GitHub plan for this.
2. **itch.io key:** create an API key at https://itch.io/user/settings/api-keys. In the repository's Settings > Secrets and variables > Actions, add it as a secret named `BUTLER_API_KEY`.
3. **itch.io page:** create the page if it doesn't exist, with **HTML** as the kind of project. After the first upload, tick **This file will be played in the browser**, set the size to 450x800, and turn on **Mobile friendly** in portrait.

## Contributing

Turn on the pre-commit hook once after cloning. It blocks commits that have unformatted Go code or failing tests.

```sh
git config core.hooksPath .githooks
```

New code needs unit tests. Run them with `go test ./...`, and fix formatting with `gofmt -w .`.

Before pushing, run `sh scripts/check.sh`. It is what CI runs before publishing: formatting, `go vet`, [staticcheck](https://staticcheck.dev), and the tests. Together, the packages that can be tested without a window need at least 90% coverage. The badge at the top shows their coverage on `main`, which the Pages deploy publishes as `coverage.json`.

- [docs/design.md](docs/design.md): game rules, gestures and screen layout
- [ARCHITECTURE.md](ARCHITECTURE.md): how the code is organised
