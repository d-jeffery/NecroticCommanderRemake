# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Context

This repository contains the code for the game "Necrotic Commander", a remake of https://js13kgames.com/2022/games/necrotic-commander using Ebitengine (`github.com/hajimehoshi/ebiten/v2`), written in Go.

The original source code is at https://github.com/js13kGames/necrotic-commander.

The game is mobile-first: it is best played on a touch device where the user can swipe. It must also run on the web and PC.

Read these before working on the game, and keep them up to date with the code:

- `docs/design.md`: game rules, gesture controls, screen layout
- `ARCHITECTURE.md`: packages, data flow, platform builds, and drawing performance (from Ebitengine's [performance tips](https://ebitengine.org/en/documents/performancetips.html))

## Status

First playable version: intro and help screens, and Guided and Endless modes with all four spells and all gestures, drawn with placeholder shapes. In a game, the Menu button and Esc return to the menu, and the Help button pauses it to show help. Not built yet: Certain Death mode, 1 to 4 keys, sound, final art, and the mobile apps.

## Commands

```sh
go run .                          # opens a game window; blocks until it is closed
go run -tags ebitenginedebug .    # the same, logging every frame's draw commands
go build ./...                    # compile check without opening a window
sh scripts/build-web.sh           # browser build, into build/web
go run ./cmd/cover                # redraws promo/cover.png; opens a window briefly
go vet ./...
gofmt -l .                        # lists unformatted files; prints nothing when clean
gofmt -w .                        # fixes formatting
go test ./...
go test ./internal/sim -run '^TestDrain$'   # single test
sh scripts/check.sh               # everything CI checks before release: gofmt, vet, staticcheck, tests, coverage
```

## Seeing the game run

The `go-ebiten-mcp` server (`.mcp.json`) starts the game, takes screenshots, sends input and reads game state. Use it to check visual and input changes.

- On Windows, `game_stop` leaves the game running, and the next `game_start` then reuses that old build. After `game_stop`, run this in PowerShell: `Stop-Process -Id (Get-NetTCPConnection -LocalPort 8384 -State Listen).OwningProcess`
- It uses a patched copy in `third_party/go-ebiten-mcp`, tied to Ebitengine v2.10.7. Read `third_party/README.md` before upgrading Ebitengine. If input stops working, check `injection` in `game_input_state`.

## Repository rules

- Cover new code with unit tests in the same change. Keep game logic in functions that don't need a window or `*ebiten.Image`, so `go test` can exercise it.
- Before a commit, formatting must be clean (`gofmt -l .` prints nothing) and `go test ./...` must pass. `.githooks/pre-commit` enforces both; never bypass it with `--no-verify`.
- Before a push, `sh scripts/check.sh` must pass. CI runs it, and publishes only when it passes. Together, the packages that can be tested without a window need 90% coverage. `internal/app`, `internal/render` and `cmd` are left out of that total, so keep rules out of them.
- Git does not enable the hook on clone. Run `git config core.hooksPath .githooks` once per clone.

## Architecture

See `ARCHITECTURE.md` for the packages. The rules that matter most:

- `internal/sim` and `internal/gesture` must not import Ebitengine. Game rules go in `sim`, with a test.
- `Update` runs 60 times a second and is the only place state changes. Rules count ticks, never clock time. `Draw` runs separately and only reads.
- Positions are in world units (44x80 on screen, y down), not pixels. The screen is 720x1280.
- Gesture thresholds are constants at the top of `internal/gesture/gesture.go`; balance values are at the top of `internal/sim/sim.go`.
