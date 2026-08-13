# Worker Contract — AO Exporter

> Authoritative for the **ao-exporter** worker. Read `docs/architecture.md`
> first — §6.3-6.6 (context contracts) and §2 (pipeline) are load-bearing.

## Objective

Implement `backend/internal/exporters/ao`: consume **only**
`DevelopmentContext` and render an AO-ready continuation artifact in three
formats — clipboard-ready content, Markdown, and JSON.

## Responsibility

- Create the frozen exporter contract (`exporter.go`) **verbatim** from
  `docs/workers/backend.md` §5.
- Implement `ao.Exporter.Export(ctx, dc *context.DevelopmentContext, format ao.Format) (string, error)`
  for `FormatClipboard`, `FormatMarkdown`, `FormatJSON`.
- Markdown artifact: uses the exact ten section headings
  (`docs/architecture.md` §6.5) and renders each item's summary, confidence,
  kind, status, and evidence references. Must be directly usable as a
  continuation prompt/context artifact for an agent session.
- JSON artifact: `DevelopmentContext` serialized to JSON (field names per the
  frozen tags).
- Clipboard artifact: the same content as Markdown (frontend performs the
  actual clipboard write).
- The exporter has **no access to raw history and no AO internals** — it
  receives only the validated `DevelopmentContext`.

## Owned files / directories

- `backend/internal/exporters/ao/` (e.g., `exporter.go`, `exporter_test.go`)

## Dependencies

- `threadline/internal/context` (model types; context-engine worker)
- `docs/architecture.md` §6.5-6.6
- `docs/workers/backend.md` §5 (frozen signatures)

## Inputs

- `*context.DevelopmentContext` (validated, ten sections)
- `ao.Format`

## Outputs

- The artifact string for the requested format (non-empty; error for unknown
  formats).

## Acceptance criteria

- `cd backend && go build ./...` and
  `go test ./internal/exporters/ao/...` succeed.
- Export of a fixture `DevelopmentContext` in `markdown` contains exactly the
  ten section headings in order, with each item's summary, confidence, kind,
  status, and evidence.
- `json` output round-trips through the frozen `DevelopmentContext` JSON tags.
- No import of `internal/sources/opencode`, `internal/history` raw access, or
  any AO package; `go vet` clean.

Non-goals: no raw history access; no AO daemon/API/UI integration; no context
generation or editing (the exporter only renders); no writing to
`.threadline/` (that is the save endpoint's job).

Files it must NOT modify: `backend/internal/{api,discovery,history,storage}/`,
`backend/internal/sources/opencode/`, `backend/internal/context/`,
`backend/cmd/threadline/`, `backend/go.mod`/`go.sum`, `frontend/`, `schemas/`,
`docs/`, `examples/`, `README.md`.
