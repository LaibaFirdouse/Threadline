// Package context extracts a portable DevelopmentContext from a canonical
// HistoryEvent stream.
//
// The engine is deterministic and offline: it consumes only
// []history.HistoryEvent (docs/architecture.md §6.1-6.2, §8.5) and never
// touches OpenCode internals, repository files, or AO. Every ContextItem
// carries evidence references to real event ids, observed/derived/inferred
// items are distinguished, contradictions are retired as resolved, and intent
// is never fabricated.
//
// AI assistance is optional and sits behind the Provider abstraction: when a
// provider is unavailable (ErrUnavailable) or errors, the heuristic result is
// kept intact. The frontend never calls providers directly.
package context

import (
	"context"
	"fmt"
	"strings"

	"threadline/internal/history"
)

// HeuristicExtractor implements Extractor using deterministic, evidence-based
// heuristics. It works fully offline and produces a complete
// DevelopmentContext for any non-empty event stream.
//
// Provider is optional: when nil, only heuristics run; when set, the provider
// may refine item summaries, but the extractor never fails or loses items if
// the provider is unavailable.
type HeuristicExtractor struct {
	Provider Provider
}

// NewHeuristicExtractor returns an extractor that optionally consults p for
// summary refinement. Pass nil to run pure heuristics.
func NewHeuristicExtractor(p Provider) *HeuristicExtractor {
	return &HeuristicExtractor{Provider: p}
}

// Analyze implements context.Extractor. It never returns an error for
// provider unavailability; provider failures fall back to the heuristic
// context.
func (e *HeuristicExtractor) Analyze(ctx context.Context, sessionID string, events []history.HistoryEvent) (*DevelopmentContext, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	dc := analyzeHeuristics(sessionID, events)
	validateEvidence(dc, events)
	if e != nil && e.Provider != nil {
		e.enrichWithProvider(ctx, sessionID, dc)
	}
	return dc, nil
}

// analyzeHeuristics is the offline engine (see heuristics.go).

// validateEvidence enforces the context model rule that evidence is mandatory
// and references real events (docs/architecture.md §6.4). Items with no valid
// reference are dropped; items with a mix of valid and invalid references keep
// only the valid ones.
func validateEvidence(dc *DevelopmentContext, events []history.HistoryEvent) {
	ids := make(map[string]bool, len(events))
	for _, ev := range events {
		ids[ev.ID] = true
	}
	for _, items := range allSections(dc) {
		kept := (*items)[:0]
		for _, it := range *items {
			valid := it.Evidence[:0]
			for _, ref := range it.Evidence {
				if ids[ref.EventID] {
					valid = append(valid, ref)
				}
			}
			if len(valid) == 0 {
				continue // no evidence -> drop
			}
			it.Evidence = valid
			kept = append(kept, it)
		}
		*items = kept
	}
}

// allSections returns pointers to each of the ten DevelopmentContext sections
// in the canonical order (docs/architecture.md §6.5).
func allSections(dc *DevelopmentContext) []*[]ContextItem {
	return []*[]ContextItem{
		&dc.Intent,
		&dc.Decisions,
		&dc.Discoveries,
		&dc.Constraints,
		&dc.BugHistory,
		&dc.Relationships,
		&dc.CurrentState,
		&dc.UnfinishedWork,
		&dc.UnresolvedQuestions,
		&dc.NextSteps,
	}
}

var sectionNames = []string{
	"intent", "decisions", "discoveries", "constraints", "bugHistory",
	"relationships", "currentState", "unfinishedWork", "unresolvedQuestions",
	"nextSteps",
}

// enrichWithProvider asks the provider to refine each item's summary. On any
// provider error (including ErrUnavailable) or empty response, the heuristic
// summary is kept: the analysis never fails because AI is unavailable.
func (e *HeuristicExtractor) enrichWithProvider(ctx context.Context, sessionID string, dc *DevelopmentContext) {
	sections := allSections(dc)
	for i, name := range sectionNames {
		for j := range *sections[i] {
			item := &(*sections[i])[j]
			req := SummarizeRequest{
				SessionID: sessionID,
				Prompt:    fmt.Sprintf("Refine the summary of this %s context item. Keep it factual and evidence-based.", name),
				Context:   summarizeItem(item),
			}
			resp, err := e.Provider.Summarize(req)
			if err != nil {
				continue // fall back to the heuristic summary
			}
			s := strings.TrimSpace(resp.Summary)
			if s != "" {
				item.Summary = s
			}
		}
	}
}

// summarizeItem renders the evidence-derived material passed to a provider.
func summarizeItem(it *ContextItem) string {
	var b strings.Builder
	b.WriteString(it.Summary)
	b.WriteString("\n")
	for _, ref := range it.Evidence {
		fmt.Fprintf(&b, "event %s: %s\n", ref.EventID, ref.Description)
	}
	return strings.TrimRight(b.String(), "\n")
}
