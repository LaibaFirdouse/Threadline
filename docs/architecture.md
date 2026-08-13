# Threadline Architecture

## Product

Threadline is a local-first desktop developer tool that extracts portable development context from AI coding-agent history so developers can move between coding agents without starting over.

### Product promise

> Bring your coding-agent history with you.

Threadline does NOT import or replay raw chat history as the final product.

Raw agent/development history is evidence.

Threadline extracts durable development context from that history.

---

## Core Pipeline

Agent History
→ Source Adapter
→ Canonical History Events
→ Context Extraction
→ Evidence Validation
→ Development Context
→ AO-ready Continuation Context

---

## Technology

### Desktop / Frontend

- Electron
- React
- TypeScript
- Vite

### Backend

- Go
- net/http
- JSON over local HTTP

### Storage

No external database for MVP.

Use in-memory state and local files where necessary.

### AI

Context extraction is exposed behind a provider interface.

The frontend must not call LLM providers directly.

---

## Architecture Boundaries

### Frontend

Responsible for:

- importing session files
- displaying analysis progress
- displaying development context
- editing context
- displaying evidence and confidence
- generating/exporting AO continuation context

The frontend communicates with the Go backend through the defined HTTP API.

### Go Backend

Responsible for:

- local filesystem access
- source adapters
- history normalization
- context extraction orchestration
- evidence validation
- AO export
- local session state

### Source Adapters

Each agent/tool has its own adapter.

Examples:

- OpenCode
- GitHub Copilot
- Claude Code
- Codex

Adapters convert source-specific history into the canonical `HistoryEvent` format.

The context engine must never depend directly on a source-specific format.

### Context Engine

The context engine accepts only canonical `HistoryEvent[]`.

It extracts:

- intent
- decisions
- discoveries
- constraints
- bug history
- relationships
- current state
- unfinished work
- unresolved questions
- next steps

Every extracted item should retain evidence references and confidence.

### AO Export

The AO exporter consumes only `DevelopmentContext`.

It must not depend on raw agent history.

The MVP exports an AO-ready continuation prompt / context artifact.

Direct AO daemon/API integration is out of scope for the initial MVP.

---

## API

### POST /api/sessions/import

Import a source history file.

### POST /api/sessions/:id/analyze

Normalize and analyze the imported history.

### GET /api/sessions/:id

Return session state and extracted development context.

### POST /api/sessions/:id/export/ao

Generate an AO-ready continuation artifact.

---

## DevelopmentContext

The core product object.

It represents portable development understanding rather than conversation history.

Each context item should include:

- id
- summary
- confidence
- evidence references
- status

---

## MVP Scope

### Build

- Electron desktop shell
- React UI
- Go backend
- source adapter interface
- canonical history model
- development context model
- mock/sample history
- extraction pipeline interface
- editable context UI
- evidence display
- AO-ready export

### Do Not Build Yet

- authentication
- cloud deployment
- external database
- multi-user accounts
- direct AO daemon integration
- real-time collaboration
- all agent adapters
- vector database
- complex RAG
- production telemetry

---

## Notes

### Observation: MVP scope includes editing context, but the API defines no write endpoint

The MVP scope lists an "editable context UI", and the frontend responsibilities
include "editing context". However, the API in this document exposes no write
endpoint for the extracted development context: all four endpoints are
session-oriented, and the only way to read context is `GET /api/sessions/:id`.
There is no `PUT`/`PATCH` (or similar) endpoint for saving edited context items
back to the backend, and no write endpoint of any kind today.

This is an observation only — the four endpoints above are left untouched. A
future iteration of the API should define how edited context items persist
(e.g. backend-local session state, per the Storage section) so the editable
context UI in the MVP scope can be wired end to end.
