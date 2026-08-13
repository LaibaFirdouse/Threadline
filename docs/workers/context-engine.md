# Worker Contract — Context Engine

> Authoritative for the **context-engine** worker. Read `docs/architecture.md`
> first — §6.3-6.6 (context contracts) and §8.5 (adapter mapping) are load-bearing.

## Objective

Implement `backend/internal/context`: consume **only** canonical
`HistoryEvent[]` and produce a validated `DevelopmentContext` (the ten-section
portable context), enforcing the context model rules — evidence is mandatory,
observed vs derived vs inferred is distinguished, contradictions are retired,
and intent is never fabricated.

## Responsibility

- Create the frozen context model types (`model.go`) and provider abstraction
  (`provider.go`) **verbatim** from `docs/workers/backend.md` §3-4.
- Implement `context.Extractor.Analyze(ctx, sessionID, events) (*DevelopmentContext, error)`.
- Extraction: read `HistoryEvent[]` (types: `message`, `reasoning`,
  `tool_call`, `file_change`, `error`, `session`) and populate the ten sections.
  Use `metadata` per the adapter contract (§8.5) — e.g., `tool_call` metadata
  `tool`/`callID`/`state`, `file_change` metadata `hash`/`files`, `error`
  metadata `tool`, `session` metadata `kind`.
- Evidence validation: every `ContextItem.evidence` is non-empty and references
  real `HistoryEvent.id`s from the analyzed stream. Drop or mark `uncertain`
  any item that fails validation.
- Provider abstraction: AI is optional. Implement a default
  `NoopProvider`/heuristic path; a real provider implementation returns
  `ErrUnavailable` when it cannot serve, and the engine must fall back to
  heuristics instead of failing the analysis. The frontend never calls
  providers directly.

## Owned files / directories

- `backend/internal/context/` (e.g., `model.go`, `extractor.go`, `provider.go`,
  `extractor_test.go`)

## Dependencies

- `threadline/internal/history` (canonical `HistoryEvent`; backend worker)
- `docs/architecture.md` §6.3-6.6, §8.5
- `docs/workers/backend.md` §3-4 (frozen signatures)

## Inputs

- `[]history.HistoryEvent` for one Threadline session (from the adapter via the
  API layer).
- Optional `context.Provider` (injected by `main.go`).

## Outputs

- `*context.DevelopmentContext` — the ten sections with `ContextItem`s
  (id, summary, confidence, evidence, status, kind).

## Context model rules (must hold)

- `observed` = directly evidenced fact; `derived` = synthesized from multiple
  references; `inferred` = uncertain inference (lowest confidence).
- Evidence is mandatory: an item with no evidence is invalid.
- **Contradiction handling**: when a later event contradicts an earlier item,
  the item is marked `resolved` (or removed) and must not survive as current
  context.
- **No fabricated intent**: intent claims must trace to evidence. Without
  evidence, mark intent items `inferred`/low confidence or omit them.

## Acceptance criteria

- `cd backend && go build ./...` and
  `go test ./internal/context/...` succeed.
- Feeding the adapter output for the demo session "TaskFlow project
  architecture proposal" produces a non-empty `DevelopmentContext` whose items
  all have non-empty evidence pointing at real event ids, with only valid enum
  values, and contradictions marked `resolved` (when fixture data contains a
  contradiction).
- No imports of anything OpenCode-specific or AO-specific; the package
  compiles against `history.HistoryEvent` only.
- Extraction never invents file paths, decisions, or intent not present in the
  events.

Non-goals: no OpenCode format knowledge; no repo file access; no AO knowledge;
no direct LLM SDK usage (provider abstraction only); no changes to the
canonical schemas (`schemas/*.ts` are frozen).

Files it must NOT modify: `backend/internal/{api,discovery,history,storage}/`,
`backend/internal/sources/opencode/`, `backend/internal/exporters/ao/`,
`backend/cmd/threadline/`, `backend/go.mod`/`go.sum`, `frontend/`, `schemas/`,
`docs/`, `examples/`, `README.md`.
