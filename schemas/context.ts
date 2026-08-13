/**
 * Threadline development context schema.
 *
 * Contract-freeze reference: docs/architecture.md §6.3-6.6,
 * and docs/workers/backend.md (Go mirror in backend/internal/context).
 * Do not modify after the contracts freeze.
 */

export type ContextConfidence = "high" | "medium" | "low";

export type ContextStatus = "active" | "resolved" | "uncertain";

/**
 * How a context item was produced (docs/architecture.md §6.4):
 * - observed: directly evidenced fact
 * - derived:  synthesized from multiple evidence references
 * - inferred: uncertain inference (must carry the lowest confidence)
 */
export type ContextItemKind = "observed" | "derived" | "inferred";

export interface EvidenceRef {
  /** Reference to a canonical HistoryEvent.id. */
  eventId: string;
  description?: string;
}

export interface ContextItem {
  id: string;
  summary: string;
  confidence: ContextConfidence;
  /** Mandatory references to canonical events; an empty array is invalid. */
  evidence: EvidenceRef[];
  status: ContextStatus;
  kind: ContextItemKind;
}

/**
 * The ten sections mirror the .threadline/context.md headings exactly
 * (docs/architecture.md §6.5), in this order.
 */
export interface DevelopmentContext {
  intent: ContextItem[];
  decisions: ContextItem[];
  discoveries: ContextItem[];
  constraints: ContextItem[];
  bugHistory: ContextItem[];
  relationships: ContextItem[];
  currentState: ContextItem[];
  unfinishedWork: ContextItem[];
  unresolvedQuestions: ContextItem[];
  nextSteps: ContextItem[];
}

/**
 * manifest.json written into the repository as .threadline/manifest.json
 * (docs/architecture.md §6.6). No raw OpenCode history is stored there.
 */
export interface ContextManifest {
  threadline: {
    schemaVersion: number;
  };
  source: {
    type: "opencode";
  };
  sourceSessionIds: string[];
  repository: {
    path: string;
    worktree: string;
    vcs: string;
    head?: string;
  };
  generatedAt: string;
  contextVersion: number;
}
