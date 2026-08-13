# Threadline

Local-first desktop tool that reads an AI coding agent's session history
(**OpenCode only for MVP**), normalizes it into canonical events, extracts
portable development context, writes `.threadline/context.md` +
`manifest.json` into your repository, and exports an AO-ready continuation
artifact.

> Bring your coding-agent history with you. Raw history is evidence; Threadline
> extracts the durable context.

## What it does

1. **Import** — pick a local repository; Threadline discovers OpenCode sessions
   associated with it.
2. **Analysis** — reads the sessions, normalizes them into canonical
   `HistoryEvent[]`, extracts a validated `DevelopmentContext` (ten sections).
3. **Context** — review/edit the ten editable sections (each item shows
   confidence, evidence, status); **Save to Project** writes
   `.threadline/context.md` + `manifest.json`; **Generate AO Context** exports
   an AO-ready continuation artifact.

## MVP scope

- OpenCode-only source adapter (read-only access to the OpenCode SQLite DB).
- Local-first: in-memory state + local files. No external database, no cloud,
  no accounts.
- AI stays behind a backend-owned provider abstraction; the frontend never
  calls LLM providers directly.
- Non-goals: other agent adapters, background monitoring, direct AO daemon
  integration, AO UI modifications, cloud sync, databases, vector/RAG.

## Repository structure

```
frontend/          Electron + React + TS + Vite + Tailwind + Lucide
backend/           Go (net/http) backend; source adapter, context engine, AO exporter
schemas/           Frozen canonical TypeScript contracts (history.ts, context.ts)
docs/architecture.md   Authoritative architecture + verified OpenCode v2 format
docs/workers/          Per-worker contracts (frontend, backend, adapters, integration)
examples/          Sample .threadline/context.md + manifest.json
```

## Build / Run / Test

> Run instructions are completed by the integration worker. The commands below
> reflect the frozen contracts.

Backend:

```sh
cd backend
go build ./...        # compile the module (threadline)
go vet ./...
go test ./...
go run ./cmd/threadline   # serves the API on http://127.0.0.1:8787
```

Frontend:

```sh
cd frontend
npm install
npm run dev           # Vite dev server / Electron shell (owned by frontend worker)
npm run build
```

Schemas (typecheck the frozen contracts):

```sh
npx -p typescript tsc --noEmit --strict schemas/*.ts
```

## Documentation

- `docs/architecture.md` — pipeline, API, data contracts, verified OpenCode v2
  on-disk format, non-goals.
- `docs/workers/*.md` — per-worker contracts (ownership, acceptance criteria,
  files each worker must not modify).
