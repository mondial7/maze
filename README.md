# Maze

A path puzzle: walk from start to finish, collect every goal, and never step
on a cell twice, because every cell you leave becomes a wall. The finish is a
trap until the last goal is in. A dead end ends the game.

Rebuild of the original AngularJS game (2016), from scratch.

## Layout

| Path | What |
|---|---|
| `engine/` | Rules, maze format, solver, generator, difficulty, legacy import. Pure Go, no I/O |
| `bridge/`, `cmd/wasm/` | The engine compiled to WebAssembly: the apps run the same rules offline |
| `packages/shared/` | Engine loader and worker, game session, IndexedDB store, sync, API client, board, tokens |
| `apps/play/` | Player PWA at `/`: SvelteKit (static), plain CSS, offline, touch, keyboard, 2D and 3D |
| `apps/studio/` | Editor PWA at `/studio/`: paint, locks, live solver, generator, AI panel, review queue |
| `server/`, `cmd/server/` | Go API: sync, publishing, AI roles with `provider:model` per role; serves both apps |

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

## Run it

Needs Go 1.25+ and Node 22+.

    npm install
    MAZE_TOKEN=pick-a-secret npm run serve      # builds both apps, serves them on :8080

Open http://localhost:8080 to play and http://localhost:8080/studio/ to design.
In the Studio, put the same token in Settings to sync, publish and use AI.
Both apps keep working offline after the first visit.

AI is off until a role has a model, for example:

    MAZE_AI_BRIEF=anthropic:claude-sonnet-5-5 MAZE_AI_DESIGN=anthropic:claude-opus-5-5 ANTHROPIC_API_KEY=...

Any role can use another provider (`openai`, `openrouter`, `gemini`, `huggingface`):
see [server/README.md](server/README.md) for every variable.

## Deploy (Hetzner)

One small server, Caddy in front, the same pattern as the other mondspace apps.

    cd infra && HCLOUD_TOKEN=$(cat ~/.mondspace/hcloud-token) terraform apply     # once
    ssh root@<ipv4> 'bash -s' < scripts/setup-server.sh                           # once
    scripts/deploy.sh                                                             # every release

`deploy.sh` builds the image here, loads it on the server over SSH, and
streams the secrets (sops, `~/.mondspace/maze/secrets.yaml`, never in this
repository) into tmpfs there. Redeploy after a server reboot.

## Develop

    npm run dev:play          # Play on :5173, proxies /api to :8080
    npm run dev:studio        # Studio on :5174/studio/
    npm test                  # Go tests, WASM build, unit tests
    npm run check             # svelte-check, both apps
    npm run test:e2e          # Playwright with Chrome, desktop and phone
