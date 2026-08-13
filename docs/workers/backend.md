# Worker Contract — Backend (Go)

> Authoritative for the **backend** worker. Also the single source of truth for
> the Go interface names and signatures that the OpenCode-adapter, context-engine,
> and AO-exporter workers implement. Read `docs/architecture.md` first.

## Objective

Stand up the Go backend skeleton: the module, the HTTP API surface (exact
routes), the canonical Go types that mirror `schemas/*.ts`, and the frozen Go
interfaces that the three "leaf" workers implement. Wire `main.go` with **stub
implementations** of those interfaces so the backend compiles and starts before
the leaf workers land.

## Responsibility

- Create `backend/go.mod` (module `threadline`) and pre-declare the only
  third-party dependency: `modernc.org/sqlite` (pure Go, cgo-free) — read-only
  source access for the adapter worker. **No other dependencies; no frameworks;
  no external database.**
- Create `backend/internal/history` (canonical `HistoryEvent` types).
- Create `backend/internal/discovery` (Repository/Session DTOs + the
  `OpenCodeSource` interface the adapter implements).
- Create `backend/internal/storage` (in-memory + local-file session store).
- Create `backend/internal/api` (the exact HTTP routes and JSON wire contract).
- Create `backend/cmd/threadline/main.go` wired with stub implementations of the
  leaf interfaces (see "main.go wiring" below).

## Owned files / directories

- `backend/go.mod`, `backend/go.sum`
- `backend/cmd/threadline/main.go`
- `backend/internal/api/`
- `backend/internal/discovery/`
- `backend/internal/history/`
- `backend/internal/storage/`

## Dependencies

- `docs/architecture.md` (pipeline, API, data contracts, verified OpenCode format)
- `schemas/history.ts`, `schemas/context.ts` (JSON field names must match)
- Leaf workers' packages arrive later; code against the frozen signatures below,
  not against those packages' internals.

## Inputs

- The frozen contracts in this file and in `docs/architecture.md`.
- Local repository paths and OpenCode sessions (discovered via the adapter).

## Outputs

- A compilable `threadline` module.
- An HTTP server exposing **exactly** the routes in `docs/architecture.md` §5.
- The Go interface/type files listed below, byte-compatible in spirit with the
  frozen definitions.

---

## Frozen Go contracts

> These definitions are the interface contract. Leaf workers implement them
> **verbatim** (same names, same method signatures, same JSON tags). Do not
> rename, reorder, or add fields. If a signature proves impossible in practice,
> open an issue to the orchestrator — do not silently deviate.

### Module and dependency set

```sh
cd backend
go mod init threadline
go get modernc.org/sqlite@latest   # cgo-free pure-Go SQLite reader
```

`backend/go.mod` must contain only:

```
module threadline

go 1.26

require modernc.org/sqlite v<latest>
```

Import paths used across workers: `threadline/internal/history`,
`threadline/internal/discovery`, `threadline/internal/context`,
`threadline/internal/exporters/ao`.

### 1. `threadline/internal/history/event.go` (backend worker)

```go
package history

// HistorySource identifies the source system that produced an event.
// MVP supports OpenCode only.
type HistorySource string

const (
	SourceOpenCode HistorySource = "opencode"
	SourceUnknown  HistorySource = "unknown"
)

// Actor identifies who produced the event.
type Actor string

const (
	ActorUser   Actor = "user"
	ActorAgent  Actor = "agent"
	ActorTool   Actor = "tool"
	ActorSystem Actor = "system"
)

// EventType is the canonical event vocabulary. It is intentionally minimal;
// source-specific detail belongs in Metadata.
type EventType string

const (
	EventMessage    EventType = "message"
	EventReasoning  EventType = "reasoning"
	EventToolCall   EventType = "tool_call"
	EventFileChange EventType = "file_change"
	EventError      EventType = "error"
	EventSession    EventType = "session"
)

// HistoryEvent is the canonical, source-agnostic event.
// JSON field names are frozen and match schemas/history.ts.
type HistoryEvent struct {
	ID        string         `json:"id"`
	SessionID string         `json:"sessionId"`
	Timestamp string         `json:"timestamp"` // ISO-8601 with ms (UTC)
	Source    HistorySource  `json:"source"`
	Actor     Actor          `json:"actor"`
	Type      EventType      `json:"type"`
	Content   string         `json:"content,omitempty"`
	Metadata  map[string]any `json:"metadata,omitempty"`
}
```

### 2. `threadline/internal/discovery/source.go` (backend worker)

```go
package discovery

import "context"

// Repository is a local repository that can hold OpenCode history.
type Repository struct {
	ID          string   `json:"id"`                    // project.id from opencode.db
	Path        string   `json:"path"`                  // user-chosen local path
	Worktree    string   `json:"worktree"`              // project.worktree
	VCS         string   `json:"vcs"`                   // project.vcs ("git" | "")
	Directories []string `json:"directories,omitempty"` // project_directory.directory rows
}

// Session is a discovered OpenCode session candidate.
type Session struct {
	ID           string  `json:"id"`                      // session.id
	Title        string  `json:"title"`
	Directory    string  `json:"directory"`
	Path         string  `json:"path"`
	Agent        string  `json:"agent"`
	Model        string  `json:"model"`                   // raw model JSON string (session.model)
	Version      string  `json:"version"`
	TimeCreated  int64   `json:"timeCreated"`             // ms epoch
	TimeUpdated  int64   `json:"timeUpdated"`             // ms epoch
	TimeArchived *int64  `json:"timeArchived,omitempty"`  // ms epoch
	MessageCount int     `json:"messageCount"`
	PartCount    int     `json:"partCount"`
	TodoCount    int     `json:"todoCount"`
}

// OpenCodeSource is implemented by backend/internal/sources/opencode.
//
// The adapter is source-specific. It must never extract context, generate
// summaries, modify repository files, or know about AO. It outputs canonical
// history events only.
type OpenCodeSource interface {
	// Inspect returns repositories that hold OpenCode history reachable from path.
	Inspect(ctx context.Context, path string) ([]Repository, error)
	// Discover returns candidate sessions belonging to repo.
	Discover(ctx context.Context, repo Repository) ([]Session, error)
	// ReadSession returns the canonical history events for one session.
	ReadSession(ctx context.Context, sessionID string) ([]history.HistoryEvent, error)
}
```

### 3. `threadline/internal/context/model.go` (context-engine worker)

```go
package context

import "context"

type Confidence string

const (
	ConfidenceHigh   Confidence = "high"
	ConfidenceMedium Confidence = "medium"
	ConfidenceLow    Confidence = "low"
)

type Status string

const (
	StatusActive    Status = "active"
	StatusResolved  Status = "resolved"
	StatusUncertain Status = "uncertain"
)

// ItemKind distinguishes how a context item was produced.
type ItemKind string

const (
	KindObserved ItemKind = "observed" // directly evidenced fact
	KindDerived  ItemKind = "derived"  // synthesized from multiple evidence
	KindInferred ItemKind = "inferred" // uncertain inference
)

type EvidenceRef struct {
	EventID     string `json:"eventId"`
	Description string `json:"description,omitempty"`
}

type ContextItem struct {
	ID         string        `json:"id"`
	Summary    string        `json:"summary"`
	Confidence Confidence    `json:"confidence"`
	Evidence   []EvidenceRef `json:"evidence"` // mandatory, non-empty
	Status     Status        `json:"status"`
	Kind       ItemKind      `json:"kind"`
}

// DevelopmentContext mirrors .threadline/context.md sections exactly
// (docs/architecture.md §6.5), in this order.
type DevelopmentContext struct {
	Intent              []ContextItem `json:"intent"`
	Decisions           []ContextItem `json:"decisions"`
	Discoveries         []ContextItem `json:"discoveries"`
	Constraints         []ContextItem `json:"constraints"`
	BugHistory          []ContextItem `json:"bugHistory"`
	Relationships       []ContextItem `json:"relationships"`
	CurrentState        []ContextItem `json:"currentState"`
	UnfinishedWork      []ContextItem `json:"unfinishedWork"`
	UnresolvedQuestions []ContextItem `json:"unresolvedQuestions"`
	NextSteps           []ContextItem `json:"nextSteps"`
}

// Extractor consumes ONLY canonical history events and produces a
// DevelopmentContext. Implemented by the context-engine worker.
type Extractor interface {
	Analyze(ctx context.Context, sessionID string, events []history.HistoryEvent) (*DevelopmentContext, error)
}
```

### 4. `threadline/internal/context/provider.go` (context-engine worker)

```go
package context

import "errors"

// ErrUnavailable signals that an AI provider cannot serve a request; callers
// must fall back to heuristic extraction rather than fail the analysis.
var ErrUnavailable = errors.New("provider unavailable")

// Provider is the AI provider abstraction owned by the backend.
// The frontend must never call LLM providers directly; every AI call goes
// through a Provider implementation injected into the extractor.
type Provider interface {
	// Summarize asks the provider to produce a summary snippet.
	// Implementations may return ErrUnavailable to fall back to heuristics.
	Summarize(req SummarizeRequest) (SummarizeResponse, error)
}

type SummarizeRequest struct {
	SessionID string
	Prompt    string
	Context   string // evidence-derived material
}

type SummarizeResponse struct {
	Summary string
}
```

### 5. `threadline/internal/exporters/ao/exporter.go` (ao-exporter worker)

```go
package ao

import "context"

// Format selects the AO-ready artifact rendering.
type Format string

const (
	FormatClipboard Format = "clipboard" // content ready to copy
	FormatMarkdown  Format = "markdown"  // Markdown continuation artifact
	FormatJSON      Format = "json"      // DevelopmentContext JSON
)

// Exporter consumes ONLY DevelopmentContext and renders an AO-ready artifact.
// It must never access raw history or AO internals.
type Exporter interface {
	// Export renders the artifact. The returned string is the exact content to
	// copy to the clipboard or save to a file.
	Export(ctx context.Context, dc *context.DevelopmentContext, format Format) (string, error)
}
```

### 6. `threadline/internal/storage/store.go` (backend worker)

```go
package storage

import "context"

// Session is a Threadline analysis session.
type Session struct {
	ID              string                  `json:"id"`
	Project         discovery.Repository    `json:"project"`
	SourceSessionIDs []string               `json:"sourceSessionIds"`
	Status          string                  `json:"status"` // pending|discovering|reading|normalizing|extracting|validating|preparing|ready|failed
	Progress        string                  `json:"progress,omitempty"`
	Context         *context.DevelopmentContext `json:"context,omitempty"`
	Error           string                  `json:"error,omitempty"`
	CreatedAt       string                  `json:"createdAt"`
	UpdatedAt       string                  `json:"updatedAt"`
}

// Store is the in-memory + local-file session store. No external database.
// Backend-internal; other workers do not depend on it.
type Store interface {
	Create(ctx context.Context, s *Session) error
	Get(ctx context.Context, id string) (*Session, error)
	Update(ctx context.Context, s *Session) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context) ([]*Session, error)
}
```

---

## HTTP API contract (frozen)

Base URL default: `http://127.0.0.1:8787`, overridable via `THREADLINE_ADDR`.
All routes under `/api`. Content-Type `application/json`. Errors:

```json
{ "error": { "code": "not_found|bad_request|conflict|internal", "message": "..." } }
```

CORS: allow origins `http://localhost:*` and `http://127.0.0.1:*` (Electron
renderer / Vite dev server).

### POST `/api/projects/inspect`

Request: `{ "path": "/absolute/path" }`

Response 200:
```json
{
  "repository": { "id": "...", "path": "...", "worktree": "...", "vcs": "git", "directories": [...] },
  "git": { "branch": "main", "head": "<sha>" }
}
```
Errors: `400` invalid/not-a-repository path; `500` failure reading git info.

### POST `/api/projects/:id/discover-opencode`

Mode A — list candidates: request `{}`.

Response 200:
```json
{ "candidates": [ /* discovery.Session[] */ ] }
```

Mode B — confirm selection and create the Threadline session: request
`{ "sessionIds": ["ses_..."] }` (non-empty; this is the **explicit user
confirmation** step required by the adapter contract).

Response 200:
```json
{
  "session": {
    "id": "<threadline session id = first/primary opencode session id>",
    "project": { /* discovery.Repository */ },
    "sourceSessionIds": ["ses_..."],
    "status": "pending",
    "createdAt": "...", "updatedAt": "..."
  }
}
```
Errors: `404` unknown project; `400` empty `sessionIds` or unknown session ids.

### POST `/api/sessions/:id/analyze`

Request: `{}`. Runs: read source session(s) -> normalize to events -> extract
context -> validate evidence -> prepare portable context. Synchronous for MVP;
the session's `status`/`progress` are updated through the stages below so the
frontend can poll `GET /api/sessions/:id`.

Stages (exact order): `discovering` -> `reading` -> `normalizing` ->
`extracting` -> `validating` -> `preparing` -> `ready` (or `failed`).

Response 200: `{ "sessionId": "...", "status": "ready|failed", "context": {...}|null, "error": "..."? }`
Errors: `404` unknown session; `409` analysis already running.

### GET `/api/sessions/:id`

Response 200: `storage.Session` JSON (status, progress, context).
Errors: `404` unknown session.

### PUT `/api/sessions/:id/context`

Request: `{ "context": { /* DevelopmentContext, full 10 sections */ } }`
Replaces the session context. Validation: known sections only; every item has
non-empty `evidence`; valid `confidence`, `status`, `kind` enums.

Response 200: `{ "sessionId": "...", "context": { /* DevelopmentContext */ } }`
Errors: `400` invalid context; `404` unknown session.

### POST `/api/sessions/:id/save`

Request: `{}`. Writes into the repository worktree root:
`.threadline/context.md` + `.threadline/manifest.json` (no raw OpenCode history).

Response 200:
```json
{
  "sessionId": "...",
  "written": [".threadline/context.md", ".threadline/manifest.json"],
  "manifest": { /* ContextManifest */ }
}
```
Errors: `409` session not ready; `500` write failure.

### POST `/api/sessions/:id/export/ao`

Request: `{ "format": "clipboard|markdown|json" }`

Response 200:
```json
{ "sessionId": "...", "format": "markdown", "artifact": "<content>" }
```
The backend always returns content; clipboard handling is a frontend concern.
Errors: `400` bad format; `404` unknown session; `409` not ready.

---

## main.go wiring

`backend/cmd/threadline/main.go` must:

1. Construct a `storage.Store` (in-memory + JSON files under a local data dir).
2. Construct the OpenCode source: `opencode.New(dbPath)` — where the constructor
   is **documented** in `docs/workers/opencode-adapter.md` and returns
   `discovery.OpenCodeSource`. Until that package exists, use a local stub type
   satisfying the interface; the integration worker swaps the real constructor.
3. Construct `context.Extractor` and `context.Provider` (stubs for now).
4. Construct `ao.Exporter` (stub for now).
5. Build `api.Server` from these, serve `Routes()` on `THREADLINE_ADDR`
   (default `127.0.0.1:8787`).

Acceptance criteria:

- `cd backend && go build ./...` succeeds (stubs satisfy the interfaces).
- `go vet ./...` is clean.
- The server starts and serves the exact route table (returns documented error
  JSON for unimplemented handlers; stub responses for inspect/discover).
- `go.mod` contains only the standard library + `modernc.org/sqlite`.

Non-goals (backend worker): no feature logic for context extraction, adapter
parsing, or AO rendering (leaf workers); no frameworks; no database engines; no
changes to `schemas/`, `docs/architecture.md`, `docs/workers/*.md` (except this
file is owned here), `frontend/`, `examples/`, `README.md`.

Files it must NOT modify: `backend/internal/sources/opencode/`,
`backend/internal/context/`, `backend/internal/exporters/ao/`, `frontend/`,
`schemas/`, `examples/`, `README.md` (README run instructions are completed by
the integration worker).
