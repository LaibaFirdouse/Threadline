package history

import "testing"

func TestValidate(t *testing.T) {
	valid := HistoryEvent{
		ID:        "evt-1",
		SessionID: "ses-1",
		Timestamp: "2026-08-13T19:00:00.000Z",
		Source:    SourceOpenCode,
		Actor:     ActorAgent,
		Type:      EventToolCall,
	}
	if err := Validate(valid); err != nil {
		t.Fatalf("valid event rejected: %v", err)
	}

	cases := []struct {
		name   string
		mutate func(*HistoryEvent)
	}{
		{"empty id", func(e *HistoryEvent) { e.ID = "" }},
		{"empty sessionId", func(e *HistoryEvent) { e.SessionID = "" }},
		{"empty timestamp", func(e *HistoryEvent) { e.Timestamp = "" }},
		{"bad source", func(e *HistoryEvent) { e.Source = HistorySource("slack") }},
		{"bad actor", func(e *HistoryEvent) { e.Actor = Actor("bot") }},
		{"bad type", func(e *HistoryEvent) { e.Type = EventType("summary") }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := valid
			tc.mutate(&e)
			if err := Validate(e); err == nil {
				t.Fatalf("expected validation error, got none")
			}
		})
	}
}

func TestNormalizeSortsByTimestamp(t *testing.T) {
	in := []HistoryEvent{
		{ID: "b", SessionID: "s", Timestamp: "2026-08-13T19:01:00.000Z", Source: SourceOpenCode, Actor: ActorUser, Type: EventMessage},
		{ID: "a", SessionID: "s", Timestamp: "2026-08-13T19:00:00.000Z", Source: SourceOpenCode, Actor: ActorAgent, Type: EventMessage},
	}
	out, err := Normalize(in)
	if err != nil {
		t.Fatalf("Normalize error: %v", err)
	}
	if out[0].ID != "a" || out[1].ID != "b" {
		t.Fatalf("expected sorted order a,b got %q,%q", out[0].ID, out[1].ID)
	}
}

func TestNormalizeStableForEqualTimestamps(t *testing.T) {
	in := []HistoryEvent{
		{ID: "first", SessionID: "s", Timestamp: "2026-08-13T19:00:00.000Z", Source: SourceOpenCode, Actor: ActorUser, Type: EventMessage},
		{ID: "second", SessionID: "s", Timestamp: "2026-08-13T19:00:00.000Z", Source: SourceOpenCode, Actor: ActorAgent, Type: EventMessage},
	}
	out, err := Normalize(in)
	if err != nil {
		t.Fatalf("Normalize error: %v", err)
	}
	if out[0].ID != "first" || out[1].ID != "second" {
		t.Fatalf("stable sort violated: got %q,%q", out[0].ID, out[1].ID)
	}
}

func TestNormalizeRejectsInvalid(t *testing.T) {
	in := []HistoryEvent{
		{ID: "ok", SessionID: "s", Timestamp: "2026-08-13T19:00:00.000Z", Source: SourceOpenCode, Actor: ActorUser, Type: EventMessage},
		{ID: "", SessionID: "s", Timestamp: "2026-08-13T19:01:00.000Z", Source: SourceOpenCode, Actor: ActorUser, Type: EventMessage},
	}
	if _, err := Normalize(in); err == nil {
		t.Fatalf("expected error for invalid event")
	}
}
