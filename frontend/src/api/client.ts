/**
 * Threadline backend API client.
 *
 * A thin, typed fetch wrapper around the frozen HTTP API
 * (docs/architecture.md §5, docs/workers/backend.md). The frontend never calls
 * LLM providers directly — every AI-assisted behavior happens in the backend;
 * this client only moves JSON.
 *
 * Base URL resolution (first match wins):
 *   1. `window.threadline.getBackendBaseUrl()` — set by the Electron main
 *      process from THREADLINE_ADDR.
 *   2. `VITE_THREADLINE_ADDR` — env override for pure-browser dev.
 *   3. Default `http://127.0.0.1:8787`.
 */

import type {
  AnalyzeResponse,
  AoExportFormat,
  ConfirmSelectionResponse,
  DiscoverCandidatesResponse,
  ExportAoResponse,
  InspectProjectResponse,
  PutContextResponse,
  SaveResponse,
  ThreadlineSession,
} from "../types";
import type { DevelopmentContext } from "@schemas/context";

export const DEFAULT_API_BASE_URL = "http://127.0.0.1:8787";

export function resolveApiBaseUrl(): string {
  const fromBridge = typeof window !== "undefined" ? window.threadline?.getBackendBaseUrl?.() : undefined;
  const fromEnv = import.meta.env.VITE_THREADLINE_ADDR;
  return fromBridge || fromEnv || DEFAULT_API_BASE_URL;
}

/** Error thrown for network failures and non-2xx backend responses. */
export class ApiError extends Error {
  /** Backend error code (`not_found|bad_request|conflict|internal`) or `unreachable`. */
  readonly code: string;
  /** HTTP status; 0 for network-level failures. */
  readonly status: number;

  constructor(code: string, message: string, status: number) {
    super(message);
    this.name = "ApiError";
    this.code = code;
    this.status = status;
  }
}

function errorMessage(err: unknown): string {
  if (err instanceof Error) return err.message;
  return String(err);
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  const base = resolveApiBaseUrl();
  const response = await fetch(`${base}${path}`, {
    method,
    headers: body !== undefined ? { "Content-Type": "application/json" } : undefined,
    body: body !== undefined ? JSON.stringify(body) : undefined,
    cache: "no-store",
  }).catch((err: unknown) => {
    throw new ApiError(
      "unreachable",
      `Cannot reach the Threadline backend at ${base}. ` +
        `Is it running? (${errorMessage(err)})`,
      0
    );
  });

  const raw = await response.text();
  let data: unknown = null;
  if (raw) {
    try {
      data = JSON.parse(raw);
    } catch {
      data = raw;
    }
  }

  if (!response.ok) {
    const error = (data as { error?: { code?: string; message?: string } })?.error;
    throw new ApiError(
      error?.code ?? "internal",
      error?.message ?? `Request failed (HTTP ${response.status})`,
      response.status
    );
  }
  return data as T;
}

// ---------------------------------------------------------------------------
// Endpoints (frozen route table)
// ---------------------------------------------------------------------------

/** POST /api/projects/inspect — inspect a local repository path. */
export function inspectProject(path: string): Promise<InspectProjectResponse> {
  return request<InspectProjectResponse>("POST", "/api/projects/inspect", { path });
}

/**
 * POST /api/projects/:id/discover-opencode — mode A.
 * List candidate OpenCode sessions for a project (no confirmation).
 */
export function discoverOpenCodeCandidates(projectId: string): Promise<DiscoverCandidatesResponse> {
  return request<DiscoverCandidatesResponse>("POST", `/api/projects/${encodeURIComponent(projectId)}/discover-opencode`, {});
}

/**
 * POST /api/projects/:id/discover-opencode — mode B.
 * Confirm the explicit user selection and create the Threadline session.
 */
export function confirmOpenCodeSelection(
  projectId: string,
  sessionIds: string[]
): Promise<ConfirmSelectionResponse> {
  return request<ConfirmSelectionResponse>(
    "POST",
    `/api/projects/${encodeURIComponent(projectId)}/discover-opencode`,
    { sessionIds }
  );
}

/** POST /api/sessions/:id/analyze — start (or run) the analysis pipeline. */
export function analyzeSession(sessionId: string): Promise<AnalyzeResponse> {
  return request<AnalyzeResponse>("POST", `/api/sessions/${encodeURIComponent(sessionId)}/analyze`, {});
}

/** GET /api/sessions/:id — session state, progress, and extracted context. */
export function getSession(sessionId: string): Promise<ThreadlineSession> {
  return request<ThreadlineSession>("GET", `/api/sessions/${encodeURIComponent(sessionId)}`);
}

/** PUT /api/sessions/:id/context — replace the full editable context. */
export function putSessionContext(
  sessionId: string,
  context: DevelopmentContext
): Promise<PutContextResponse> {
  return request<PutContextResponse>("PUT", `/api/sessions/${encodeURIComponent(sessionId)}/context`, {
    context,
  });
}

/** POST /api/sessions/:id/save — write .threadline/context.md + manifest.json. */
export function saveSessionToProject(sessionId: string): Promise<SaveResponse> {
  return request<SaveResponse>("POST", `/api/sessions/${encodeURIComponent(sessionId)}/save`, {});
}

/** POST /api/sessions/:id/export/ao — render the AO-ready artifact. */
export function exportAoContext(sessionId: string, format: AoExportFormat): Promise<ExportAoResponse> {
  return request<ExportAoResponse>("POST", `/api/sessions/${encodeURIComponent(sessionId)}/export/ao`, {
    format,
  });
}

// ---------------------------------------------------------------------------
// Connectivity probe
// ---------------------------------------------------------------------------

/**
 * Probe whether the backend is reachable. Uses the frozen inspect route: a
 * reachable server answers any HTTP status (typically 400 for an empty path);
 * an unreachable server throws a network error.
 */
export async function isBackendReachable(): Promise<boolean> {
  try {
    await request<unknown>("POST", "/api/projects/inspect", { path: "" });
    return true;
  } catch (err) {
    if (err instanceof ApiError && err.code === "unreachable") return false;
    // Any HTTP response (400/422/500...) means the server is up.
    return true;
  }
}
