package context

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"threadline/internal/history"
)

// ---------------------------------------------------------------------------
// Fixture: a TaskFlow-style session mirroring the real demo pattern
// (docs/architecture.md §8.7): user intent, decisions, bash commands,
// read/write/edit file operations, an error, a later correction, todos,
// questions, and next-step statements.
// ---------------------------------------------------------------------------

func taskFlowEvents() []history.HistoryEvent {
	events := []history.HistoryEvent{
		{ID: "e01", SessionID: "ses_taskflow", Source: history.SourceOpenCode, Actor: history.ActorUser, Type: history.EventMessage,
			Content: "Build a TaskFlow app: a task manager with projects, tasks, and priorities. Use React and Go."},
		{ID: "e02", SessionID: "ses_taskflow", Source: history.SourceOpenCode, Actor: history.ActorTool, Type: history.EventToolCall,
			Metadata: map[string]any{
				"tool": "bash", "callID": "call_1", "state": map[string]any{
					"status": "completed", "input": map[string]any{"command": "ls -la"}, "output": "main.go  frontend  backend",
				}},
		},
		{ID: "e03", SessionID: "ses_taskflow", Source: history.SourceOpenCode, Actor: history.ActorAgent, Type: history.EventReasoning,
			Content: "I should design the project structure before writing code."},
		{ID: "e04", SessionID: "ses_taskflow", Source: history.SourceOpenCode, Actor: history.ActorTool, Type: history.EventToolCall,
			Metadata: map[string]any{
				"tool": "read", "callID": "call_2", "state": map[string]any{
					"status": "completed", "input": map[string]any{"filePath": "backend/main.go"}, "output": "package main",
				}},
		},
		{ID: "e05", SessionID: "ses_taskflow", Source: history.SourceOpenCode, Actor: history.ActorTool, Type: history.EventToolCall,
			Metadata: map[string]any{
				"tool": "write", "callID": "call_3", "state": map[string]any{
					"status": "completed", "input": map[string]any{"filePath": "backend/tasks.go", "content": "package main"}, "output": "",
				}},
		},
		{ID: "e06", SessionID: "ses_taskflow", Source: history.SourceOpenCode, Actor: history.ActorAgent, Type: history.EventFileChange,
			Metadata: map[string]any{"hash": "h1", "files": []any{"backend/tasks.go"}}},
		{ID: "e07", SessionID: "ses_taskflow", Source: history.SourceOpenCode, Actor: history.ActorTool, Type: history.EventToolCall,
			Metadata: map[string]any{
				"tool": "write", "callID": "call_4", "state": map[string]any{
					"status": "completed", "input": map[string]any{"filePath": "frontend/App.tsx", "content": "export default App"}, "output": "",
				}},
		},
		{ID: "e08", SessionID: "ses_taskflow", Source: history.SourceOpenCode, Actor: history.ActorAgent, Type: history.EventFileChange,
			Metadata: map[string]any{"hash": "h2", "files": []any{"frontend/App.tsx"}}},
		{ID: "e09", SessionID: "ses_taskflow", Source: history.SourceOpenCode, Actor: history.ActorUser, Type: history.EventMessage,
			Content: "Use PostgreSQL for storage."},
		{ID: "e10", SessionID: "ses_taskflow", Source: history.SourceOpenCode, Actor: history.ActorTool, Type: history.EventToolCall,
			Metadata: map[string]any{
				"tool": "bash", "callID": "call_5", "state": map[string]any{
					"status": "completed", "input": map[string]any{"command": "npm install pg"}, "output": "added 1 package",
				}},
		},
		{ID: "e11", SessionID: "ses_taskflow", Source: history.SourceOpenCode, Actor: history.ActorSystem, Type: history.EventSession,
			Metadata: map[string]any{"kind": "step-finish", "reason": "stop"}},
		{ID: "e12", SessionID: "ses_taskflow", Source: history.SourceOpenCode, Actor: history.ActorTool, Type: history.EventError,
			Content:  "build failed: backend/tasks.go:14:9: undefined: Task",
			Metadata: map[string]any{"tool": "bash", "callID": "call_6", "input": map[string]any{"command": "go test ./..."}}},
		{ID: "e13", SessionID: "ses_taskflow", Source: history.SourceOpenCode, Actor: history.ActorTool, Type: history.EventToolCall,
			Metadata: map[string]any{
				"tool": "edit", "callID": "call_7", "state": map[string]any{
					"status": "completed", "input": map[string]any{"filePath": "backend/tasks.go"}, "output": "",
				}},
		},
		{ID: "e14", SessionID: "ses_taskflow", Source: history.SourceOpenCode, Actor: history.ActorAgent, Type: history.EventFileChange,
			Metadata: map[string]any{"hash": "h3", "files": []any{"backend/tasks.go"}}},
		{ID: "e15", SessionID: "ses_taskflow", Source: history.SourceOpenCode, Actor: history.ActorTool, Type: history.EventToolCall,
			Metadata: map[string]any{
				"tool": "bash", "callID": "call_8", "state": map[string]any{
					"status": "completed", "input": map[string]any{"command": "go test ./..."}, "output": "ok",
				}},
		},
		{ID: "e16", SessionID: "ses_taskflow", Source: history.SourceOpenCode, Actor: history.ActorUser, Type: history.EventMessage,
			Content: "Actually, use SQLite instead of PostgreSQL."},
		{ID: "e17", SessionID: "ses_taskflow", Source: history.SourceOpenCode, Actor: history.ActorAgent, Type: history.EventMessage,
			Content: "Switching to SQLite. Removing pg dependency."},
		{ID: "e18", SessionID: "ses_taskflow", Source: history.SourceOpenCode, Actor: history.ActorTool, Type: history.EventToolCall,
			Metadata: map[string]any{
				"tool": "bash", "callID": "call_9", "state": map[string]any{
					"status": "completed", "input": map[string]any{"command": "go get modernc.org/sqlite"}, "output": "",
				}},
		},
		{ID: "e19", SessionID: "ses_taskflow", Source: history.SourceOpenCode, Actor: history.ActorAgent, Type: history.EventFileChange,
			Metadata: map[string]any{"hash": "h4", "files": []any{"backend/tasks.go", "backend/db.go"}}},
		{ID: "e20", SessionID: "ses_taskflow", Source: history.SourceOpenCode, Actor: history.ActorTool, Type: history.EventToolCall,
			Metadata: map[string]any{
				"tool": "todowrite", "callID": "call_10", "state": map[string]any{
					"status": "completed", "input": map[string]any{"todos": []any{
						map[string]any{"content": "Set up project scaffold", "status": "completed", "priority": "high"},
						map[string]any{"content": "Add API routes", "status": "pending", "priority": "medium"},
					}},
				}},
		},
		{ID: "e21", SessionID: "ses_taskflow", Source: history.SourceOpenCode, Actor: history.ActorAgent, Type: history.EventMessage,
			Content: "Next I'll add the project model and API routes."},
		{ID: "e22", SessionID: "ses_taskflow", Source: history.SourceOpenCode, Actor: history.ActorUser, Type: history.EventMessage,
			Content: "How does the frontend talk to the backend?"},
		{ID: "e23", SessionID: "ses_taskflow", Source: history.SourceOpenCode, Actor: history.ActorAgent, Type: history.EventMessage,
			Content: "Not sure yet, need to check the API client."},
		{ID: "e24", SessionID: "ses_taskflow", Source: history.SourceOpenCode, Actor: history.ActorUser, Type: history.EventMessage,
			Content: "Keep the app offline-first; no external services."},
		{ID: "e25", SessionID: "ses_taskflow", Source: history.SourceOpenCode, Actor: history.ActorAgent, Type: history.EventMessage,
			Content: "Found that the project has no API client yet."},
	}
	return events
}

func validEventIDs(events []history.HistoryEvent) map[string]bool {
	ids := map[string]bool{}
	for _, ev := range events {
		ids[ev.ID] = true
	}
	return ids
}

// assertValidItems enforces the acceptance invariant: every item has
// non-empty evidence pointing at real event ids and valid enum values.
func assertValidItems(t *testing.T, dc *DevelopmentContext, events []history.HistoryEvent) {
	t.Helper()
	ids := validEventIDs(events)
	all := allSections(dc)
	for i, section := range sectionNames {
		for _, it := range *all[i] {
			if it.ID == "" {
				t.Errorf("%s item has empty id", section)
			}
			if it.Summary == "" {
				t.Errorf("%s item %s has empty summary", section, it.ID)
			}
			if len(it.Evidence) == 0 {
				t.Errorf("%s item %s has no evidence", section, it.ID)
			}
			for _, ref := range it.Evidence {
				if !ids[ref.EventID] {
					t.Errorf("%s item %s references unknown event %q", section, it.ID, ref.EventID)
				}
			}
			switch it.Confidence {
			case ConfidenceHigh, ConfidenceMedium, ConfidenceLow:
			default:
				t.Errorf("%s item %s has invalid confidence %q", section, it.ID, it.Confidence)
			}
			switch it.Status {
			case StatusActive, StatusResolved, StatusUncertain:
			default:
				t.Errorf("%s item %s has invalid status %q", section, it.ID, it.Status)
			}
			switch it.Kind {
			case KindObserved, KindDerived, KindInferred:
			default:
				t.Errorf("%s item %s has invalid kind %q", section, it.ID, it.Kind)
			}
			// Inferred items must carry the lowest confidence.
			if it.Kind == KindInferred && it.Confidence != ConfidenceLow {
				t.Errorf("%s item %s is inferred but has confidence %q", section, it.ID, it.Confidence)
			}
		}
	}
}

func findItem(section []ContextItem, needle string) *ContextItem {
	for i := range section {
		if strings.Contains(strings.ToLower(section[i].Summary), strings.ToLower(needle)) {
			return &section[i]
		}
	}
	return nil
}

// ---------------------------------------------------------------------------
// Main fixture test
// ---------------------------------------------------------------------------

func TestAnalyzeTaskFlowFixture(t *testing.T) {
	events := taskFlowEvents()
	ext := NewHeuristicExtractor(nil)
	dc, err := ext.Analyze(context.Background(), "ses_taskflow", events)
	if err != nil {
		t.Fatalf("Analyze failed: %v", err)
	}

	assertValidItems(t, dc, events)

	// Intent: the initial user message, directly evidenced, active.
	if len(dc.Intent) == 0 {
		t.Fatal("no intent items produced")
	}
	intent := dc.Intent[0]
	if !strings.Contains(intent.Summary, "TaskFlow") {
		t.Errorf("intent summary %q does not mention TaskFlow", intent.Summary)
	}
	if !hasRef(intent.Evidence, "e01") {
		t.Errorf("primary intent does not reference e01: %+v", intent.Evidence)
	}
	if intent.Status != StatusActive || intent.Kind != KindObserved || intent.Confidence != ConfidenceHigh {
		t.Errorf("primary intent should be observed/high/active, got %s/%s/%s", intent.Kind, intent.Confidence, intent.Status)
	}

	// Decisions: PostgreSQL was chosen then contradicted -> resolved.
	pg := findItem(dc.Decisions, "PostgreSQL")
	if pg == nil {
		t.Fatal("no PostgreSQL decision found")
	}
	if pg.Status != StatusResolved {
		t.Errorf("PostgreSQL decision should be resolved after the SQLite correction, got %s", pg.Status)
	}
	if !hasRef(pg.Evidence, "e09") || !hasRef(pg.Evidence, "e16") {
		t.Errorf("PostgreSQL decision evidence should include e09 and e16, got %+v", pg.Evidence)
	}

	// The pg dependency was removed -> resolved.
	pgDep := findItem(dc.Decisions, "Added dependency pg")
	if pgDep == nil {
		t.Fatal("no pg dependency decision found")
	}
	if pgDep.Status != StatusResolved {
		t.Errorf("pg dependency should be resolved after removal, got %s", pgDep.Status)
	}

	// SQLite decisions survive as current context.
	sqlite := findItem(dc.Decisions, "SQLite")
	if sqlite == nil {
		t.Fatal("no SQLite decision found")
	}
	if sqlite.Status != StatusActive {
		t.Errorf("SQLite decision should be active, got %s", sqlite.Status)
	}
	modernc := findItem(dc.Decisions, "modernc.org/sqlite")
	if modernc == nil || modernc.Status != StatusActive {
		t.Errorf("modernc.org/sqlite dependency should be active, got %+v", modernc)
	}

	// The React/Go stack decision from the opening message.
	stack := findItem(dc.Decisions, "React and Go")
	if stack == nil {
		t.Errorf("expected a decision mentioning React and Go, decisions: %+v", summaries(dc.Decisions))
	}

	// BugHistory: the compile error was encountered and then resolved.
	if len(dc.BugHistory) == 0 {
		t.Fatal("no bug history items produced")
	}
	bug := dc.BugHistory[0]
	if !strings.Contains(bug.Summary, "undefined: Task") {
		t.Errorf("bug summary %q does not describe the compile error", bug.Summary)
	}
	if bug.Status != StatusResolved {
		t.Errorf("compile bug should be resolved after the fix, got %s", bug.Status)
	}
	if !hasRef(bug.Evidence, "e12") {
		t.Errorf("bug evidence should reference the error event e12, got %+v", bug.Evidence)
	}
	if !hasRef(bug.Evidence, "e13") {
		t.Errorf("bug evidence should reference the fix event e13, got %+v", bug.Evidence)
	}

	// Discoveries: file inspection and agent findings, all evidenced.
	if findItem(dc.Discoveries, "backend/main.go") == nil {
		t.Errorf("expected a discovery about backend/main.go, got %+v", summaries(dc.Discoveries))
	}
	if findItem(dc.Discoveries, "no API client") == nil {
		t.Errorf("expected the agent's discovery about the API client, got %+v", summaries(dc.Discoveries))
	}

	// Constraints: the offline-first user requirement.
	if findItem(dc.Constraints, "offline-first") == nil {
		t.Errorf("expected the offline-first constraint, got %+v", summaries(dc.Constraints))
	}

	// Relationships: tasks.go and db.go changed in one patch.
	if findItem(dc.Relationships, "backend/tasks.go") == nil ||
		findItem(dc.Relationships, "backend/db.go") == nil {
		t.Errorf("expected co-change relationship for tasks.go/db.go, got %+v", summaries(dc.Relationships))
	}

	// CurrentState: modified files, the last test result, and the todo done.
	if findItem(dc.CurrentState, "backend/tasks.go") == nil {
		t.Errorf("expected currentState to mention backend/tasks.go, got %+v", summaries(dc.CurrentState))
	}
	if findItem(dc.CurrentState, "passed") == nil {
		t.Errorf("expected currentState to mention the passing test run, got %+v", summaries(dc.CurrentState))
	}
	if findItem(dc.CurrentState, "Set up project scaffold") == nil {
		t.Errorf("expected the completed todo in currentState, got %+v", summaries(dc.CurrentState))
	}

	// UnfinishedWork: the pending todo.
	if findItem(dc.UnfinishedWork, "Add API routes") == nil {
		t.Errorf("expected the pending todo in unfinishedWork, got %+v", summaries(dc.UnfinishedWork))
	}

	// UnresolvedQuestions: the user question is recorded as uncertain.
	q := findItem(dc.UnresolvedQuestions, "frontend talk to the backend")
	if q == nil {
		t.Fatalf("expected the frontend/backend question, got %+v", summaries(dc.UnresolvedQuestions))
	}
	if q.Status != StatusUncertain {
		t.Errorf("unanswered question should be uncertain, got %s", q.Status)
	}

	// NextSteps: the agent's own plan plus a derived todo step.
	if findItem(dc.NextSteps, "project model and API routes") == nil {
		t.Errorf("expected the agent's planned next step, got %+v", summaries(dc.NextSteps))
	}
	if findItem(dc.NextSteps, "Add API routes") == nil {
		t.Errorf("expected a derived next step for the remaining todo, got %+v", summaries(dc.NextSteps))
	}

	// Nothing fabricated: no file that was never touched, no made-up stack.
	allSummaries := joinSummaries(dc)
	for _, banned := range []string{"phantom.go", "MySQL", "Redis", "kafka", "aws"} {
		if strings.Contains(strings.ToLower(allSummaries), strings.ToLower(banned)) {
			t.Errorf("context contains fabricated content %q", banned)
		}
	}
}

// ---------------------------------------------------------------------------
// Edge cases and model-rule tests
// ---------------------------------------------------------------------------

func TestAnalyzeEmptyStream(t *testing.T) {
	ext := NewHeuristicExtractor(nil)
	dc, err := ext.Analyze(context.Background(), "ses_empty", nil)
	if err != nil {
		t.Fatalf("Analyze on empty stream failed: %v", err)
	}
	for i, section := range sectionNames {
		if len(*allSections(dc)[i]) != 0 {
			t.Errorf("%s should be empty for an empty stream, got %d items", section, len(*allSections(dc)[i]))
		}
	}
}

func TestNoIntentWithoutUserMessages(t *testing.T) {
	events := []history.HistoryEvent{
		{ID: "t1", SessionID: "s", Source: history.SourceOpenCode, Actor: history.ActorTool, Type: history.EventToolCall,
			Metadata: map[string]any{"tool": "bash", "state": map[string]any{"status": "completed", "input": map[string]any{"command": "ls"}}}},
		{ID: "t2", SessionID: "s", Source: history.SourceOpenCode, Actor: history.ActorAgent, Type: history.EventMessage,
			Content: "I will set up the project."},
	}
	ext := NewHeuristicExtractor(nil)
	dc, err := ext.Analyze(context.Background(), "s", events)
	if err != nil {
		t.Fatalf("Analyze failed: %v", err)
	}
	if len(dc.Intent) != 0 {
		t.Errorf("intent must not be fabricated without user evidence, got %+v", summaries(dc.Intent))
	}
}

func TestIntentRedefinition(t *testing.T) {
	events := []history.HistoryEvent{
		{ID: "r1", SessionID: "s", Source: history.SourceOpenCode, Actor: history.ActorUser, Type: history.EventMessage,
			Content: "Build a chat app."},
		{ID: "r2", SessionID: "s", Source: history.SourceOpenCode, Actor: history.ActorUser, Type: history.EventMessage,
			Content: "Change of plans, actually build a todo app instead."},
	}
	ext := NewHeuristicExtractor(nil)
	dc, err := ext.Analyze(context.Background(), "s", events)
	if err != nil {
		t.Fatalf("Analyze failed: %v", err)
	}
	if len(dc.Intent) != 2 {
		t.Fatalf("expected two intent items, got %+v", summaries(dc.Intent))
	}
	if dc.Intent[0].Status != StatusResolved {
		t.Errorf("superseded intent should be resolved, got %s", dc.Intent[0].Status)
	}
	if dc.Intent[1].Status != StatusActive || !strings.Contains(dc.Intent[1].Summary, "todo app") {
		t.Errorf("new intent should be active and mention the todo app, got %s / %q", dc.Intent[1].Status, dc.Intent[1].Summary)
	}
}

func TestDecisionNotContradictedByConfirmation(t *testing.T) {
	// A later message that confirms a decision (rather than negating it)
	// must not retire it.
	events := []history.HistoryEvent{
		{ID: "c1", SessionID: "s", Source: history.SourceOpenCode, Actor: history.ActorUser, Type: history.EventMessage,
			Content: "Use SQLite for storage."},
		{ID: "c2", SessionID: "s", Source: history.SourceOpenCode, Actor: history.ActorAgent, Type: history.EventMessage,
			Content: "Switching the storage layer to SQLite now."},
	}
	ext := NewHeuristicExtractor(nil)
	dc, err := ext.Analyze(context.Background(), "s", events)
	if err != nil {
		t.Fatalf("Analyze failed: %v", err)
	}
	for _, it := range dc.Decisions {
		if it.Status != StatusActive {
			t.Errorf("decision %q should stay active under confirmation, got %s", it.Summary, it.Status)
		}
	}
}

func TestEvidenceValidation(t *testing.T) {
	events := []history.HistoryEvent{
		{ID: "v1", SessionID: "s", Source: history.SourceOpenCode, Actor: history.ActorUser, Type: history.EventMessage, Content: "hello"},
		{ID: "v2", SessionID: "s", Source: history.SourceOpenCode, Actor: history.ActorUser, Type: history.EventMessage, Content: "world"},
	}
	dc := &DevelopmentContext{
		Intent: []ContextItem{
			{ID: "bad", Summary: "no evidence", Evidence: []EvidenceRef{}, Status: StatusActive, Kind: KindObserved},
			{ID: "ghost", Summary: "ghost ref", Evidence: []EvidenceRef{{EventID: "nope", Description: "missing"}}, Status: StatusActive, Kind: KindObserved},
			{ID: "mixed", Summary: "mixed refs", Evidence: []EvidenceRef{{EventID: "v1"}, {EventID: "nope"}}, Status: StatusActive, Kind: KindObserved},
			{ID: "good", Summary: "valid ref", Evidence: []EvidenceRef{{EventID: "v2"}}, Status: StatusActive, Kind: KindObserved},
		},
	}
	validateEvidence(dc, events)
	if len(dc.Intent) != 2 {
		t.Fatalf("expected 2 valid items after validation, got %+v", dc.Intent)
	}
	if dc.Intent[0].ID != "mixed" {
		t.Errorf("expected mixed item first, got %s", dc.Intent[0].ID)
	}
	if len(dc.Intent[0].Evidence) != 1 || dc.Intent[0].Evidence[0].EventID != "v1" {
		t.Errorf("mixed item should keep only the valid ref, got %+v", dc.Intent[0].Evidence)
	}
	if dc.Intent[1].ID != "good" {
		t.Errorf("expected good item second, got %s", dc.Intent[1].ID)
	}
}

// ---------------------------------------------------------------------------
// Provider abstraction tests
// ---------------------------------------------------------------------------

type staticProvider struct {
	err      error
	response SummarizeResponse
	calls    int
	lastReq  SummarizeRequest
	reqs     []SummarizeRequest
}

func (p *staticProvider) Summarize(req SummarizeRequest) (SummarizeResponse, error) {
	p.calls++
	p.lastReq = req
	p.reqs = append(p.reqs, req)
	if p.err != nil {
		return SummarizeResponse{}, p.err
	}
	return p.response, nil
}

func TestNoopProviderFallsBackToHeuristics(t *testing.T) {
	events := taskFlowEvents()

	plain := NewHeuristicExtractor(nil)
	dcPlain, err := plain.Analyze(context.Background(), "ses_taskflow", events)
	if err != nil {
		t.Fatalf("Analyze failed: %v", err)
	}

	noop := NewHeuristicExtractor(NoopProvider{})
	dcNoop, err := noop.Analyze(context.Background(), "ses_taskflow", events)
	if err != nil {
		t.Fatalf("Analyze with NoopProvider failed: %v", err)
	}

	if !sameContext(dcPlain, dcNoop) {
		t.Error("NoopProvider must produce the identical heuristic context (fallback path)")
	}
}

func TestFailingProviderFallsBack(t *testing.T) {
	events := taskFlowEvents()
	fail := &staticProvider{err: errors.New("boom")}
	ext := NewHeuristicExtractor(fail)
	dc, err := ext.Analyze(context.Background(), "ses_taskflow", events)
	if err != nil {
		t.Fatalf("Analyze must not fail when the provider errors: %v", err)
	}
	if fail.calls == 0 {
		t.Error("provider should have been consulted before falling back")
	}
	if len(dc.Intent) == 0 || !strings.Contains(dc.Intent[0].Summary, "TaskFlow") {
		t.Errorf("heuristic summaries must survive provider failure, got %+v", summaries(dc.Intent))
	}
	assertValidItems(t, dc, events)
}

func TestSuccessfulProviderRefinesSummaries(t *testing.T) {
	events := taskFlowEvents()
	ok := &staticProvider{response: SummarizeResponse{Summary: "Refined by AI."}}
	ext := NewHeuristicExtractor(ok)
	dc, err := ext.Analyze(context.Background(), "ses_taskflow", events)
	if err != nil {
		t.Fatalf("Analyze failed: %v", err)
	}
	if ok.calls == 0 {
		t.Error("provider should have been consulted")
	}
	if ok.lastReq.SessionID != "ses_taskflow" {
		t.Errorf("provider request should carry the session id, got %q", ok.lastReq.SessionID)
	}
	foundEvidence := false
	for _, req := range ok.reqs {
		if strings.Contains(req.Context, "e01") {
			foundEvidence = true
			break
		}
	}
	if !foundEvidence {
		t.Errorf("provider requests should include evidence material, got %q", ok.lastReq.Context)
	}
	// The first intent item is refined but keeps its evidence/kind/status.
	intent := dc.Intent[0]
	if intent.Summary != "Refined by AI." {
		t.Errorf("expected provider-refined summary, got %q", intent.Summary)
	}
	if intent.Kind != KindObserved || len(intent.Evidence) == 0 {
		t.Errorf("refinement must not alter kind or evidence, got %s / %+v", intent.Kind, intent.Evidence)
	}
	assertValidItems(t, dc, events)
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func hasRef(refs []EvidenceRef, id string) bool {
	for _, r := range refs {
		if r.EventID == id {
			return true
		}
	}
	return false
}

func summaries(items []ContextItem) []string {
	out := make([]string, len(items))
	for i, it := range items {
		out[i] = it.Summary
	}
	return out
}

func joinSummaries(dc *DevelopmentContext) string {
	var b strings.Builder
	for _, section := range allSections(dc) {
		for _, it := range *section {
			b.WriteString(it.Summary)
			b.WriteString(" ")
		}
	}
	return b.String()
}

func sameContext(a, b *DevelopmentContext) bool {
	aJSON, _ := json.Marshal(a)
	bJSON, _ := json.Marshal(b)
	return string(aJSON) == string(bJSON)
}
