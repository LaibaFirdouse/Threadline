/**
 * Threadline frontend types.
 *
 * The frozen canonical contracts live in the shared `schemas/` directory at the
 * repo root and are imported through the `@schemas` path alias (configured in
 * vite.config.ts and tsconfig.app.json). Do not redefine them here.
 *
 * This file additionally mirrors the wire DTOs defined in
 * docs/workers/backend.md (discovery.Session, storage.Session, API responses).
 */

export type {
  HistoryEvent,
  HistorySource,
  HistoryActor,
  HistoryEventType,
} from "@schemas/history";

export type {
  ContextConfidence,
  ContextStatus,
  ContextItemKind,
  EvidenceRef,
  ContextItem,
  DevelopmentContext,
  ContextManifest,
} from "@schemas/context";

// Names re-exported above are also used locally in the wire DTOs below.
import type { DevelopmentContext, ContextManifest } from "@schemas/context";

// ---------------------------------------------------------------------------
// Wire DTOs (docs/workers/backend.md — frozen)
// ---------------------------------------------------------------------------

/** `discovery.Repository` (JSON shape from the backend). */
export interface Repository {
  id: string;
  path: string;
  worktree: string;
  vcs: string;
  directories?: string[];
}

/** Git info returned by POST /api/projects/inspect. */
export interface GitInfo {
  branch?: string;
  head?: string;
}

export interface InspectProjectResponse {
  repository: Repository;
  git: GitInfo;
}

/** `discovery.Session` — an OpenCode session candidate. */
export interface DiscoveredSession {
  id: string;
  title: string;
  directory: string;
  path: string;
  agent: string;
  model: string;
  version: string;
  /** ms epoch */
  timeCreated: number;
  /** ms epoch */
  timeUpdated: number;
  /** ms epoch */
  timeArchived?: number;
  messageCount: number;
  partCount: number;
  todoCount: number;
}

/** Analysis lifecycle statuses (storage.Session.status). */
export type SessionStatus =
  | "pending"
  | "discovering"
  | "reading"
  | "normalizing"
  | "extracting"
  | "validating"
  | "preparing"
  | "ready"
  | "failed";

/** `storage.Session` — a Threadline analysis session. */
export interface ThreadlineSession {
  id: string;
  project: Repository;
  sourceSessionIds: string[];
  status: SessionStatus;
  progress?: string;
  context?: DevelopmentContext;
  error?: string;
  createdAt: string;
  updatedAt: string;
}

/** POST /api/projects/:id/discover-opencode — mode A (list candidates). */
export interface DiscoverCandidatesResponse {
  candidates: DiscoveredSession[];
}

/** POST /api/projects/:id/discover-opencode — mode B (confirm selection). */
export interface ConfirmSelectionResponse {
  session: ThreadlineSession;
}

/** POST /api/sessions/:id/analyze. */
export interface AnalyzeResponse {
  sessionId: string;
  status: SessionStatus;
  context?: DevelopmentContext | null;
  error?: string;
}

/** PUT /api/sessions/:id/context. */
export interface PutContextResponse {
  sessionId: string;
  context: DevelopmentContext;
}

/** POST /api/sessions/:id/save. */
export interface SaveResponse {
  sessionId: string;
  written: string[];
  manifest: ContextManifest;
}

/** POST /api/sessions/:id/export/ao — format selection. */
export type AoExportFormat = "clipboard" | "markdown" | "json";

/** POST /api/sessions/:id/export/ao. */
export interface ExportAoResponse {
  sessionId: string;
  format: AoExportFormat;
  artifact: string;
}

/** Error payload shape returned by the backend (non-2xx). */
export interface ApiErrorBody {
  error: {
    code: string;
    message: string;
  };
}
