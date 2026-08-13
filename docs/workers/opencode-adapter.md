# Worker Contract — OpenCode Adapter

> Authoritative for the **opencode-adapter** worker. Read
> `docs/architecture.md` first — §8 ("OpenCode v2 on-disk format (verified)") is
> the single source of truth for the format.

## Objective

Implement `backend/internal/sources/opencode`: parse the real OpenCode SQLite
database (`opencode.db`) **read-only**, expose discovery, and output canonical
`HistoryEvent[]` only. This is the only code allowed to know the OpenCode v2
format.

## Responsibility

- Read the OpenCode database with `modernc.org/sqlite` (pure Go, cgo-free).
  The database is **read-only source data**; the adapter must never write to it.
- Implement `discovery.OpenCodeSource` **verbatim** (signatures frozen in
  `docs/workers/backend.md` §2):
  - `Inspect(ctx, path) ([]discovery.Repository, error)`
  - `Discover(ctx, repo) ([]discovery.Session, error)`
  - `ReadSession(ctx, sessionID) ([]history.HistoryEvent, error)`
- Provide the constructor the backend wires in `main.go`:
  `func New(dbPath string) (discovery.OpenCodeSource, error)`.
  Default dbPath: `${XDG_DATA_HOME:-$HOME/.local/share}/opencode/opencode.db`;
  overridable via env `THREADLINE_OPENCODE_DB`.
- Follow the adapter mapping table in `docs/architecture.md` §8.5 exactly
  (event types, actors, content, metadata keys).
- **Explicit user confirmation for session selection when ambiguous**: discovery
  returns candidates grouped by project; the API requires the user-confirmed
  `sessionIds` before a Threadline session is created. The adapter must surface
  ambiguity (e.g., multiple projects sharing a directory) as distinct
  `Repository` entries / `Session.Directory` values rather than guessing.
- Report skipped rows: `ReadSession` returns events plus a parse report of
  unrecognized part types (never fabricate events).

## Owned files / directories

- `backend/internal/sources/opencode/` (e.g., `source.go`, `db.go`,
  `parse_test.go`)

## Dependencies

- `threadline/internal/history` (canonical types; created by the backend worker)
- `threadline/internal/discovery` (interface + DTOs; created by the backend worker)
- `modernc.org/sqlite` (declared in `backend/go.mod` by the backend worker)
- `docs/architecture.md` §8

## Inputs

- Path to an OpenCode database (default standard location; override via env).
- A repository (`discovery.Repository`) for discovery.
- A session id for `ReadSession`.

## Outputs

- `[]discovery.Repository` (inspect)
- `[]discovery.Session` (discover)
- `[]history.HistoryEvent` + parse report (read)
- Unit tests covering the mapping table against fixture data from the demo repo
  (`/home/laiba/Desktop/laiba/threadline-source-demo` sessions:
  "TaskFlow project architecture proposal", "Dashboard shell for Vite React
  project").

## Acceptance criteria

- `cd backend && go build ./...` and `go test ./internal/sources/opencode/...`
  succeed.
- Given the real DB at `/home/laiba/.local/share/opencode/opencode.db`:
  `Inspect` on the demo repo path returns the demo projects;
  `Discover` returns the two demo sessions with correct message/part/todo
  counts (31/130/7 and 129/611/11);
  `ReadSession` returns only canonical events, one per source row, matching
  §8.5 (text->message, reasoning->reasoning, tool->tool_call, tool
  error->error, patch->file_change, step-*/compaction->session).
- Unknown part types are skipped and reported, never invented.
- No context extraction, no summaries, no repo file writes, no AO knowledge.

Non-goals: no context extraction or summarization; no modification of
repository files; no knowledge of AO; no writes to `opencode.db`; no other
agent formats.

Files it must NOT modify: `backend/internal/{api,discovery,history,storage}/`,
`backend/internal/context/`, `backend/internal/exporters/ao/`,
`backend/cmd/threadline/`, `backend/go.mod`/`go.sum`, `frontend/`, `schemas/`,
`docs/`, `examples/`, `README.md`.
