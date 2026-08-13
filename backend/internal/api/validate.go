package api

import (
	"fmt"

	tcontext "threadline/internal/context"
)

// contextSections are the ten frozen .threadline/context.md sections
// (docs/architecture.md §6.5). "Known sections only" (PUT contract) means a
// request context must not contain any other top-level key.
var contextSections = map[string]bool{
	"intent":              true,
	"decisions":           true,
	"discoveries":         true,
	"constraints":         true,
	"bugHistory":          true,
	"relationships":       true,
	"currentState":        true,
	"unfinishedWork":      true,
	"unresolvedQuestions": true,
	"nextSteps":           true,
}

var (
	validConfidence = map[tcontext.Confidence]bool{
		tcontext.ConfidenceHigh:   true,
		tcontext.ConfidenceMedium: true,
		tcontext.ConfidenceLow:    true,
	}
	validStatus = map[tcontext.Status]bool{
		tcontext.StatusActive:    true,
		tcontext.StatusResolved:  true,
		tcontext.StatusUncertain: true,
	}
	validKind = map[tcontext.ItemKind]bool{
		tcontext.KindObserved: true,
		tcontext.KindDerived:  true,
		tcontext.KindInferred: true,
	}
)

// normalizeSections replaces nil section slices with empty ones so the API
// always serializes the ten sections as arrays, matching schemas/context.ts
// (ContextItem[]).
func normalizeSections(dc *tcontext.DevelopmentContext) {
	dc.Intent = emptyIfNil(dc.Intent)
	dc.Decisions = emptyIfNil(dc.Decisions)
	dc.Discoveries = emptyIfNil(dc.Discoveries)
	dc.Constraints = emptyIfNil(dc.Constraints)
	dc.BugHistory = emptyIfNil(dc.BugHistory)
	dc.Relationships = emptyIfNil(dc.Relationships)
	dc.CurrentState = emptyIfNil(dc.CurrentState)
	dc.UnfinishedWork = emptyIfNil(dc.UnfinishedWork)
	dc.UnresolvedQuestions = emptyIfNil(dc.UnresolvedQuestions)
	dc.NextSteps = emptyIfNil(dc.NextSteps)
}

func emptyIfNil(items []tcontext.ContextItem) []tcontext.ContextItem {
	if items == nil {
		return []tcontext.ContextItem{}
	}
	return items
}

// validateContext checks the structural rules shared by PUT /context and the
// analyze "validating" stage: every item carries non-empty evidence and valid
// confidence/status/kind enums. (Reference-level evidence validation against
// real event ids is the context-engine worker's job.)
func validateContext(dc *tcontext.DevelopmentContext) error {
	if dc == nil {
		return fmt.Errorf("context is required")
	}
	sections := []struct {
		name  string
		items []tcontext.ContextItem
	}{
		{"intent", dc.Intent},
		{"decisions", dc.Decisions},
		{"discoveries", dc.Discoveries},
		{"constraints", dc.Constraints},
		{"bugHistory", dc.BugHistory},
		{"relationships", dc.Relationships},
		{"currentState", dc.CurrentState},
		{"unfinishedWork", dc.UnfinishedWork},
		{"unresolvedQuestions", dc.UnresolvedQuestions},
		{"nextSteps", dc.NextSteps},
	}
	for _, sec := range sections {
		for i, it := range sec.items {
			where := fmt.Sprintf("context.%s[%d] (id %q)", sec.name, i, it.ID)
			if len(it.Evidence) == 0 {
				return fmt.Errorf("%s: evidence is mandatory (non-empty)", where)
			}
			if !validConfidence[it.Confidence] {
				return fmt.Errorf("%s: invalid confidence %q", where, it.Confidence)
			}
			if !validStatus[it.Status] {
				return fmt.Errorf("%s: invalid status %q", where, it.Status)
			}
			if !validKind[it.Kind] {
				return fmt.Errorf("%s: invalid kind %q", where, it.Kind)
			}
		}
	}
	return nil
}
