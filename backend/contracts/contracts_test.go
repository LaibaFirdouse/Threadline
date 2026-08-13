package contracts

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// fullHistoryEvent returns a HistoryEvent with every field populated,
// including metadata, so the round trip exercises all JSON tags.
func fullHistoryEvent() HistoryEvent {
	return HistoryEvent{
		ID:        "evt-42",
		SessionID: "session-1",
		Timestamp: "2026-08-01T10:00:00Z",
		Source:    HistorySourceOpenCode,
		Actor:     HistoryActorAgent,
		Type:      HistoryEventTypeToolCall,
		Content:   "read src/auth.ts",
		Metadata: map[string]any{
			"tool":  "read",
			"depth": float64(2),
			"ok":    true,
		},
	}
}

// fullDevelopmentContext returns a DevelopmentContext with every category
// populated so the round trip exercises all JSON tags.
func fullDevelopmentContext() DevelopmentContext {
	ev := fullHistoryEvent()
	item := func(id string, confidence ContextConfidence, status ContextStatus) ContextItem {
		return ContextItem{
			ID:         id,
			Summary:    "summary of " + id,
			Confidence: confidence,
			Evidence: []EvidenceRef{{
				EventID:     ev.ID,
				Description: "from event " + ev.ID,
			}},
			Status: status,
		}
	}
	return DevelopmentContext{
		Intent:              []ContextItem{item("intent-1", ContextConfidenceHigh, ContextStatusActive)},
		Decisions:           []ContextItem{item("decision-1", ContextConfidenceMedium, ContextStatusActive)},
		Discoveries:         []ContextItem{item("discovery-1", ContextConfidenceHigh, ContextStatusActive)},
		Constraints:         []ContextItem{item("constraint-1", ContextConfidenceLow, ContextStatusActive)},
		BugHistory:          []ContextItem{item("bug-1", ContextConfidenceMedium, ContextStatusResolved)},
		Relationships:       []ContextItem{item("rel-1", ContextConfidenceLow, ContextStatusUncertain)},
		CurrentState:        []ContextItem{item("state-1", ContextConfidenceHigh, ContextStatusActive)},
		UnfinishedWork:      []ContextItem{item("todo-1", ContextConfidenceMedium, ContextStatusUncertain)},
		UnresolvedQuestions: []ContextItem{item("question-1", ContextConfidenceLow, ContextStatusUncertain)},
		NextSteps:           []ContextItem{item("next-1", ContextConfidenceMedium, ContextStatusActive)},
	}
}

func TestHistoryEventRoundTrip(t *testing.T) {
	original := fullHistoryEvent()

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	// JSON tags must match the camelCase field names from schemas/history.ts.
	for _, key := range []string{`"id"`, `"sessionId"`, `"timestamp"`, `"source"`, `"actor"`, `"type"`, `"content"`, `"metadata"`} {
		if !bytesContains(data, key) {
			t.Errorf("marshaled JSON missing expected key %s: %s", key, data)
		}
	}

	var decoded HistoryEvent
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if !reflect.DeepEqual(original, decoded) {
		t.Errorf("round trip mismatch:\n got: %#v\nwant: %#v", decoded, original)
	}
}

func TestDevelopmentContextRoundTrip(t *testing.T) {
	original := fullDevelopmentContext()

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	// JSON tags must match the camelCase field names from schemas/context.ts,
	// including the multi-word categories and the EvidenceRef field.
	for _, key := range []string{
		`"intent"`, `"decisions"`, `"discoveries"`, `"constraints"`,
		`"bugHistory"`, `"relationships"`, `"currentState"`,
		`"unfinishedWork"`, `"unresolvedQuestions"`, `"nextSteps"`,
		`"summary"`, `"confidence"`, `"evidence"`, `"status"`,
		`"eventId"`, `"description"`,
	} {
		if !bytesContains(data, key) {
			t.Errorf("marshaled JSON missing expected key %s: %s", key, data)
		}
	}

	var decoded DevelopmentContext
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if !reflect.DeepEqual(original, decoded) {
		t.Errorf("round trip mismatch:\n got: %#v\nwant: %#v", decoded, original)
	}
}

func TestEnumValuesMatchSchemas(t *testing.T) {
	// Spot-check the enum constants against the string values declared in
	// schemas/history.ts and schemas/context.ts.
	checks := []struct {
		name string
		got  string
		want string
	}{
		{"HistorySourceOpenCode", string(HistorySourceOpenCode), "opencode"},
		{"HistorySourceUnknown", string(HistorySourceUnknown), "unknown"},
		{"HistoryActorUser", string(HistoryActorUser), "user"},
		{"HistoryEventTypeToolCall", string(HistoryEventTypeToolCall), "tool_call"},
		{"HistoryEventTypeFileWrite", string(HistoryEventTypeFileWrite), "file_write"},
		{"ContextConfidenceMedium", string(ContextConfidenceMedium), "medium"},
		{"ContextStatusUncertain", string(ContextStatusUncertain), "uncertain"},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("%s = %q, want %q", c.name, c.got, c.want)
		}
	}
}

func bytesContains(data []byte, key string) bool {
	return strings.Contains(string(data), key)
}
