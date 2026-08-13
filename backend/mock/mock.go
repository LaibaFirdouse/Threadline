// Package mock provides sample canonical history and minimal stub
// implementations of every pipeline interface (sourceadapter, historynormalizer,
// contextextractor, contextvalidator, aoexporter) so pipeline wiring compiles
// and is testable before any real parsing or LLM integration exists.
//
// Nothing in this package does real parsing or LLM calls.
package mock

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"threadline/contracts"
)

// SampleHistory returns canonical HistoryEvent values representing a small
// synthetic OpenCode-style session. Used by the MVP to drive the pipeline.
func SampleHistory() []contracts.HistoryEvent {
	return []contracts.HistoryEvent{
		{
			ID:        "evt-1",
			SessionID: "session-1",
			Timestamp: "2026-08-01T10:00:00Z",
			Source:    contracts.HistorySourceOpenCode,
			Actor:     contracts.HistoryActorUser,
			Type:      contracts.HistoryEventTypeMessage,
			Content:   "Fix the login redirect loop in src/auth.ts",
		},
		{
			ID:        "evt-2",
			SessionID: "session-1",
			Timestamp: "2026-08-01T10:00:05Z",
			Source:    contracts.HistorySourceOpenCode,
			Actor:     contracts.HistoryActorAgent,
			Type:      contracts.HistoryEventTypeFileRead,
			Content:   "src/auth.ts",
			Metadata:  map[string]any{"tool": "read"},
		},
		{
			ID:        "evt-3",
			SessionID: "session-1",
			Timestamp: "2026-08-01T10:00:09Z",
			Source:    contracts.HistorySourceOpenCode,
			Actor:     contracts.HistoryActorAgent,
			Type:      contracts.HistoryEventTypeError,
			Content:   "redirect loop: missing session check before /login",
		},
		{
			ID:        "evt-4",
			SessionID: "session-1",
			Timestamp: "2026-08-01T10:00:14Z",
			Source:    contracts.HistorySourceOpenCode,
			Actor:     contracts.HistoryActorAgent,
			Type:      contracts.HistoryEventTypeFileWrite,
			Content:   "src/auth.ts: guard /login when session is active",
		},
		{
			ID:        "evt-5",
			SessionID: "session-1",
			Timestamp: "2026-08-01T10:00:20Z",
			Source:    contracts.HistorySourceOpenCode,
			Actor:     contracts.HistoryActorAgent,
			Type:      contracts.HistoryEventTypeTest,
			Content:   "go test ./... -run TestLoginRedirect",
		},
	}
}

// SourceAdapter is a stub implementation of sourceadapter.SourceAdapter. It
// performs no real parsing: it returns the sample canonical history.
type SourceAdapter struct{}

// Convert implements sourceadapter.SourceAdapter.
func (SourceAdapter) Convert(raw any) ([]contracts.HistoryEvent, error) {
	return SampleHistory(), nil
}

// HistoryNormalizer is a stub implementation of
// historynormalizer.HistoryNormalizer. It fills in unknown enum fallbacks and
// missing timestamps; it performs no real normalization.
type HistoryNormalizer struct{}

// Normalize implements historynormalizer.HistoryNormalizer.
func (HistoryNormalizer) Normalize(events []contracts.HistoryEvent) ([]contracts.HistoryEvent, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	out := make([]contracts.HistoryEvent, 0, len(events))
	for _, e := range events {
		if e.Source == "" {
			e.Source = contracts.HistorySourceUnknown
		}
		if e.Actor == "" {
			e.Actor = contracts.HistoryActorSystem
		}
		if e.Type == "" {
			e.Type = contracts.HistoryEventTypeUnknown
		}
		if e.Timestamp == "" {
			e.Timestamp = now
		}
		out = append(out, e)
	}
	return out, nil
}

// ContextExtractor is a stub implementation of
// contextextractor.ContextExtractor. It derives a small DevelopmentContext from
// the sample events; it makes no LLM calls.
type ContextExtractor struct{}

// Extract implements contextextractor.ContextExtractor.
func (ContextExtractor) Extract(events []contracts.HistoryEvent) (*contracts.DevelopmentContext, error) {
	ctx := &contracts.DevelopmentContext{}
	ctx.Intent = append(ctx.Intent, contracts.ContextItem{
		ID:         "intent-1",
		Summary:    "Fix the login redirect loop",
		Confidence: contracts.ContextConfidenceHigh,
		Evidence:   EvidenceFor(events, "evt-1", "evt-3"),
		Status:     contracts.ContextStatusActive,
	})
	ctx.BugHistory = append(ctx.BugHistory, contracts.ContextItem{
		ID:         "bug-1",
		Summary:    "Missing session check before /login causes redirect loop",
		Confidence: contracts.ContextConfidenceMedium,
		Evidence:   EvidenceFor(events, "evt-3", "evt-4"),
		Status:     contracts.ContextStatusResolved,
	})
	ctx.NextSteps = append(ctx.NextSteps, contracts.ContextItem{
		ID:         "next-1",
		Summary:    "Run the full test suite and verify the fix",
		Confidence: contracts.ContextConfidenceMedium,
		Evidence:   EvidenceFor(events, "evt-5"),
		Status:     contracts.ContextStatusUncertain,
	})
	return ctx, nil
}

// EvidenceFor builds EvidenceRef values for the given event IDs, resolving them
// against the supplied canonical events and skipping unknown IDs.
func EvidenceFor(events []contracts.HistoryEvent, ids ...string) []contracts.EvidenceRef {
	byID := make(map[string]contracts.HistoryEvent, len(events))
	for _, e := range events {
		byID[e.ID] = e
	}
	refs := make([]contracts.EvidenceRef, 0, len(ids))
	for _, id := range ids {
		e, ok := byID[id]
		if !ok {
			continue
		}
		refs = append(refs, contracts.EvidenceRef{EventID: e.ID, Description: "event " + e.ID + " (" + string(e.Type) + ")"})
	}
	return refs
}

// ContextValidator is a stub implementation of
// contextvalidator.ContextValidator. It checks that every context item carries
// a well-formed ID, a known confidence, a known status, and well-formed
// evidence references.
type ContextValidator struct{}

// Validate implements contextvalidator.ContextValidator.
func (ContextValidator) Validate(ctx *contracts.DevelopmentContext) error {
	if ctx == nil {
		return errors.New("contextvalidator: nil development context")
	}
	var problems []string
	for _, item := range AllItems(ctx) {
		if item.ID == "" {
			problems = append(problems, "item with empty id")
		}
		switch item.Confidence {
		case contracts.ContextConfidenceHigh, contracts.ContextConfidenceMedium, contracts.ContextConfidenceLow:
		default:
			problems = append(problems, fmt.Sprintf("item %q has invalid confidence %q", item.ID, item.Confidence))
		}
		switch item.Status {
		case contracts.ContextStatusActive, contracts.ContextStatusResolved, contracts.ContextStatusUncertain:
		default:
			problems = append(problems, fmt.Sprintf("item %q has invalid status %q", item.ID, item.Status))
		}
		for _, ref := range item.Evidence {
			if ref.EventID == "" {
				problems = append(problems, fmt.Sprintf("item %q has an evidence ref with empty eventId", item.ID))
			}
		}
	}
	if len(problems) > 0 {
		return errors.New("contextvalidator: " + strings.Join(problems, "; "))
	}
	return nil
}

// AOExporter is a stub implementation of aoexporter.AOExporter. It renders a
// plain-text AO-ready continuation artifact from the DevelopmentContext only.
type AOExporter struct{}

// Export implements aoexporter.AOExporter.
func (AOExporter) Export(ctx *contracts.DevelopmentContext) (string, error) {
	if ctx == nil {
		return "", errors.New("aoexporter: nil development context")
	}
	var b strings.Builder
	b.WriteString("Threadline AO-ready continuation context\n")
	b.WriteString(strings.Repeat("=", 42) + "\n\n")
	writeSection := func(title string, items []contracts.ContextItem) {
		if len(items) == 0 {
			return
		}
		fmt.Fprintf(&b, "%s:\n", title)
		for _, item := range items {
			fmt.Fprintf(&b, "  - [%s/%s] %s\n", item.Confidence, item.Status, item.Summary)
			for _, ref := range item.Evidence {
				fmt.Fprintf(&b, "      evidence: %s\n", ref.Description)
			}
		}
		b.WriteString("\n")
	}
	writeSection("Intent", ctx.Intent)
	writeSection("Decisions", ctx.Decisions)
	writeSection("Discoveries", ctx.Discoveries)
	writeSection("Constraints", ctx.Constraints)
	writeSection("Bug history", ctx.BugHistory)
	writeSection("Relationships", ctx.Relationships)
	writeSection("Current state", ctx.CurrentState)
	writeSection("Unfinished work", ctx.UnfinishedWork)
	writeSection("Unresolved questions", ctx.UnresolvedQuestions)
	writeSection("Next steps", ctx.NextSteps)
	return b.String(), nil
}

// AllItems flattens every category of a DevelopmentContext into a single
// slice, preserving order across the ten categories.
func AllItems(ctx *contracts.DevelopmentContext) []contracts.ContextItem {
	if ctx == nil {
		return nil
	}
	var items []contracts.ContextItem
	items = append(items, ctx.Intent...)
	items = append(items, ctx.Decisions...)
	items = append(items, ctx.Discoveries...)
	items = append(items, ctx.Constraints...)
	items = append(items, ctx.BugHistory...)
	items = append(items, ctx.Relationships...)
	items = append(items, ctx.CurrentState...)
	items = append(items, ctx.UnfinishedWork...)
	items = append(items, ctx.UnresolvedQuestions...)
	items = append(items, ctx.NextSteps...)
	return items
}
