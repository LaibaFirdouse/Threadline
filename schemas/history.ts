/**
 * Threadline canonical history event schema (source-agnostic).
 *
 * Contract-freeze reference: docs/architecture.md §6.1-6.2 and §8.5,
 * and docs/workers/backend.md (Go mirror in backend/internal/history).
 * Do not modify after the contracts freeze.
 */

export type HistorySource = "opencode" | "unknown";

export type HistoryActor = "user" | "agent" | "tool" | "system";

/**
 * Minimal canonical event vocabulary (frozen).
 *
 * Maps 1:1 onto the verified OpenCode v2 message/part types
 * (see docs/architecture.md §8.5):
 *   text part                 -> "message"
 *   reasoning part            -> "reasoning"
 *   tool part (non-error)     -> "tool_call"
 *   tool part (state=error)   -> "error"
 *   patch part                -> "file_change"
 *   step-start / step-finish / compaction parts -> "session"
 *
 * File-level detail (read/write/edit/bash/...) is preserved in `metadata`,
 * not as additional event types.
 */
export type HistoryEventType =
  | "message"
  | "reasoning"
  | "tool_call"
  | "file_change"
  | "error"
  | "session";

export interface HistoryEvent {
  /** Canonical event id (source row id: part.id or message.id). */
  id: string;
  /** Canonical session id (source session id for the MVP). */
  sessionId: string;
  /** ISO-8601 timestamp with millisecond precision (UTC). */
  timestamp: string;
  source: HistorySource;
  actor: HistoryActor;
  type: HistoryEventType;
  /** Primary payload (text / reasoning / tool output / error message). */
  content?: string;
  /**
   * Structured, source-specific detail. Adapter metadata keys are frozen in
   * docs/architecture.md §8.5.
   */
  metadata?: Record<string, unknown>;
}
