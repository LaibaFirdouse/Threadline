package history

import (
	"fmt"
	"sort"
)

// ValidSources / ValidActors / ValidTypes are the closed value sets of the
// canonical contract. Adapters must not emit anything outside them.
var (
	validSources = map[HistorySource]bool{
		SourceOpenCode: true,
		SourceUnknown:  true,
	}
	validActors = map[Actor]bool{
		ActorUser:   true,
		ActorAgent:  true,
		ActorTool:   true,
		ActorSystem: true,
	}
	validTypes = map[EventType]bool{
		EventMessage:    true,
		EventReasoning:  true,
		EventToolCall:   true,
		EventFileChange: true,
		EventError:      true,
		EventSession:    true,
	}
)

// Validate checks that a canonical event carries the mandatory fields and only
// frozen enum values. It is used by the analyze pipeline's normalizing stage;
// an event that fails validation indicates a broken adapter and must not reach
// the context engine.
func Validate(e HistoryEvent) error {
	if e.ID == "" {
		return fmt.Errorf("history: event has empty id")
	}
	if e.SessionID == "" {
		return fmt.Errorf("history: event %q has empty sessionId", e.ID)
	}
	if e.Timestamp == "" {
		return fmt.Errorf("history: event %q has empty timestamp", e.ID)
	}
	if !validSources[e.Source] {
		return fmt.Errorf("history: event %q has invalid source %q", e.ID, e.Source)
	}
	if !validActors[e.Actor] {
		return fmt.Errorf("history: event %q has invalid actor %q", e.ID, e.Actor)
	}
	if !validTypes[e.Type] {
		return fmt.Errorf("history: event %q has invalid type %q", e.ID, e.Type)
	}
	return nil
}

// Normalize validates every event and returns them ordered by timestamp
// (stable sort: equal timestamps keep their input order). It never fabricates
// or drops events other than failing wholesale on invalid input.
func Normalize(events []HistoryEvent) ([]HistoryEvent, error) {
	out := make([]HistoryEvent, len(events))
	copy(out, events)
	for _, e := range out {
		if err := Validate(e); err != nil {
			return nil, err
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].Timestamp < out[j].Timestamp
	})
	return out, nil
}
