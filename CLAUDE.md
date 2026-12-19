# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Context

This repository contains the code for the game "Necrotic Commander", a remake of https://js13kgames.com/2022/games/necrotic-commander using Ebitengine (`github.com/hajimehoshi/ebiten/v2`), written in Go.

The original source code is at https://github.com/js13kGames/necrotic-commander.

The game is mobile-first: it is best played on a touch device where the user can swipe. It must also run on the web and PC.

Read these before working on the game, and keep them up to date with the code:

- `docs/design.md`: game rules, gesture controls, screen layout
- `ARCHITECTURE.md`: planned packages, data flow, platform builds

## Status

Currently only the Ebitengine "Hello, World!" starter in `main.go`: no game logic, assets or tests yet.

## Commands

```sh
go run .                          # opens a game window; blocks until it is closed
go build ./...                    # compile check without opening a window
go vet ./...
gofmt -l .                        # lists unformatted files; prints nothing when clean
gofmt -w .                        # fixes formatting
go test ./...
go test ./path/to/pkg -run '^TestName$'   # single test
```

## Seeing the game run

The `go-ebiten-mcp` server (`.mcp.json`) starts the game, takes screenshots, sends input and reads game state. Use it to check visual and input changes.

- On Windows, `game_stop` leaves the game running, and the next `game_start` then reuses that old build. After `game_stop`, run this in PowerShell: `Stop-Process -Id (Get-NetTCPConnection -LocalPort 8384 -State Listen).OwningProcess`
- It uses a patched copy in `third_party/go-ebiten-mcp`, tied to Ebitengine v2.10.7. Read `third_party/README.md` before upgrading Ebitengine. If input stops working, check `injection` in `game_input_state`.

## Repository rules

- Cover new code with unit tests in the same change. Keep game logic in functions that don't need a window or `*ebiten.Image`, so `go test` can exercise it.
- Before a commit, formatting must be clean (`gofmt -l .` prints nothing) and `go test ./...` must pass. `.githooks/pre-commit` enforces both; never bypass it with `--no-verify`.
- Git does not enable the hook on clone. Run `git config core.hooksPath .githooks` once per clone.

## Architecture

`main()` configures the window and passes a `*Game` to `ebiten.RunGame`, which drives everything through three methods:

- `Update` advances game state. It runs at a fixed tick rate (60 per second by default), so logic counts ticks rather than frame time.
- `Draw` only renders. It runs at the display's frame rate, independently of `Update`, so it must not change game state.
- `Layout` returns the logical resolution, fixed at 320x240. Ebitengine scales that to the window (640x480), so drawing and cursor coordinates are in 320x240 space, not window pixels.
