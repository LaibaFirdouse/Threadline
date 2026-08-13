# Project Intent

- **intent-1** (high, observed, active) — Build a task-management app called TaskFlow as a Vite + React + TypeScript SPA with localStorage persistence. [evidence: evt-user-01, evt-user-02]

## Important Decisions

- **dec-1** (high, observed, active) — Use a versioned localStorage module (`src/lib/storage.ts`) as the persistence layer instead of a backend. [evidence: evt-tool-write-storage, evt-user-03]

## Discoveries

- **disc-1** (medium, derived, active) — The scaffolded Vite template ships unused demo assets that must be removed before shipping. [evidence: evt-tool-bash-ls, evt-user-04]

## Constraints

- **con-1** (high, observed, active) — Must pass `npm run build` and `npm run lint` before the task is done. [evidence: evt-todo-6]

## Bug History

- **bug-1** (medium, observed, resolved) — A `write` tool call was blocked by an edit permission rule; the file was written after the rule was adjusted. [evidence: evt-error-write-1]

## Important Relationships

- **rel-1** (medium, derived, active) — `useTaskFlow.ts` hook owns the reducer and persistence and depends on `types.ts` data model. [evidence: evt-todo-2, evt-tool-write-types]

## Current State

- **state-1** (high, observed, active) — TaskFlow compiles and lints cleanly after removing Vite demo assets. [evidence: evt-tool-bash-build]

## Unfinished Work

- **todo-1** (high, observed, active) — No test suite exists yet for the storage module. [evidence: evt-user-05]

## Unresolved Questions

- **q-1** (low, inferred, uncertain) — Whether the task list should support due-date reminders is not decided. [evidence: evt-reasoning-1]

## Next Steps

- **next-1** (medium, derived, active) — Add unit tests for `src/lib/storage.ts` before extending the model. [evidence: evt-todo-0, evt-user-05]
