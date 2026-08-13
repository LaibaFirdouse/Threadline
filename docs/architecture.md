# Threadline Architecture

**Status: authoritative contract document for the Threadline MVP.**
This document is the single source of truth for the pipeline, the HTTP API, the
data contracts, and the OpenCode v2 on-disk format. All workers must read this
document before acting. Contracts freeze after Worker 1 (Architecture/Contracts);
downstream workers may not change the schemas or the API without an explicit
decision from the orchestrator.

## 1. Product

Threadline is a local-first desktop tool that reads an AI coding agent's session
history (**OpenCode only for MVP**), normalizes it into canonical events,
extracts portable development context, writes `.threadline/context.md` +
`manifest.json` into the user's repository, and exports an AO-ready continuation
artifact.

Raw agent/development history is **evidence**, not the final product. Threadline
does NOT import or replay raw chat history as the final product; it extracts
durable development context from that history.

## 2. Core Pipeline

```
Local repository
  -> OpenCode discovery
  -> OpenCode adapter
  -> canonical HistoryEvent[]
  -> context extraction
  -> evidence validation
  -> DevelopmentContext
  -> .threadline/context.md + manifest.json
  -> AO-ready export
```

## 3. Technology

| Layer | Choice |
|---|---|
| Desktop shell | Electron |
| UI | React + TypeScript + Vite + Tailwind + Lucide |
| Backend | Go, `net/http`, JSON over local HTTP |
| Storage | In-memory state + local files. **No external database.** |

- SQLite appears only as **read-only source data** (the OpenCode history
  database, `opencode.db`), consumed by the OpenCode adapter. Threadline never
  writes to an SQLite database.
- AI/LLM access is exposed **behind a provider abstraction owned by the
  backend**. The frontend must **never call LLM providers directly**.

## 4. Architecture Boundaries

### 4.1 Frontend (`frontend/`)

Owns the desktop shell and the three screens (Import, Analysis, Context).
Communicates with the Go backend **only** through the HTTP API in §5. Never calls
LLM providers directly. Never reads `opencode.db` directly; all OpenCode access
goes through the backend API.

### 4.2 Go Backend (`backend/`)

Owns local filesystem access, project inspection, OpenCode discovery
orchestration, session state (in-memory + local files), the HTTP API, context
extraction orchestration, evidence validation, AO export, and the AI provider
abstraction.

### 4.3 OpenCode adapter (`backend/internal/sources/opencode`)

**Source-specific.** The only component allowed to know the OpenCode v2 on-disk
format. Reads `opencode.db` **read-only** and produces canonical
`HistoryEvent[]`. The adapter must **never**:

- extract context,
- generate summaries,
- modify repository files,
- know about AO.

### 4.4 Normalization boundary

Everything **after** the adapter is **source-agnostic**. The context engine and
the AO exporter consume only the canonical contracts (`HistoryEvent[]`,
`DevelopmentContext`). No code outside `backend/internal/sources/opencode` may
depend on the OpenCode format.

### 4.5 Context engine (`backend/internal/context`)

Consumes **only** `HistoryEvent[]`. Performs extraction, evidence validation,
and provider abstraction. Must never access OpenCode internals or raw history
beyond the canonical events it is given.

### 4.6 AO exporter (`backend/internal/exporters/ao`)

Consumes **only** `DevelopmentContext`. Renders the AO-ready artifact. Must
never access raw history or AO internals.

## 5. HTTP API (exact, frozen — no extras)

Base URL: `http://127.0.0.1:8787` (default; overridable via
`THREADLINE_ADDR`).

| Method | Path | Purpose |
|---|---|---|
| POST | `/api/projects/inspect` | Inspect a local repository path (git info + OpenCode association). |
| POST | `/api/projects/:id/discover-opencode` | Discover OpenCode sessions for a project; confirm selection. |
| POST | `/api/sessions/:id/analyze` | Read source session(s), normalize, extract context, validate evidence. |
| GET | `/api/sessions/:id` | Return session state, progress, and extracted context. |
| PUT | `/api/sessions/:id/context` | Replace the session's editable context (10 sections). |
| POST | `/api/sessions/:id/save` | Write `.threadline/context.md` + `manifest.json` into the repo. |
| POST | `/api/sessions/:id/export/ao` | Generate an AO-ready continuation artifact. |

No other endpoints exist. Request/response JSON shapes, status codes, and the
session state machine are defined in `docs/workers/backend.md` (the backend
contract) and are part of the freeze.

## 6. Data Contracts

### 6.1 `HistoryEvent` (canonical, source-agnostic)

TypeScript: `schemas/history.ts` — Go: `backend/internal/history` (mirror).

| Field | Type | Notes |
|---|---|---|
| `id` | string | Canonical event id (source row id). |
| `sessionId` | string | Canonical session id (source session id for MVP). |
| `timestamp` | string | ISO-8601 with milliseconds, UTC. |
| `source` | `"opencode"` \| `"unknown"` | Source system. |
| `actor` | `"user"` \| `"agent"` \| `"tool"` \| `"system"` | Who produced the event. |
| `type` | see 6.2 | Canonical event type. |
| `content` | string \| undefined | Primary payload (text/output/error). |
| `metadata` | object \| undefined | Structured, source-specific detail. |

### 6.2 Canonical event vocabulary (minimal, frozen)

Six event types. Every verified OpenCode v2 message/part type maps onto one of
them (see §8.5). No other types exist.

| `HistoryEventType` | Meaning |
|---|---|
| `message` | Spoken/written content by user or agent. |
| `reasoning` | Agent reasoning (hidden thinking). |
| `tool_call` | A tool invocation with its execution state. |
| `file_change` | A patch applied to repository files. |
| `error` | A failed tool execution or reported error. |
| `session` | Session lifecycle markers (step start/finish, compaction). |

### 6.3 `DevelopmentContext` and `ContextItem`

TypeScript: `schemas/context.ts` — Go: `backend/internal/context` (mirror).

Every context item has:

| Field | Type | Notes |
|---|---|---|
| `id` | string | Item id. |
| `summary` | string | Human-readable statement. |
| `confidence` | `"high"` \| `"medium"` \| `"low"` | Model confidence. |
| `evidence` | `EvidenceRef[]` | **Mandatory** references to canonical `HistoryEvent.id`s. Empty list is invalid. |
| `status` | `"active"` \| `"resolved"` \| `"uncertain"` | Lifecycle status. |
| `kind` | `"observed"` \| `"derived"` \| `"inferred"` | How the item was produced (see 6.4). |

`DevelopmentContext` groups items into exactly ten sections (see 6.5).

### 6.4 Context model rules

- The system must **distinguish observed facts vs derived insights vs uncertain
  inferences**:
  - `observed` — directly evidenced fact (e.g., "file X was created with API Y").
  - `derived` — synthesized from multiple evidence references.
  - `inferred` — uncertain inference; must carry the lowest confidence.
- **Evidence is mandatory**: every item references at least one canonical event.
  No reference ⇒ no item.
- **A statement later contradicted must not survive as current context.**
  Contradicted items are marked `resolved` (or removed) and are not presented as
  current state.
- **No fabricated intent**: the context engine must not claim project intent
  that is not supported by evidence. Absent evidence, intent items are marked
  `inferred` with low confidence, or omitted.

### 6.5 `.threadline/context.md` sections (exact)

The rendered `context.md` contains exactly these ten headings, in this order:

1. `## Project Intent`
2. `## Important Decisions`
3. `## Discoveries`
4. `## Constraints`
5. `## Bug History`
6. `## Important Relationships`
7. `## Current State`
8. `## Unfinished Work`
9. `## Unresolved Questions`
10. `## Next Steps`

Each item is rendered with its summary, confidence, kind, status, and evidence
references. See `examples/.threadline/context.md`.

### 6.6 `.threadline/manifest.json` fields (exact)

| Field | Meaning |
|---|---|
| `threadline.schemaVersion` | Threadline schema version (`1` for MVP). |
| `source.type` | `"opencode"` (source type). |
| `sourceSessionIds` | Source session identifiers analyzed. |
| `repository` | Repository identity: `path`, `worktree`, `vcs`, `head`. |
| `generatedAt` | Generation timestamp (ISO-8601). |
| `contextVersion` | Context version (incremented on each save). |

**No raw OpenCode history is stored inside `.threadline/`.** The directory
contains exactly `context.md` and `manifest.json`.

## 7. Repository Structure

```
frontend/electron/{main.ts,preload.ts}
frontend/src/pages/{ImportPage,AnalyzePage,ContextPage}.tsx
frontend/src/components/{import,analysis,context,common}/
frontend/src/api/client.ts
frontend/src/types/
frontend/src/App.tsx
frontend/src/main.tsx
backend/cmd/threadline/main.go
backend/internal/{api,discovery,sources/opencode,history,context,exporters/ao,storage}/
schemas/{history.ts,context.ts}
docs/architecture.md
docs/workers/*.md
examples/
README.md
```

Worker ownership, responsibilities, and acceptance criteria:
`docs/workers/{frontend,backend,opencode-adapter,context-engine,ao-exporter,integration}.md`.

## 8. OpenCode v2 On-Disk Format (verified)

**This section is the single source of truth for the adapter worker.**
Every fact below was verified against the real database on this machine at
`/home/laiba/.local/share/opencode/opencode.db` (inspected with the Python
`sqlite3` module; the `sqlite3` CLI is not installed).

### 8.1 Database and tables

SQLite database. Key tables (all timestamps are **millisecond Unix epochs**):

| Table | Columns (verified via `PRAGMA table_info`) | Notes |
|---|---|---|
| `project` | `id, worktree, vcs, name, icon_url, icon_url_override, icon_color, time_created, time_updated, time_initialized, sandboxes(JSON), commands(JSON)` | `vcs` is `"git"` for git repos, `null` otherwise; `sandboxes` is a JSON array of worktree paths. |
| `project_directory` | `project_id, directory, type, strategy, time_created` | Includes rows with `strategy = 'git_worktree'` for AO worktrees. |
| `session` | `id, project_id, workspace_id, parent_id, slug, directory, path, title, version, share_url, summary_additions, summary_deletions, summary_files, summary_diffs(JSON), metadata(JSON), cost, tokens_*, revert, permission, agent, model(JSON string), time_created, time_updated, time_compacting, time_archived` | `model` is a **JSON string** (e.g. `{"id":"big-pickle","providerID":"opencode"}`). |
| `message` | `id, session_id, time_created, time_updated, data(JSON)` | `data` is JSON (see 8.2). |
| `part` | `id, message_id, session_id, time_created, time_updated, data(JSON)` | `data` is JSON with a `type` discriminator (see 8.3). |
| `todo` | `session_id, content, status, priority, position, time_created, time_updated` | Statuses observed: `completed`; priorities observed: `high`/`medium`. |

**`session_message` and `session_input` are EMPTY on this machine (0 rows). Do
not design around them.**

Other tables present (`account`, `event`, `event_sequence`, `migration`,
`permission`, `session_context_epoch`, `session_share`, `workspace`, ...) are
**not** part of the MVP contract and must be ignored by the adapter.

### 8.2 `message.data` JSON

- User messages:
  ```json
  {
    "role": "user",
    "time": { "created": 1786608001759 },
    "agent": "build",
    "model": { "providerID": "opencode", "modelID": "big-pickle" },
    "summary": { "diffs": [] }
  }
  ```
- Assistant messages:
  ```json
  {
    "parentID": "msg_...",
    "role": "assistant",
    "mode": "build",
    "agent": "build",
    "path": { "cwd": "/home/laiba", "root": "/" },
    "cost": 0,
    "tokens": {
      "total": 8241, "input": 8231, "output": 10, "reasoning": 0,
      "cache": { "write": 0, "read": 0 }
    },
    "modelID": "big-pickle",
    "providerID": "opencode",
    "time": { "created": 1786608002098, "completed": 1786608012772 },
    "finish": "stop"
  }
  ```
- `finish` values observed: `"stop"`, `"tool-calls"` (and absent in a few rows).
- `mode` values observed: `"build"`, `"plan"`, and the agent name for AO sessions.

### 8.3 `part.data` JSON — `type` discriminator (verified types)

| `type` | Verified payload |
|---|---|
| `text` | `{"type":"text","text":"hi"}` |
| `reasoning` | `{"type":"reasoning","text":"...","time":{"start":...,"end":...}}` |
| `tool` | `{"type":"tool","tool":"bash","callID":"call_...","state":{...}}` (see 8.4) |
| `step-start` | `{"type":"step-start"}` — may include `"snapshot": "<hash>"` |
| `step-finish` | `{"type":"step-finish","reason":"stop","tokens":{...},"cost":0}` |
| `patch` | `{"type":"patch","hash":"<sha1>","files":["/abs/path/file.ts"]}` |
| `compaction` | `{"type":"compaction","auto":true,"overflow":false}` |

Observed distribution on this machine: `tool` 498, `step-start` 368,
`step-finish` 365, `reasoning` 234, `text` 220, `patch` 100, `compaction` 1.

### 8.4 `tool` part `state`

```json
{
  "status": "completed",
  "input": { "command": "ls -la" },
  "output": "..."
}
```

- `status` values observed: `completed` (496), `error` (2), `running` (1),
  `pending` (1).
- On `error`, the payload additionally contains `"error": "<message>"` and may
  include `"metadata"` (e.g., permission diagnostics).
- On success, `input` may include `"metadata"` (e.g., `diagnostics`,
  `filepath`).
- Tool inputs observed (fields vary by tool):
  - `bash` → `{"command": "..."}`
  - `read` → `{"filePath": "..."}`
  - `write` → `{"filePath": "...", "content": "..."}`
  - `edit` → file-path-based edits
  - `todowrite` → `{"todos": [...]}`
  - `grep`/`glob`/`question`/`skill` → tool-specific input objects

### 8.5 Adapter mapping table (source → canonical)

One canonical `HistoryEvent` per source row (per part, plus fallback per empty
user message). `timestamp` = `time_created` converted to ISO-8601 with ms.
`sessionId` = `part.session_id` (or `message.session_id`).

| Source row | `type` | `actor` | `content` | `metadata` |
|---|---|---|---|---|
| `message` (role=user) **with no text parts** | `message` | `user` | `""` | `{"kind":"user_message","summary":{...}}` |
| `part` type=`text` | `message` | `user` if parent message role=user, else `agent` | the text | `{}` |
| `part` type=`reasoning` | `reasoning` | `agent` | the text | `{"startMs":...,"endMs":...}` |
| `part` type=`tool`, status ∈ {completed, running, pending} | `tool_call` | `tool` | `state.output` (string; `""` if absent) | `{"tool":...,"callID":...,"state":{status,input,output}}` |
| `part` type=`tool`, status=`error` | `error` | `tool` | `state.error` (or `"tool failed: <tool>"`) | `{"tool":...,"callID":...,"input":...}` |
| `part` type=`patch` | `file_change` | `agent` | `""` | `{"hash":...,"files":[...]}` |
| `part` type=`step-start` | `session` | `system` | `""` | `{"kind":"step-start","snapshot":...}` |
| `part` type=`step-finish` | `session` | `system` | `""` | `{"kind":"step-finish","reason":...,"tokens":{...},"cost":...}` |
| `part` type=`compaction` | `session` | `system` | `""` | `{"kind":"compaction","auto":...,"overflow":...}` |

Rules:

- `id` = `part.id` for part-derived events; `message.id` for the user-message
  fallback event.
- Assistant `message` rows emit no event (their content is entirely in parts).
- A `tool` part emits exactly one event (`tool_call`, or `error` when the state
  is `error`).
- **Unrecognized/unknown part types are logged and skipped** — never fabricated
  into events. The adapter reports skipped rows (parse report) to the caller.

### 8.6 Session ↔ repository association

- `session.directory` — the working directory of the session.
- `project.worktree` — the repository root the project was created in.
- `project_directory` rows — directories associated with a project, including
  `git_worktree` rows for AO worktrees.
- A repository at path `P` is associated with sessions whose
  `project.worktree` is `P` (or `P` is a member of the project's directories).

### 8.7 Reference data on this machine (for verification)

- Live database: `/home/laiba/.local/share/opencode/opencode.db`
- Demo repository with real sessions:
  `/home/laiba/Desktop/laiba/threadline-source-demo`
  - "TaskFlow project architecture proposal": 31 msgs / 130 parts / 7 todos
  - "Dashboard shell for Vite React project": 129 msgs / 611 parts / 11 todos
- Tools observed across sessions: `bash` (233), `write` (127), `read` (61),
  `edit` (35), `todowrite` (30), `grep` (8), `glob` (2), `question` (2),
  `skill` (2).

## 9. Non-goals (MVP)

- No other agent adapters (OpenCode only).
- No background monitoring.
- No direct AO daemon/API integration.
- No AO UI modifications.
- No cloud sync or accounts.
- No external databases (SQLite is read-only source data only).
- No vector database / RAG.

## 10. Decisions Frozen by Worker 1

- Threadline analysis session id = OpenCode source session id for the MVP
  (single-source). A "project analysis" is the set of per-session analyses the
  user selects; the frontend calls `analyze` per selected session and the
  manifest records all `sourceSessionIds`.
- Event vocabulary is exactly the six types in §6.2.
- `ContextItem.kind` distinguishes observed/derived/inferred (§6.4).
- Backend Go module name: `threadline`; JSON field names mirror
  `schemas/*.ts` (§6.1, §6.3).
- Default backend address: `127.0.0.1:8787`.
- `.threadline/` contains exactly `context.md` and `manifest.json`.
