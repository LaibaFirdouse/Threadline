# Worker Contract — Frontend (Electron + React)

> Authoritative for the **frontend** worker. Read `docs/architecture.md` first.

## Objective

Build the Electron + React + TypeScript + Vite + Tailwind + Lucide desktop
frontend: three screens (Import, Analysis, Context) that drive the frozen
backend API. Structure only exists today (stubs); this worker implements the
real screens and API client.

## Responsibility

- Implement the desktop shell (`frontend/electron/`): main process and preload.
- Implement the three screens exactly as specified in "Screens" below.
- Implement `frontend/src/api/client.ts` against the frozen API in
  `docs/workers/backend.md` (base URL `http://127.0.0.1:8787`).
- Add the toolchain files the stubs imply (`package.json`, `vite.config.*`,
  `tailwind.*`, `tsconfig.*`, etc.) inside `frontend/`.
- **Never call LLM providers directly.** All AI-assisted behavior happens in the
  backend; the frontend only displays results.

## Owned files / directories

- `frontend/` (entire directory tree: `electron/`, `src/`, toolchain files).

## Dependencies

- `docs/architecture.md` (§3 tech, §5 API, §6.3-6.6 context contracts)
- `docs/workers/backend.md` (exact request/response JSON shapes, CORS, errors)
- `schemas/history.ts`, `schemas/context.ts` (TypeScript types to reuse)

## Inputs

- Backend HTTP responses (projects, sessions, analysis progress, context,
  save/export results).
- User interactions (repo path selection, session selection, context edits).

## Outputs

- A runnable Electron app whose renderer talks to the backend over HTTP.
- `frontend/src/types/` mirrors/imports the frozen schemas.

## Screens (exact)

### 1. Import

- Repository select (pick a local path -> `POST /api/projects/inspect`).
- Git info display (branch/head from the inspect response).
- OpenCode session list/selector (`POST /api/projects/:id/discover-opencode`,
  mode A; then mode B with `{ "sessionIds": [...] }` for the confirmed
  selection).
- Action button: **"Analyze Project History"** -> `POST /api/sessions/:id/analyze`
  for each selected session, then navigate to Analysis.

### 2. Analysis

- Progress UI with these stages, in this order:
  **Discovering project / Reading OpenCode sessions / Normalizing /
  Extracting context / Validating evidence / Preparing portable context**.
- Stages map to the backend session `status`/`progress`
  (`discovering|reading|normalizing|extracting|validating|preparing|ready|failed`)
  polled via `GET /api/sessions/:id`.
- On `ready`, navigate to Context.

### 3. Context

- Ten editable sections (exact headings, see `docs/architecture.md` §6.5).
- Each item shows: `summary`, `confidence` (high/medium/low), `evidence`
  (references), `status` (active/resolved/uncertain), `kind`.
- Actions:
  - **Save to Project** -> `POST /api/sessions/:id/save`
    (writes `.threadline/context.md` + `manifest.json`).
  - **Generate AO Context** -> `POST /api/sessions/:id/export/ao`
    (`format: "markdown" | "json" | "clipboard"`; clipboard handling is a
    frontend concern).
- Edits are persisted via `PUT /api/sessions/:id/context` (full 10-section
  body).

## Acceptance criteria

- Import -> Analysis -> Context flow works end-to-end against a running backend.
- The exact staged progress text is shown during analysis.
- Context items render confidence, evidence, and status; sections are editable.
- Save/export actions call the correct endpoints and show results/errors.
- No LLM provider SDK or API key appears anywhere in `frontend/`.
- `npm run build` (or equivalent) succeeds.

Non-goals: no backend logic; no direct `opencode.db` reads; no direct LLM calls;
no changes to `.threadline/` files (the backend writes them); no AO integration.

Files it must NOT modify: `backend/`, `schemas/`, `docs/` (all of it),
`examples/`, `README.md`.
