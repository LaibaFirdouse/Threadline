# Worker Contract — Integration

> Authoritative for the **integration** worker. This worker runs LAST. Read
> `docs/architecture.md` first.

## Objective

Merge all worker branches into `main`, resolve conflicts, perform the final
wiring, and verify the whole MVP end-to-end against the **real** OpenCode
database and the demo repository. Complete the run instructions in `README.md`.

## Responsibility

- Merge each worker PR into `main` in the order below, resolving conflicts so
  the frozen contracts (`schemas/*.ts`, API, Go interfaces) remain unchanged.
- Final wiring in `backend/cmd/threadline/main.go`: replace backend stubs with
  the real `opencode.New(...)`, `context` extractor/provider, and `ao` exporter.
- End-to-end verification (see below).
- Complete the "Build / Run / Test" section of `README.md`.

## Expected worker PRs (merge order)

1. **Worker 1 (this work): Architecture/Contracts** — `docs/architecture.md`,
   `schemas/*.ts`, `docs/workers/*.md`, repo structure, `examples/`, `README.md`.
2. **Worker 2: Backend** — `backend/go.mod`, `backend/cmd/threadline/main.go`,
   `backend/internal/{api,discovery,history,storage}`.
3. **Worker 3: OpenCode adapter** — `backend/internal/sources/opencode`.
4. **Worker 4: Context engine** — `backend/internal/context`.
5. **Worker 5: AO exporter** — `backend/internal/exporters/ao`.
6. **Worker 6: Frontend** — `frontend/`.

Merge order: 1 -> 2 -> 3 -> 4 -> 5 -> 6, resolving conflicts at each step.
Do not merge downstream PRs ahead of the interfaces they depend on.

## Dependencies

- All worker contracts: `docs/workers/{backend,frontend,opencode-adapter,context-engine,ao-exporter}.md`
- `docs/architecture.md` §8 (verified format) and §8.7 (reference data)

## Inputs

- All merged worker branches.
- The real OpenCode database: `/home/laiba/.local/share/opencode/opencode.db`.
- Demo repository: `/home/laiba/Desktop/laiba/threadline-source-demo`.

## Outputs

- `main` with all worker PRs merged and compiling.
- `README.md` with complete run instructions.
- A verification report: build/test commands, end-to-end results, known gaps.

## Acceptance criteria (end-to-end verification)

1. `cd backend && go build ./... && go vet ./... && go test ./...` pass.
2. Frontend builds (`npm run build` in `frontend/`) and launches in Electron.
3. Backend starts on `127.0.0.1:8787`.
4. End-to-end against the real DB:
   - `POST /api/projects/inspect` on the demo repo path returns git info.
   - `POST /api/projects/:id/discover-opencode` returns the two demo sessions
     with correct counts (31/130/7 and 129/611/11).
   - `POST /api/sessions/:id/analyze` produces a `DevelopmentContext` with all
     ten sections; every item has non-empty evidence.
   - `POST /api/sessions/:id/save` writes `.threadline/context.md` +
     `manifest.json` into the demo repo worktree.
   - `POST /api/sessions/:id/export/ao` returns a non-empty artifact.
5. The frozen contracts are unchanged: `schemas/*.ts` and the API/Go interface
   signatures match `docs/architecture.md` / `docs/workers/backend.md`.
6. No `opencode.db` write occurred; no `.threadline/` file contains raw history.

## Non-goals

- No new features beyond wiring the worker PRs.
- No contract changes (schemas/API/Go interfaces are frozen; report any
  required change to the orchestrator instead of changing them).
- No direct AO daemon integration, no cloud, no databases.

## Files this worker may modify

- `backend/cmd/threadline/main.go` (final wiring only)
- `README.md` (run instructions)
- Merge conflict resolutions across worker-owned files (only to reconcile
  against the frozen contracts)

Files it must NOT modify: `schemas/*.ts`, `docs/architecture.md` §5-§8
(frozen), `docs/workers/backend.md` frozen signatures.
