// Package history defines the canonical, source-agnostic history event
// contract for Threadline.
//
// The Go types in this package are the byte-compatible mirror of
// schemas/history.ts (frozen; do not change the JSON tags or field set).
// Source-specific adapters (the OpenCode adapter) produce these events;
// everything downstream (context engine, AO exporter) consumes only these.
package history

// HistorySource identifies the source system that produced an event.
// MVP supports OpenCode only.
type HistorySource string

const (
	SourceOpenCode HistorySource = "opencode"
	SourceUnknown  HistorySource = "unknown"
)

// Actor identifies who produced the event.
type Actor string

const (
	ActorUser   Actor = "user"
	ActorAgent  Actor = "agent"
	ActorTool   Actor = "tool"
	ActorSystem Actor = "system"
)

// EventType is the canonical event vocabulary. It is intentionally minimal;
// source-specific detail belongs in Metadata.
type EventType string

const (
	EventMessage    EventType = "message"
	EventReasoning  EventType = "reasoning"
	EventToolCall   EventType = "tool_call"
	EventFileChange EventType = "file_change"
	EventError      EventType = "error"
	EventSession    EventType = "session"
)

// HistoryEvent is the canonical, source-agnostic event.
// JSON field names are frozen and match schemas/history.ts.
type HistoryEvent struct {
	ID        string         `json:"id"`
	SessionID string         `json:"sessionId"`
	Timestamp string         `json:"timestamp"` // ISO-8601 with ms (UTC)
	Source    HistorySource  `json:"source"`
	Actor     Actor          `json:"actor"`
	Type      EventType      `json:"type"`
	Content   string         `json:"content,omitempty"`
	Metadata  map[string]any `json:"metadata,omitempty"`
}
