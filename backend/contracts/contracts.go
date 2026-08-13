// Package contracts defines the canonical data model shared across the
// Threadline pipeline and the HTTP API.
//
// It mirrors the TypeScript contracts in schemas/*.ts at the repo root:
//
//   - schemas/history.ts  -> HistorySource, HistoryActor, HistoryEventType, HistoryEvent
//   - schemas/context.ts  -> ContextConfidence, ContextStatus, EvidenceRef, ContextItem, DevelopmentContext
//
// Keep this package and schemas/*.ts in sync: field names, enum values, and
// JSON tags must match (JSON tags use the same camelCase names as the TS
// fields).
package contracts

// HistorySource identifies which AI coding agent (or tool) produced a history
// event. Mirrors HistorySource in schemas/history.ts.
type HistorySource string

const (
	HistorySourceOpenCode HistorySource = "opencode"
	HistorySourceCopilot  HistorySource = "copilot"
	HistorySourceClaude   HistorySource = "claude"
	HistorySourceCodex    HistorySource = "codex"
	HistorySourceUnknown  HistorySource = "unknown"
)

// HistoryActor identifies who performed a history event. Mirrors HistoryActor
// in schemas/history.ts.
type HistoryActor string

const (
	HistoryActorUser   HistoryActor = "user"
	HistoryActorAgent  HistoryActor = "agent"
	HistoryActorTool   HistoryActor = "tool"
	HistoryActorSystem HistoryActor = "system"
)

// HistoryEventType classifies a history event. Mirrors HistoryEventType in
// schemas/history.ts.
type HistoryEventType string

const (
	HistoryEventTypeMessage   HistoryEventType = "message"
	HistoryEventTypeToolCall  HistoryEventType = "tool_call"
	HistoryEventTypeFileRead  HistoryEventType = "file_read"
	HistoryEventTypeFileWrite HistoryEventType = "file_write"
	HistoryEventTypeCommand   HistoryEventType = "command"
	HistoryEventTypeTest      HistoryEventType = "test"
	HistoryEventTypeError     HistoryEventType = "error"
	HistoryEventTypeGit       HistoryEventType = "git"
	HistoryEventTypeReview    HistoryEventType = "review"
	HistoryEventTypeUnknown   HistoryEventType = "unknown"
)

// HistoryEvent is the canonical, source-agnostic history record produced by
// source adapters and consumed by the context engine. Mirrors HistoryEvent in
// schemas/history.ts.
type HistoryEvent struct {
	ID        string           `json:"id"`
	SessionID string           `json:"sessionId"`
	Timestamp string           `json:"timestamp"`
	Source    HistorySource    `json:"source"`
	Actor     HistoryActor     `json:"actor"`
	Type      HistoryEventType `json:"type"`
	Content   string           `json:"content,omitempty"`
	Metadata  map[string]any   `json:"metadata,omitempty"`
}

// ContextConfidence expresses how sure we are about a context item. Mirrors
// ContextConfidence in schemas/context.ts.
type ContextConfidence string

const (
	ContextConfidenceHigh   ContextConfidence = "high"
	ContextConfidenceMedium ContextConfidence = "medium"
	ContextConfidenceLow    ContextConfidence = "low"
)

// ContextStatus expresses the lifecycle state of a context item. Mirrors
// ContextStatus in schemas/context.ts.
type ContextStatus string

const (
	ContextStatusActive    ContextStatus = "active"
	ContextStatusResolved  ContextStatus = "resolved"
	ContextStatusUncertain ContextStatus = "uncertain"
)

// EvidenceRef ties a context item back to a canonical history event. Mirrors
// EvidenceRef in schemas/context.ts.
type EvidenceRef struct {
	EventID     string `json:"eventId"`
	Description string `json:"description,omitempty"`
}

// ContextItem is a single extracted piece of development context. Mirrors
// ContextItem in schemas/context.ts.
type ContextItem struct {
	ID         string            `json:"id"`
	Summary    string            `json:"summary"`
	Confidence ContextConfidence `json:"confidence"`
	Evidence   []EvidenceRef     `json:"evidence"`
	Status     ContextStatus     `json:"status"`
}

// DevelopmentContext is the core product object: portable development
// understanding rather than conversation history. Mirrors DevelopmentContext
// in schemas/context.ts.
type DevelopmentContext struct {
	Intent              []ContextItem `json:"intent"`
	Decisions           []ContextItem `json:"decisions"`
	Discoveries         []ContextItem `json:"discoveries"`
	Constraints         []ContextItem `json:"constraints"`
	BugHistory          []ContextItem `json:"bugHistory"`
	Relationships       []ContextItem `json:"relationships"`
	CurrentState        []ContextItem `json:"currentState"`
	UnfinishedWork      []ContextItem `json:"unfinishedWork"`
	UnresolvedQuestions []ContextItem `json:"unresolvedQuestions"`
	NextSteps           []ContextItem `json:"nextSteps"`
}
