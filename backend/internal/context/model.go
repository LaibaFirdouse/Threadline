// Package context defines the canonical DevelopmentContext model and the AI
// provider abstraction. The Go types mirror schemas/context.ts and the frozen
// contracts in docs/workers/backend.md §3-4.
//
// IMPORTANT (worker coordination): model.go and provider.go are FROZEN types
// owned by the backend worker per orchestrator decision. The context-engine
// worker implements extraction logic in other files of this package and must
// not modify these two files.
package context

import (
	"context"

	"threadline/internal/history"
)

type Confidence string

const (
	ConfidenceHigh   Confidence = "high"
	ConfidenceMedium Confidence = "medium"
	ConfidenceLow    Confidence = "low"
)

type Status string

const (
	StatusActive    Status = "active"
	StatusResolved  Status = "resolved"
	StatusUncertain Status = "uncertain"
)

// ItemKind distinguishes how a context item was produced.
type ItemKind string

const (
	KindObserved ItemKind = "observed" // directly evidenced fact
	KindDerived  ItemKind = "derived"  // synthesized from multiple evidence
	KindInferred ItemKind = "inferred" // uncertain inference
)

type EvidenceRef struct {
	EventID     string `json:"eventId"`
	Description string `json:"description,omitempty"`
}

type ContextItem struct {
	ID         string        `json:"id"`
	Summary    string        `json:"summary"`
	Confidence Confidence    `json:"confidence"`
	Evidence   []EvidenceRef `json:"evidence"` // mandatory, non-empty
	Status     Status        `json:"status"`
	Kind       ItemKind      `json:"kind"`
}

// DevelopmentContext mirrors .threadline/context.md sections exactly
// (docs/architecture.md §6.5), in this order.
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

// Extractor consumes ONLY canonical history events and produces a
// DevelopmentContext. Implemented by the context-engine worker.
type Extractor interface {
	Analyze(ctx context.Context, sessionID string, events []history.HistoryEvent) (*DevelopmentContext, error)
}
