# Maze

A path puzzle: walk from start to finish, collect every goal, and never step
on a cell twice, because every cell you leave becomes a wall. The finish is a
trap until the last goal is in. A dead end ends the game.

Rebuild of the original AngularJS game (2016), from scratch.

## Layout

| Path | What | Status |
|---|---|---|
| `engine/` | Rules, maze format, solver, legacy import. Pure Go, no I/O | done (M0) |
| `cmd/wasm/` | The engine compiled to WebAssembly for the apps | next |
| `apps/play/` | Player PWA: SvelteKit (static), plain CSS, offline-first, 2D then 3D (Threlte) | planned |
| `apps/studio/` | Maze editor PWA: live solver, generator, AI assist | planned |
| `server/` | Go API: sync, publishing, AI gateway (provider:model per role) | planned |

## Rules a maze must meet

- Exactly one start and one finish, rectangular grid.
- 1 to 3 solutions (the solver counts to 4 to spot "too many").
- How much of the board the solution uses is a design choice per maze.

## Milestones

- M0 engine: format, rules, solver, legacy import
- M1 WASM bridge + Play app in 2D, offline, touch/drag, keyboard, Classic hover mode
- M2 Studio: editor on phone and desktop, live solver badge, undo/redo, locked cells
- M3 rule-based generator (solution first) + difficulty metrics, offline in a worker
- M4 Go server: sync, publishing, maze links/QR
- M5 AI roles: brief to settings, designer agent, critic, style profile, batch packs
- M6 3D view

## Develop

    go test ./...
