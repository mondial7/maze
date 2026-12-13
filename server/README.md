# Maze server

Go API for Maze: public mazes, the owner's sync, publishing, the engine
over HTTP, and AI roles behind any provider. It also serves the Play and
Studio builds from one origin, so both PWAs share IndexedDB.

    MAZE_TOKEN=change-me go run ./cmd/server

Then open http://localhost:8080/api/health. Tests: `go test ./...` (no
network; AI tests use fake models).

## Layout

| Path | What |
|---|---|
| `cmd/server` | env config, wiring, graceful shutdown |
| `server/store` | SQLite (modernc.org/sqlite, no cgo): mazes, review queue, batch jobs |
| `server/api` | HTTP handlers, owner auth, CORS, static apps |
| `server/ai` | model port and the roles: brief, designer, critic, batch |
| `server/ai/anthropic` | Claude adapter (official Go SDK) |
| `server/ai/openai` | OpenAI-compatible adapter (OpenAI, OpenRouter, Gemini, Hugging Face, Ollama) |
| `server/ai/providers` | `provider:model` settings per role |
| `server/style` | style profile measured from the owner's mazes |

## Environment

| Variable | Default | What |
|---|---|---|
| `MAZE_ADDR` | `:8080` | listen address |
| `MAZE_DB` | `maze.db` | SQLite file |
| `MAZE_TOKEN` | (none) | owner bearer token; unset means owner endpoints refuse everyone |
| `MAZE_CORS_ORIGINS` | (none) | comma list of origins allowed for local dev |
| `MAZE_PLAY_DIR` | (none) | Play build, served at `/` |
| `MAZE_STUDIO_DIR` | (none) | Studio build, served at `/studio/` |
| `MAZE_AI_BRIEF` | (none) | `provider:model` for brief to params, e.g. `anthropic:claude-sonnet-5-5` |
| `MAZE_AI_DESIGN` | (none) | designer agent, e.g. `anthropic:claude-opus-5-5` |
| `MAZE_AI_CRITIC` | (none) | critic, e.g. `openrouter:z-ai/glm-4.6` |
| `MAZE_AI_BATCH` | (none) | batch packs (brief step); the critic role adds notes when set |
| `ANTHROPIC_API_KEY` | | for `anthropic:` |
| `OPENAI_API_KEY`, `OPENAI_BASE_URL` | base `https://api.openai.com/v1` | for `openai:` (any compatible endpoint) |
| `OPENROUTER_API_KEY` | | for `openrouter:` (`https://openrouter.ai/api/v1`) |
| `GEMINI_API_KEY` | | for `gemini:` (Gemini's OpenAI endpoint) |
| `HF_TOKEN` | | for `huggingface:` (`https://router.huggingface.co/v1`) |
| `OLLAMA_BASE_URL` | `http://localhost:11434/v1` | for `ollama:` (no key) |

A role left unset answers 503 with the setting to fill in, and the apps
hide the feature. The model id may contain colons (`ollama:llama3.1:8b`).

## Endpoints

(auth) needs `Authorization: Bearer $MAZE_TOKEN`; otherwise 401. Errors
are `{"error": "..."}`.

| Method and path | What |
|---|---|
| `GET /api/health` | `{"ok":true}` |
| `GET /api/mazes` | published, non-deleted `[{id,name,maze,status,rev,updatedAt}]` |
| `GET /api/mazes/{id}` | one maze; drafts only with auth, else 404 |
| `GET /api/sync?since=REV` (auth) | `{rev, changes:[{id,name,maze,status,rev,updatedAt,deleted}]}` |
| `POST /api/sync` (auth) | `{changes:[{id,name,maze,status,updatedAt,deleted}]}` → `{rev, accepted:[ids], rejected:[{id,error}]}` |
| `POST /api/mazes/{id}/publish` (auth) | needs 1 to 3 solutions, else 422 `{error, report}` |
| `POST /api/mazes/{id}/unpublish` (auth) | back to draft |
| `POST /api/analyze` | `{maze}` → engine report |
| `POST /api/generate` | `{params, locked:[{row,col,cell}]}` → `{maze, report}`; 41x41 at most |
| `GET /api/style` (auth) | style profile of the owner's mazes |
| `POST /api/ai/brief` (auth) | `{text}` → engine params |
| `POST /api/ai/design` (auth) | `{maze, instruction, locked:[{row,col}], minSolutions, maxSolutions}` → `{maze, report, notes, ok}` |
| `POST /api/ai/critique` (auth) | `{maze}` → `{summary, suggestions:[{text, cells:[{row,col}]}]}` |
| `POST /api/ai/batch` (auth) | `{brief, count}` (1 to 50) → 202 `{jobId}` |
| `GET /api/ai/batch/{id}` (auth) | `{id, brief, count, done, state, error}`; state `running`, `done`, `failed` or `stopped` |
| `GET /api/review` (auth) | pending generated mazes |
| `POST /api/review/{id}/accept` (auth) | stores it as a new draft and returns it |
| `POST /api/review/{id}/drop` (auth) | drops it |

Mazes are v1 JSON: `{"v":1,"name":"...","rows":["#S#",...]}`.

### Sync rules

- Every write gets the next server-wide `rev`; clients pull with the
  last `rev` they saw.
- Last write wins per id, by the client's `updatedAt` (ms). An older
  change is rejected with `stale: ...`, so the client should pull.
- A change is rejected if its maze does not parse, or if it is
  `published` without 1 to 3 solutions. Tombstones (`deleted: true`)
  need no maze.

## AI

The engine is the judge of every maze; models only propose. The designer
edits through tools (`analyze`, `set_cells`, `done`), may not touch
locked cells, stops after 12 model calls, and returns the best valid
maze it saw. Prompts live in `server/ai/prompts.go`.

Current Claude models reject forced tool choice, so the Anthropic
adapter asks for the tool in the system prompt and the roles retry once
if it is not called. Claude Opus 5.5 / Sonnet 5.5 (and Fable, Opus 5)
get server-side refusal fallbacks (`fallbacks: "default"`).

## Caching of the apps

`index.html`, `sw.js` and `*.webmanifest` are sent with
`Cache-Control: no-cache`; `_app/immutable/*` with a one-year immutable
cache. App routes without an extension fall back to `index.html`;
missing assets are 404s.
