export type HistorySource =
  | "opencode"
  | "copilot"
  | "claude"
  | "codex"
  | "unknown";

export type HistoryActor =
  | "user"
  | "agent"
  | "tool"
  | "system";

export type HistoryEventType =
  | "message"
  | "tool_call"
  | "file_read"
  | "file_write"
  | "command"
  | "test"
  | "error"
  | "git"
  | "review"
  | "unknown";

export interface HistoryEvent {
  id: string;
  sessionId: string;
  timestamp: string;
  source: HistorySource;
  actor: HistoryActor;
  type: HistoryEventType;
  content?: string;
  metadata?: Record<string, unknown>;
}
