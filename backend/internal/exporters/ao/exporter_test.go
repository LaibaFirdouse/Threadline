package ao

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	contextmodel "threadline/internal/context"
)

// sentinelRawTranscript stands in for raw transcript text from the source
// history. The exporter receives only a validated DevelopmentContext, so raw
// history text can never appear in an artifact; these tests assert it does not.
const sentinelRawTranscript = "SENTINEL_RAW_TRANSCRIPT_9f8e7d6c"

// testContext returns a DevelopmentContext fixture modeled on
// examples/.threadline/context.md (TaskFlow demo) with items in all ten
// sections.
func testContext() *contextmodel.DevelopmentContext {
	return &contextmodel.DevelopmentContext{
		Intent: []contextmodel.ContextItem{
			{
				ID:         "intent-1",
				Summary:    "Build a task-management app called TaskFlow as a Vite + React + TypeScript SPA with localStorage persistence.",
				Confidence: contextmodel.ConfidenceHigh,
				Kind:       contextmodel.KindObserved,
				Status:     contextmodel.StatusActive,
				Evidence: []contextmodel.EvidenceRef{
					{EventID: "evt-user-01"},
					{EventID: "evt-user-02"},
				},
			},
		},
		Decisions: []contextmodel.ContextItem{
			{
				ID:         "dec-1",
				Summary:    "Use a versioned localStorage module (src/lib/storage.ts) as the persistence layer instead of a backend.",
				Confidence: contextmodel.ConfidenceHigh,
				Kind:       contextmodel.KindObserved,
				Status:     contextmodel.StatusActive,
				Evidence: []contextmodel.EvidenceRef{
					{EventID: "evt-tool-write-storage"},
					{EventID: "evt-user-03"},
				},
			},
		},
		Discoveries: []contextmodel.ContextItem{
			{
				ID:         "disc-1",
				Summary:    "The scaffolded Vite template ships unused demo assets that must be removed before shipping.",
				Confidence: contextmodel.ConfidenceMedium,
				Kind:       contextmodel.KindDerived,
				Status:     contextmodel.StatusActive,
				Evidence: []contextmodel.EvidenceRef{
					{EventID: "evt-tool-bash-ls"},
					{EventID: "evt-user-04"},
				},
			},
		},
		Constraints: []contextmodel.ContextItem{
			{
				ID:         "con-1",
				Summary:    "Must pass npm run build and npm run lint before the task is done.",
				Confidence: contextmodel.ConfidenceHigh,
				Kind:       contextmodel.KindObserved,
				Status:     contextmodel.StatusActive,
				Evidence: []contextmodel.EvidenceRef{
					{EventID: "evt-todo-6"},
				},
			},
		},
		BugHistory: []contextmodel.ContextItem{
			{
				ID:         "bug-1",
				Summary:    "A write tool call was blocked by an edit permission rule; the file was written after the rule was adjusted.",
				Confidence: contextmodel.ConfidenceMedium,
				Kind:       contextmodel.KindObserved,
				Status:     contextmodel.StatusResolved,
				Evidence: []contextmodel.EvidenceRef{
					{EventID: "evt-error-write-1"},
				},
			},
		},
		Relationships: []contextmodel.ContextItem{
			{
				ID:         "rel-1",
				Summary:    "useTaskFlow.ts hook owns the reducer and persistence and depends on types.ts data model.",
				Confidence: contextmodel.ConfidenceMedium,
				Kind:       contextmodel.KindDerived,
				Status:     contextmodel.StatusActive,
				Evidence: []contextmodel.EvidenceRef{
					{EventID: "evt-todo-2"},
					{EventID: "evt-tool-write-types"},
				},
			},
		},
		CurrentState: []contextmodel.ContextItem{
			{
				ID:         "state-1",
				Summary:    "TaskFlow compiles and lints cleanly after removing Vite demo assets.",
				Confidence: contextmodel.ConfidenceHigh,
				Kind:       contextmodel.KindObserved,
				Status:     contextmodel.StatusActive,
				Evidence: []contextmodel.EvidenceRef{
					{EventID: "evt-tool-bash-build"},
				},
			},
		},
		UnfinishedWork: []contextmodel.ContextItem{
			{
				ID:         "todo-1",
				Summary:    "No test suite exists yet for the storage module.",
				Confidence: contextmodel.ConfidenceHigh,
				Kind:       contextmodel.KindObserved,
				Status:     contextmodel.StatusActive,
				Evidence: []contextmodel.EvidenceRef{
					{EventID: "evt-user-05"},
				},
			},
		},
		UnresolvedQuestions: []contextmodel.ContextItem{
			{
				ID:         "q-1",
				Summary:    "Whether the task list should support due-date reminders is not decided.",
				Confidence: contextmodel.ConfidenceLow,
				Kind:       contextmodel.KindInferred,
				Status:     contextmodel.StatusUncertain,
				Evidence: []contextmodel.EvidenceRef{
					{EventID: "evt-reasoning-1"},
				},
			},
		},
		NextSteps: []contextmodel.ContextItem{
			{
				ID:         "next-1",
				Summary:    "Add unit tests for src/lib/storage.ts before extending the model.",
				Confidence: contextmodel.ConfidenceMedium,
				Kind:       contextmodel.KindDerived,
				Status:     contextmodel.StatusActive,
				Evidence: []contextmodel.EvidenceRef{
					{EventID: "evt-todo-0"},
					{EventID: "evt-user-05"},
				},
			},
		},
	}
}

// testOptions returns header options matching the example manifest.json
// (examples/.threadline/manifest.json).
func testOptions() []Option {
	return []Option{
		WithGeneratedFor("/home/laiba/Desktop/laiba/threadline-source-demo"),
		WithSourceSessionIDs([]string{"ses_005b7ef1affeB1j9B4qI0UFpYG"}),
		WithRepository(Repository{
			Path:     "/home/laiba/Desktop/laiba/threadline-source-demo",
			Worktree: "/home/laiba/Desktop/laiba/threadline-source-demo",
			VCS:      "git",
			Head:     "c4935eb",
		}),
		WithGeneratedAt("2026-08-13T19:45:00.000Z"),
	}
}

var sectionHeadingsTest = []string{
	"## Project Intent",
	"## Important Decisions",
	"## Discoveries",
	"## Constraints",
	"## Bug History",
	"## Important Relationships",
	"## Current State",
	"## Unfinished Work",
	"## Unresolved Questions",
	"## Next Steps",
}

func exportAll(t *testing.T, ex Exporter, dc *contextmodel.DevelopmentContext) map[Format]string {
	t.Helper()
	ctx := context.Background()
	out := make(map[Format]string, 3)
	for _, f := range []Format{FormatClipboard, FormatMarkdown, FormatJSON} {
		s, err := ex.Export(ctx, dc, f)
		if err != nil {
			t.Fatalf("Export(%s) error: %v", f, err)
		}
		if s == "" {
			t.Fatalf("Export(%s) returned empty artifact", f)
		}
		out[f] = s
	}
	return out
}

func TestExportMarkdown_ContainsAllTenSectionsInOrder(t *testing.T) {
	ex := New(testOptions()...)
	md := exportAll(t, ex, testContext())[FormatMarkdown]

	last := -1
	for _, heading := range sectionHeadingsTest {
		idx := strings.Index(md, heading)
		if idx < 0 {
			t.Errorf("markdown artifact missing section heading %q", heading)
			continue
		}
		if idx < last {
			t.Errorf("section heading %q appears out of order", heading)
		}
		last = idx
	}
}

func TestExportMarkdown_RendersItemDetails(t *testing.T) {
	ex := New(testOptions()...)
	md := exportAll(t, ex, testContext())[FormatMarkdown]

	cases := []struct {
		id       string
		summary  string
		details  string
		evidence []string
	}{
		{
			id:       "intent-1",
			summary:  "Build a task-management app called TaskFlow",
			details:  "(high, observed, active)",
			evidence: []string{"evt-user-01", "evt-user-02"},
		},
		{
			id:       "q-1",
			summary:  "Whether the task list should support due-date reminders is not decided.",
			details:  "(low, inferred, uncertain)",
			evidence: []string{"evt-reasoning-1"},
		},
	}
	for _, c := range cases {
		line := "- **" + c.id + "** " + c.details + " — " + c.summary
		if !strings.Contains(md, line) {
			t.Errorf("markdown artifact missing item line %q", line)
		}
		for _, ev := range c.evidence {
			if !strings.Contains(md, ev) {
				t.Errorf("markdown artifact missing evidence id %q for item %q", ev, c.id)
			}
		}
	}
}

func TestExportClipboard_MatchesMarkdown(t *testing.T) {
	ex := New(testOptions()...)
	out := exportAll(t, ex, testContext())
	if out[FormatClipboard] != out[FormatMarkdown] {
		t.Errorf("clipboard artifact differs from markdown artifact\nclipboard:\n%s\nmarkdown:\n%s", out[FormatClipboard], out[FormatMarkdown])
	}
}

func TestExportJSON_RoundTrips(t *testing.T) {
	ex := New(testOptions()...)
	dc := testContext()
	raw := exportAll(t, ex, dc)[FormatJSON]

	if !json.Valid([]byte(raw)) {
		t.Fatalf("json artifact is not valid JSON:\n%s", raw)
	}

	art, err := parseArtifactJSON([]byte(raw))
	if err != nil {
		t.Fatalf("parse json artifact: %v", err)
	}

	// Header: generated-for, source type, timestamp, schema version.
	if art.Header.GeneratedFor != "/home/laiba/Desktop/laiba/threadline-source-demo" {
		t.Errorf("header.generatedFor = %q", art.Header.GeneratedFor)
	}
	if art.Header.Source.Type != "opencode" {
		t.Errorf("header.source.type = %q, want opencode", art.Header.Source.Type)
	}
	if art.Header.GeneratedAt != "2026-08-13T19:45:00.000Z" {
		t.Errorf("header.generatedAt = %q", art.Header.GeneratedAt)
	}
	if art.Header.SchemaVersion != 1 {
		t.Errorf("header.schemaVersion = %d, want 1", art.Header.SchemaVersion)
	}
	if art.Header.Repository == nil || art.Header.Repository.VCS != "git" {
		t.Errorf("header.repository = %+v, want git repository", art.Header.Repository)
	}

	// Context round-trips through the frozen DevelopmentContext JSON tags.
	if !reflect.DeepEqual(dc, &art.Context) {
		t.Errorf("DevelopmentContext did not round-trip\ninput:  %+v\noutput: %+v", dc, &art.Context)
	}
}

func TestExport_NoRawHistoryText(t *testing.T) {
	dc := testContext()
	// Sanity: the sentinel stands in for raw transcript text that does not
	// belong to the validated context.
	for _, sec := range [][]contextmodel.ContextItem{
		dc.Intent, dc.Decisions, dc.Discoveries, dc.Constraints, dc.BugHistory,
		dc.Relationships, dc.CurrentState, dc.UnfinishedWork, dc.UnresolvedQuestions, dc.NextSteps,
	} {
		for _, it := range sec {
			if strings.Contains(it.Summary, sentinelRawTranscript) {
				t.Fatalf("fixture bug: summary contains sentinel")
			}
		}
	}

	ex := New(testOptions()...)
	out := exportAll(t, ex, dc)

	for _, f := range []Format{FormatClipboard, FormatMarkdown, FormatJSON} {
		if strings.Contains(out[f], sentinelRawTranscript) {
			t.Errorf("%s artifact leaked raw transcript text", f)
		}
	}

	// Evidence is referenced as event ids, not as content.
	if !strings.Contains(out[FormatMarkdown], "evt-user-01") {
		t.Errorf("markdown artifact should reference evidence ids")
	}
	if strings.Contains(out[FormatMarkdown], "evt-user-01") && strings.Contains(out[FormatMarkdown], sentinelRawTranscript) {
		t.Errorf("contradictory artifact state")
	}
}

func TestExport_EmptySectionsAreMarked(t *testing.T) {
	dc := &contextmodel.DevelopmentContext{}
	ex := New()
	md := exportAll(t, ex, dc)[FormatMarkdown]
	if strings.Count(md, "- _none recorded._") != 10 {
		t.Errorf("expected 10 empty-section placeholders, got %d", strings.Count(md, "- _none recorded._"))
	}
}

func TestExport_HeaderDefaults(t *testing.T) {
	ex := New()
	dc := testContext()
	out := exportAll(t, ex, dc)

	md := out[FormatMarkdown]
	for _, want := range []string{
		"- Source type: opencode",
		"- Schema version: 1",
		"- Generated for: Threadline analysis",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("markdown header missing %q", want)
		}
	}

	art, err := parseArtifactJSON([]byte(out[FormatJSON]))
	if err != nil {
		t.Fatalf("parse json artifact: %v", err)
	}
	if art.Header.Source.Type != "opencode" {
		t.Errorf("default source.type = %q, want opencode", art.Header.Source.Type)
	}
	if art.Header.SchemaVersion != 1 {
		t.Errorf("default schemaVersion = %d, want 1", art.Header.SchemaVersion)
	}
	if art.Header.GeneratedFor == "" {
		t.Errorf("default generatedFor should not be empty")
	}
	if art.Header.GeneratedAt == "" {
		t.Errorf("default generatedAt should not be empty")
	}
}

func TestExport_UnknownFormat(t *testing.T) {
	ex := New()
	s, err := ex.Export(context.Background(), testContext(), Format("pdf"))
	if !errors.Is(err, ErrUnknownFormat) {
		t.Fatalf("Export(pdf) error = %v, want ErrUnknownFormat", err)
	}
	if s != "" {
		t.Errorf("Export(pdf) = %q, want empty string on error", s)
	}
}

func TestExport_NilContext(t *testing.T) {
	ex := New()
	for _, f := range []Format{FormatClipboard, FormatMarkdown, FormatJSON} {
		s, err := ex.Export(context.Background(), nil, f)
		if !errors.Is(err, ErrNilContext) {
			t.Errorf("Export(%s, nil) error = %v, want ErrNilContext", f, err)
		}
		if s != "" {
			t.Errorf("Export(%s, nil) = %q, want empty string on error", f, s)
		}
	}
}
