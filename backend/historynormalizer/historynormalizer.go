// Package historynormalizer defines the HistoryNormalizer interface for the
// pipeline stage that turns raw events into canonical form.
//
// Pipeline: Canonical History Events -> HistoryNormalizer -> Normalized Events
//
// Normalization covers missing fields, unknown enum fallbacks, and any other
// cleaning applied before context extraction. The skeleton implements no real
// normalization logic beyond interface definition and mock stubs.
package historynormalizer

import "threadline/contracts"

// HistoryNormalizer cleans and canonicalizes raw events.
type HistoryNormalizer interface {
	// Normalize returns events in canonical form ready for context extraction.
	Normalize(events []contracts.HistoryEvent) ([]contracts.HistoryEvent, error)
}
