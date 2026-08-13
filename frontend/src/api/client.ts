/**
 * Threadline backend API client — STRUCTURE STUB ONLY.
 * Owned by the frontend worker (see docs/workers/frontend.md).
 * Endpoint contract is frozen in docs/architecture.md §5 and
 * docs/workers/backend.md (base URL, request/response JSON shapes).
 */
export const API_BASE_URL = "http://127.0.0.1:8787";

export const apiClient = {
  // TODO(frontend): implement against the frozen endpoint contract:
  // POST /api/projects/inspect
  // POST /api/projects/:id/discover-opencode
  // POST /api/sessions/:id/analyze
  // GET  /api/sessions/:id
  // PUT  /api/sessions/:id/context
  // POST /api/sessions/:id/save
  // POST /api/sessions/:id/export/ao
} as const;
