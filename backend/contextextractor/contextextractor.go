// Package contextextractor defines the ContextExtractor interface for the
// context extraction pipeline stage.
//
// Pipeline: Normalized Events -> ContextExtractor -> DevelopmentContext
//
// ContextExtractor is the provider seam for a future LLM-backed extractor.
// Implementations extract intent, decisions, discoveries, constraints, bug
// history, relationships, current state, unfinished work, unresolved
// questions, and next steps, each retaining evidence references and
// confidence. The skeleton must not call any LLM provider.
package contextextractor

import "threadline/contracts"

// ContextExtractor builds a DevelopmentContext from canonical history events.
type ContextExtractor interface {
	// Extract derives a DevelopmentContext from canonical events. The returned
	// context must carry evidence references and confidence on every item.
	Extract(events []contracts.HistoryEvent) (*contracts.DevelopmentContext, error)
}
