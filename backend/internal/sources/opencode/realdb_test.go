package opencode

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"threadline/internal/discovery"
	"threadline/internal/history"
)

// realDBPath is the standard OpenCode store location on this machine
// (docs/architecture.md §8.7). These tests exercise the adapter against the
// real store and skip when it is not present.
const realDBPath = "/home/laiba/.local/share/opencode/opencode.db"

// demoRepo is the demo repository with real OpenCode sessions (§8.7).
const demoRepo = "/home/laiba/Desktop/laiba/threadline-source-demo"

// demoSessions maps demo session titles to their verified
// message/part/todo counts (§8.7).
var demoSessions = []struct {
	title string
	msg   int
	part  int
	todo  int
}{
	{"TaskFlow project architecture proposal", 31, 130, 7},
	{"Dashboard shell for Vite React project", 129, 611, 11},
}

func realSource(t *testing.T) *Source {
	t.Helper()
	if _, err := os.Stat(realDBPath); err != nil {
		t.Skipf("real OpenCode store not present at %s: %v", realDBPath, err)
	}
	src, err := New(realDBPath)
	if err != nil {
		t.Fatalf("New(%s): %v", realDBPath, err)
	}
	return src.(*Source)
}

func TestRealDB_InspectAndDiscoverDemo(t *testing.T) {
	src := realSource(t)
	ctx := context.Background()

	repos, err := src.Inspect(ctx, demoRepo)
	if err != nil {
		t.Fatalf("Inspect(%s): %v", demoRepo, err)
	}
	if len(repos) != 2 {
		t.Fatalf("Inspect(%s) = %d repos, want 2 (the two demo projects): %+v",
			demoRepo, len(repos), repos)
	}
	seen := map[string]bool{}
	for _, r := range repos {
		seen[r.ID] = true
		if r.Worktree != demoRepo {
			t.Errorf("repo %s worktree = %q, want %s", r.ID, r.Worktree, demoRepo)
		}
		if r.VCS != "git" {
			t.Errorf("repo %s vcs = %q, want git", r.ID, r.VCS)
		}
		if len(r.Directories) == 0 {
			t.Errorf("repo %s has no project_directory rows", r.ID)
		}
	}

	// Discover (per the directory-membership rule) returns both demo
	// sessions with the documented counts.
	sessions, err := src.Discover(ctx, repos[0])
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if len(sessions) != 2 {
		t.Fatalf("Discover = %d sessions, want 2: %+v", len(sessions), sessions)
	}
	byTitle := map[string]map[string]int{}
	for _, s := range sessions {
		byTitle[s.Title] = map[string]int{
			"msg": s.MessageCount, "part": s.PartCount, "todo": s.TodoCount,
		}
		if s.ID == "" || s.Directory == "" {
			t.Errorf("session %q missing id/directory", s.Title)
		}
		if s.Agent != "build" || s.Version == "" {
			t.Errorf("session %q agent/version = %q/%q", s.Title, s.Agent, s.Version)
		}
		if s.TimeCreated <= 0 || s.TimeUpdated < s.TimeCreated {
			t.Errorf("session %q times = %d/%d", s.Title, s.TimeCreated, s.TimeUpdated)
		}
	}
	for _, want := range demoSessions {
		got, ok := byTitle[want.title]
		if !ok {
			t.Errorf("missing demo session %q (have %v)", want.title, byTitle)
			continue
		}
		if got["msg"] != want.msg || got["part"] != want.part || got["todo"] != want.todo {
			t.Errorf("session %q counts = %d/%d/%d, want %d/%d/%d",
				want.title, got["msg"], got["part"], got["todo"],
				want.msg, want.part, want.todo)
		}
	}
}

func TestRealDB_ReadSessionDemo(t *testing.T) {
	src := realSource(t)
	ctx := context.Background()

	// Resolve the two demo session ids via discovery.
	repos, err := src.Inspect(ctx, demoRepo)
	if err != nil {
		t.Fatalf("Inspect: %v", err)
	}
	sessions, err := src.Discover(ctx, repos[0])
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if len(sessions) != 2 {
		t.Fatalf("want 2 demo sessions, got %d", len(sessions))
	}

	// Expected canonical event counts: one per known part row, plus the
	// §8.5 fallback for user messages with no text parts. The Dashboard
	// session contains the compaction user message, which emits one fallback
	// event; the TaskFlow session has none.
	expectEvents := map[string]int{
		"TaskFlow project architecture proposal": 130,
		"Dashboard shell for Vite React project": 612,
	}
	for _, s := range sessions {
		events, report, err := src.ReadSessionWithReport(ctx, s.ID)
		if err != nil {
			t.Fatalf("ReadSession(%s): %v", s.ID, err)
		}
		want, ok := expectEvents[s.Title]
		if !ok {
			t.Errorf("unexpected session %q", s.Title)
			continue
		}
		if len(events) != want {
			t.Errorf("session %q events = %d, want %d", s.Title, len(events), want)
		}
		if len(report.SkippedRows) != 0 {
			t.Errorf("session %q skipped %d rows: %+v", s.Title, len(report.SkippedRows), report.SkippedRows)
		}
		assertWellFormedEvents(t, s.Title, events)
	}
}

// assertWellFormedEvents checks invariants every canonical event must hold.
func assertWellFormedEvents(t *testing.T, label string, events []history.HistoryEvent) {
	t.Helper()
	ids := map[string]bool{}
	var last int64 = -1
	for _, e := range events {
		if e.ID == "" {
			t.Errorf("%s: empty event id", label)
		}
		if ids[e.ID] {
			t.Errorf("%s: duplicate event id %q", label, e.ID)
		}
		ids[e.ID] = true
		if e.SessionID == "" || e.Source != history.SourceOpenCode {
			t.Errorf("%s: event %s bad session/source (%q/%q)", label, e.ID, e.SessionID, e.Source)
		}
		ts, err := time.Parse(isoLayout, e.Timestamp)
		if err != nil {
			t.Errorf("%s: event %s bad timestamp %q: %v", label, e.ID, e.Timestamp, err)
			continue
		}
		if ts.UnixMilli() < last {
			t.Errorf("%s: events out of chronological order at %s", label, e.ID)
		}
		last = ts.UnixMilli()
		switch e.Type {
		case history.EventMessage, history.EventReasoning, history.EventToolCall,
			history.EventFileChange, history.EventError, history.EventSession:
		default:
			t.Errorf("%s: event %s invalid type %q", label, e.ID, e.Type)
		}
	}
}

func TestRealDB_ReadSessionUnknown(t *testing.T) {
	src := realSource(t)
	_, err := src.ReadSession(context.Background(), "ses_does_not_exist")
	if err != ErrSessionNotFound {
		t.Fatalf("err = %v, want ErrSessionNotFound", err)
	}
}

func TestRealDB_RepoWithoutSessions(t *testing.T) {
	src := realSource(t)
	ctx := context.Background()

	// Inspect the demo repo and Discover with only the worktree path but no
	// matching sessions is the empty case: use a path with no OpenCode
	// projects (a throwaway directory is not needed; an unmatched path
	// returns zero repositories and zero sessions).
	repos, err := src.Inspect(ctx, filepath.Join(demoRepo, "no-such-project"))
	if err != nil {
		t.Fatalf("Inspect: %v", err)
	}
	// A nonexistent subpath still resolves to a path inside the worktree, so
	// the demo projects match; discovering for an unrelated repo must be
	// empty and not an error.
	sessions, err := src.Discover(ctx, discovery.Repository{ID: "unrelated", Worktree: "/tmp/threadline-empty-repo"})
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if sessions == nil || len(sessions) != 0 {
		t.Errorf("Discover(unrelated) = %#v, want explicit empty slice", sessions)
	}
	_ = repos
}

func TestRealDB_ThreadlineRepo(t *testing.T) {
	// The Threadline repo project records AO git worktrees as
	// project_directory rows; sessions in those worktrees must be discovered.
	threadlineRepo := "/home/laiba/Desktop/laiba/Threadline"
	if _, err := os.Stat(threadlineRepo); err != nil {
		t.Skipf("Threadline repo not present: %v", err)
	}
	src := realSource(t)
	ctx := context.Background()

	repos, err := src.Inspect(ctx, threadlineRepo)
	if err != nil {
		t.Fatalf("Inspect: %v", err)
	}
	var hasWorktrees bool
	for _, r := range repos {
		for _, d := range r.Directories {
			if filepath.Base(d) == "threadline-orchestrator" {
				hasWorktrees = true
			}
		}
	}
	if !hasWorktrees {
		t.Fatalf("expected the Threadline project to record git_worktree directories, got %+v", repos)
	}
	if len(repos) != 1 {
		t.Fatalf("Inspect(Threadline) = %d repos, want 1: %+v", len(repos), repos)
	}
	sessions, err := src.Discover(ctx, repos[0])
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if len(sessions) == 0 {
		t.Fatal("expected worktree sessions for the Threadline repo, got none")
	}
	for _, s := range sessions {
		if s.MessageCount == 0 {
			t.Errorf("session %q has no messages", s.Title)
		}
	}
}
