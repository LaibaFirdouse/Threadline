package opencode

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"threadline/internal/discovery"
	"threadline/internal/history"

	_ "modernc.org/sqlite"
)

// buildFixtureDB creates a minimal OpenCode v2 schema in dir and returns the
// database path. Only the columns the adapter reads are created. The fixture
// mirrors the verified real-store shapes from docs/architecture.md §8.
func buildFixtureDB(t *testing.T, dir string) string {
	t.Helper()
	dbPath := filepath.Join(dir, "opencode.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open fixture db: %v", err)
	}
	defer db.Close()

	stmts := []string{
		`CREATE TABLE project (id TEXT, worktree TEXT, vcs TEXT, name TEXT)`,
		`CREATE TABLE project_directory (project_id TEXT, directory TEXT, type TEXT, strategy TEXT)`,
		`CREATE TABLE session (
			id TEXT, project_id TEXT, directory TEXT, path TEXT, title TEXT,
			agent TEXT, model TEXT, version TEXT,
			time_created INTEGER, time_updated INTEGER, time_archived INTEGER)`,
		`CREATE TABLE message (
			id TEXT, session_id TEXT, time_created INTEGER, time_updated INTEGER, data TEXT)`,
		`CREATE TABLE part (
			id TEXT, message_id TEXT, session_id TEXT,
			time_created INTEGER, time_updated INTEGER, data TEXT)`,
		`CREATE TABLE todo (session_id TEXT, content TEXT, status TEXT, priority TEXT, position INTEGER)`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			t.Fatalf("create fixture table: %v", err)
		}
	}
	// The adapter never reads them, but the real store has these too; keeping
	// them empty guards against accidental use.
	if _, err := db.Exec(`CREATE TABLE session_message (session_id TEXT)`); err != nil {
		t.Fatalf("create session_message: %v", err)
	}
	if _, err := db.Exec(`CREATE TABLE session_input (session_id TEXT)`); err != nil {
		t.Fatalf("create session_input: %v", err)
	}
	return dbPath
}

// fixturePath is a stable fake repo path used by discovery fixtures. The real
// filesystem is irrelevant because the adapter resolves paths canonically and
// falls back to cleaned paths when the path does not exist.
const fixtureRepo = "/fixture/work/repo"

func insertFixtureData(t *testing.T, dbPath string) {
	t.Helper()
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open fixture db for inserts: %v", err)
	}
	defer db.Close()

	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := db.Exec(q, args...); err != nil {
			t.Fatalf("fixture insert %q: %v", q, err)
		}
	}

	// Projects: two share the same worktree (ambiguity), one is unrelated,
	// one is the catch-all global project.
	exec(`INSERT INTO project VALUES ('proj_demo', ?, 'git', NULL)`, fixtureRepo)
	exec(`INSERT INTO project VALUES ('proj_demo2', ?, 'git', NULL)`, fixtureRepo)
	exec(`INSERT INTO project VALUES ('proj_other', '/fixture/work/other', 'git', NULL)`)
	exec(`INSERT INTO project VALUES ('proj_nosessions', '/fixture/work/empty', 'git', NULL)`)
	exec(`INSERT INTO project VALUES ('proj_row', '/fixture/work/elsewhere', 'git', NULL)`)
	exec(`INSERT INTO project VALUES ('global', '/', NULL, NULL)`)
	exec(`INSERT INTO project_directory VALUES ('proj_demo', ?, NULL, NULL)`, fixtureRepo)
	exec(`INSERT INTO project_directory VALUES ('proj_demo2', ?, NULL, NULL)`, fixtureRepo)
	exec(`INSERT INTO project_directory VALUES ('proj_demo', '/fixture/work/repo/sub', NULL, NULL)`)
	// proj_row only associates with /fixture/work/repo/sub via a directory row;
	// its worktree is elsewhere. It proves directory-row matching.
	exec(`INSERT INTO project_directory VALUES ('proj_row', '/fixture/work/repo/sub', NULL, NULL)`)

	// Sessions.
	exec(`INSERT INTO session VALUES ('ses_demo', 'proj_demo', ?, '', 'Demo session', 'build',
		'{"id":"big-pickle","providerID":"opencode"}', '1.18.16', 1000, 2000, NULL)`, fixtureRepo)
	exec(`INSERT INTO session VALUES ('ses_demo2', 'proj_demo2', ?, '', 'Demo session two', 'build',
		'{"id":"big-pickle","providerID":"opencode"}', '1.18.16', 3000, 4000, NULL)`, fixtureRepo)
	exec(`INSERT INTO session VALUES ('ses_other', 'proj_other', '/fixture/work/other', '', 'Other', 'build',
		'{}', '1.18.16', 5000, 6000, NULL)`)
	exec(`INSERT INTO session VALUES ('ses_archived', 'proj_demo', ?, '', 'Archived', 'build',
		'{}', '1.18.16', 7000, 8000, 9000)`, fixtureRepo)
	exec(`INSERT INTO session VALUES ('ses_global', 'global', '/home/laiba', '', 'Greeting', 'build',
		'{}', '1.18.16', 10000, 11000, NULL)`)

	// Todos for ses_demo.
	exec(`INSERT INTO todo VALUES ('ses_demo', 'do the thing', 'completed', 'high', 0)`)

	// Messages of ses_demo.
	exec(`INSERT INTO message VALUES ('msg_user_hi', 'ses_demo', 1100, 1100, ?)`,
		`{"role":"user","time":{"created":1100},"agent":"build","model":{"providerID":"opencode","modelID":"big-pickle"},"summary":{"diffs":[]}}`)
	exec(`INSERT INTO message VALUES ('msg_asst', 'ses_demo', 1200, 1300, ?)`,
		`{"parentID":"msg_user_hi","role":"assistant","mode":"build","agent":"build","path":{"cwd":"/fixture/work/repo","root":"/fixture/work/repo"},"cost":0,"tokens":{"total":1,"input":1,"output":0,"reasoning":0,"cache":{"write":0,"read":0}},"modelID":"big-pickle","providerID":"opencode","time":{"created":1200,"completed":1300},"finish":"tool-calls"}`)
	exec(`INSERT INTO message VALUES ('msg_user_compaction', 'ses_demo', 2000, 2000, ?)`,
		`{"role":"user","time":{"created":2000},"agent":"build","model":{"providerID":"opencode","modelID":"big-pickle"},"summary":{"diffs":[]}}`)
	exec(`INSERT INTO message VALUES ('msg_user_empty', 'ses_demo', 2100, 2100, ?)`,
		`{"role":"user","time":{"created":2100},"agent":"build","model":{"providerID":"opencode","modelID":"big-pickle"},"summary":{"diffs":[]}}`)
	exec(`INSERT INTO message VALUES ('msg_asst_empty', 'ses_demo', 2200, 2200, ?)`,
		`{"role":"assistant","mode":"build","agent":"build","path":{"cwd":"/fixture/work/repo","root":"/fixture/work/repo"},"cost":0,"tokens":{"total":1,"input":1,"output":0,"reasoning":0,"cache":{"write":0,"read":0}},"modelID":"big-pickle","providerID":"opencode","time":{"created":2200,"completed":2200},"finish":"stop"}`)

	insertPart := func(id, msgID string, ts int64, data string) {
		exec(`INSERT INTO part VALUES (?, ?, 'ses_demo', ?, ?, ?)`, id, msgID, ts, ts, data)
	}

	insertPart("prt_user_text", "msg_user_hi", 1150, `{"type":"text","text":"hi"}`)
	insertPart("prt_asst_text", "msg_asst", 1210, `{"type":"text","text":"Let me check."}`)
	insertPart("prt_reasoning", "msg_asst", 1220, `{"type":"reasoning","text":"Thinking about it.","time":{"start":1215,"end":1220}}`)
	insertPart("prt_bash", "msg_asst", 1230, `{"type":"tool","tool":"bash","callID":"call_bash","state":{"status":"completed","input":{"command":"ls -la"},"output":"file1\nfile2"}}`)
	insertPart("prt_write", "msg_asst", 1240, `{"type":"tool","tool":"write","callID":"call_write","state":{"status":"completed","input":{"filePath":"/repo/a.ts","content":"x"},"output":"Wrote file successfully."}}`)
	insertPart("prt_edit", "msg_asst", 1250, `{"type":"tool","tool":"edit","callID":"call_edit","state":{"status":"completed","input":{"filePath":"/repo/a.ts","oldString":"x","newString":"y"},"output":"Edit applied successfully."}}`)
	insertPart("prt_todo", "msg_asst", 1260, `{"type":"tool","tool":"todowrite","callID":"call_todo","state":{"status":"completed","input":{"todos":[{"content":"a","status":"in_progress","priority":"high"}]},"output":""}}`)
	insertPart("prt_grep", "msg_asst", 1270, `{"type":"tool","tool":"grep","callID":"call_grep","state":{"status":"completed","input":{"pattern":"x","path":"/repo"},"output":"No files found"}}`)
	insertPart("prt_glob", "msg_asst", 1280, `{"type":"tool","tool":"glob","callID":"call_glob","state":{"status":"completed","input":{"pattern":"**/*.ts"},"output":"/repo/a.ts"}}`)
	insertPart("prt_question", "msg_asst", 1290, `{"type":"tool","tool":"question","callID":"call_question","state":{"status":"completed","input":{"questions":[{"question":"q","header":"h","options":[{"label":"l"}]}]},"output":""}}`)
	insertPart("prt_skill", "msg_asst", 1300, `{"type":"tool","tool":"skill","callID":"call_skill","state":{"status":"completed","input":{"name":"using-ao"},"output":"<skill_content/>"}}`)
	insertPart("prt_error", "msg_asst", 1310, `{"type":"tool","tool":"read","callID":"call_read_err","state":{"status":"error","input":{"filePath":"/repo/missing.ts"},"error":"file not found"}}`)
	insertPart("prt_running", "msg_asst", 1320, `{"type":"tool","tool":"bash","callID":"call_running","state":{"status":"running","input":{"command":"sleep 1"}}}`)
	insertPart("prt_pending", "msg_asst", 1330, `{"type":"tool","tool":"bash","callID":"call_pending","state":{"status":"pending","input":{"command":"later"}}}`)
	insertPart("prt_patch", "msg_asst", 1340, `{"type":"patch","hash":"abc123","files":["/repo/a.ts","/repo/b.ts"]}`)
	insertPart("prt_stepstart", "msg_asst", 1350, `{"type":"step-start","snapshot":"abc123"}`)
	insertPart("prt_stepstart2", "msg_asst", 1360, `{"type":"step-start"}`)
	insertPart("prt_stepfinish", "msg_asst", 1370, `{"type":"step-finish","reason":"tool-calls","tokens":{"total":100,"input":90,"output":10,"reasoning":0,"cache":{"write":0,"read":0}},"cost":5}`)
	insertPart("prt_compaction", "msg_user_compaction", 2001, `{"type":"compaction","auto":true,"overflow":false}`)
	insertPart("prt_unknown", "msg_asst", 1380, `{"type":"mystery-part","text":"nope"}`)

	// A malformed part (invalid JSON) must be skipped, never panic.
	insertPart("prt_malformed", "msg_asst", 1390, `{not json`)

	// A message whose parent message_id points nowhere (defensive path).
	exec(`INSERT INTO part VALUES ('prt_orphan', 'msg_missing', 'ses_demo', 1400, 1400, ?)`,
		`{"type":"text","text":"orphan text"}`)
}

func newFixtureSource(t *testing.T) discovery.OpenCodeSource {
	t.Helper()
	dir := t.TempDir()
	dbPath := buildFixtureDB(t, dir)
	insertFixtureData(t, dbPath)
	src, err := New(dbPath)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return src
}

func TestReadSession_MappingTable(t *testing.T) {
	src := newFixtureSource(t)
	events, report, err := src.(*Source).ReadSessionWithReport(context.Background(), "ses_demo")
	if err != nil {
		t.Fatalf("ReadSessionWithReport: %v", err)
	}

	// 20 known part rows + 2 fallback user messages = 22 events; 2 skipped
	// rows (unknown part type, malformed JSON) are reported, never events.
	if got, want := len(events), 22; got != want {
		t.Fatalf("event count = %d, want %d", got, want)
	}
	if got, want := len(report.SkippedRows), 2; got != want {
		t.Fatalf("skipped rows = %d, want %d (%+v)", got, want, report.SkippedRows)
	}

	byID := map[string]history.HistoryEvent{}
	for _, e := range events {
		byID[e.ID] = e
	}

	// One canonical event per source row; ids are the source row ids.
	wantIDs := []string{
		"prt_user_text", "prt_asst_text", "prt_reasoning", "prt_bash", "prt_write",
		"prt_edit", "prt_todo", "prt_grep", "prt_glob", "prt_question", "prt_skill",
		"prt_error", "prt_running", "prt_pending", "prt_patch", "prt_stepstart",
		"prt_stepstart2", "prt_stepfinish", "prt_compaction",
		"msg_user_compaction", "msg_user_empty",
		"prt_orphan",
	}
	if len(byID) != len(wantIDs) {
		t.Fatalf("distinct event ids = %d, want %d", len(byID), len(wantIDs))
	}
	for _, id := range wantIDs {
		if _, ok := byID[id]; !ok {
			t.Errorf("missing event with id %q", id)
		}
	}
	for id := range byID {
		found := false
		for _, w := range wantIDs {
			if w == id {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("unexpected event id %q", id)
		}
	}
	// Skipped rows recorded: the unknown part type and the malformed payload.
	skippedIDs := map[string]SkippedRow{}
	for _, s := range report.SkippedRows {
		skippedIDs[s.RowID] = s
	}
	if got := skippedIDs["prt_unknown"].PartType; got != "mystery-part" {
		t.Errorf("skipped prt_unknown partType = %q, want %q", got, "mystery-part")
	}
	if _, ok := skippedIDs["prt_malformed"]; !ok {
		t.Errorf("prt_malformed not reported as skipped")
	}

	// Every event carries source, sessionId and an ISO-8601 UTC ms timestamp.
	for _, e := range events {
		if e.Source != history.SourceOpenCode {
			t.Errorf("event %s source = %q, want opencode", e.ID, e.Source)
		}
		if e.SessionID != "ses_demo" {
			t.Errorf("event %s sessionId = %q, want ses_demo", e.ID, e.SessionID)
		}
		if _, err := time.Parse(isoLayout, e.Timestamp); err != nil {
			t.Errorf("event %s timestamp %q not ISO-8601 with ms: %v", e.ID, e.Timestamp, err)
		}
		if !strings.HasSuffix(e.Timestamp, "Z") {
			t.Errorf("event %s timestamp %q not UTC", e.ID, e.Timestamp)
		}
	}

	check := func(id string, typ history.EventType, actor history.Actor, content string, metaKeys ...string) history.HistoryEvent {
		t.Helper()
		e, ok := byID[id]
		if !ok {
			t.Fatalf("missing event %s", id)
		}
		if e.Type != typ {
			t.Errorf("%s type = %q, want %q", id, e.Type, typ)
		}
		if e.Actor != actor {
			t.Errorf("%s actor = %q, want %q", id, e.Actor, actor)
		}
		if e.Content != content {
			t.Errorf("%s content = %q, want %q", id, e.Content, content)
		}
		for _, k := range metaKeys {
			if _, ok := e.Metadata[k]; !ok {
				t.Errorf("%s metadata missing key %q (have %v)", id, k, e.Metadata)
			}
		}
		return e
	}

	// §8.5 mapping table, row by row.
	check("prt_user_text", history.EventMessage, history.ActorUser, "hi")
	check("prt_asst_text", history.EventMessage, history.ActorAgent, "Let me check.")
	check("prt_reasoning", history.EventReasoning, history.ActorAgent, "Thinking about it.", "startMs", "endMs")

	// tool completed/running/pending -> tool_call with full state metadata.
	ev := check("prt_bash", history.EventToolCall, history.ActorTool, "file1\nfile2", "tool", "callID", "state")
	if m, ok := ev.Metadata["state"].(map[string]any); !ok || m["status"] != "completed" {
		t.Errorf("prt_bash state = %#v, want map with status completed", ev.Metadata["state"])
	}
	if ev.Metadata["tool"] != "bash" || ev.Metadata["callID"] != "call_bash" {
		t.Errorf("prt_bash tool/callID metadata = %v/%v", ev.Metadata["tool"], ev.Metadata["callID"])
	}
	check("prt_write", history.EventToolCall, history.ActorTool, "Wrote file successfully.", "tool", "callID", "state")
	check("prt_edit", history.EventToolCall, history.ActorTool, "Edit applied successfully.")
	check("prt_todo", history.EventToolCall, history.ActorTool, "")
	check("prt_grep", history.EventToolCall, history.ActorTool, "No files found")
	check("prt_glob", history.EventToolCall, history.ActorTool, "/repo/a.ts")
	check("prt_question", history.EventToolCall, history.ActorTool, "")
	check("prt_skill", history.EventToolCall, history.ActorTool, "<skill_content/>")
	// running/pending have no output -> content "".
	check("prt_running", history.EventToolCall, history.ActorTool, "")
	check("prt_pending", history.EventToolCall, history.ActorTool, "")

	// tool state=error -> error event with tool/callID/input metadata.
	ev = check("prt_error", history.EventError, history.ActorTool, "file not found", "tool", "callID", "input")
	if ev.Metadata["tool"] != "read" || ev.Metadata["callID"] != "call_read_err" {
		t.Errorf("prt_error tool/callID metadata = %v/%v", ev.Metadata["tool"], ev.Metadata["callID"])
	}
	if _, hasState := ev.Metadata["state"]; hasState {
		t.Errorf("prt_error metadata must not include state key: %v", ev.Metadata)
	}

	// patch -> file_change.
	ev = check("prt_patch", history.EventFileChange, history.ActorAgent, "", "hash", "files")
	if ev.Metadata["hash"] != "abc123" {
		t.Errorf("prt_patch hash = %v", ev.Metadata["hash"])
	}
	if files, ok := ev.Metadata["files"].([]string); !ok || len(files) != 2 {
		t.Errorf("prt_patch files = %#v", ev.Metadata["files"])
	}

	// step-start / step-finish / compaction -> session events.
	check("prt_stepstart", history.EventSession, history.ActorSystem, "", "kind", "snapshot")
	check("prt_stepstart2", history.EventSession, history.ActorSystem, "", "kind")
	if _, ok := byID["prt_stepstart2"].Metadata["snapshot"]; ok {
		t.Errorf("prt_stepstart2 must not carry snapshot")
	}
	ev = check("prt_stepfinish", history.EventSession, history.ActorSystem, "", "kind", "reason", "tokens", "cost")
	if ev.Metadata["reason"] != "tool-calls" {
		t.Errorf("prt_stepfinish reason = %v", ev.Metadata["reason"])
	}
	if ev.Metadata["cost"].(json.Number).String() != "5" {
		t.Errorf("prt_stepfinish cost = %v (%T), want json.Number 5", ev.Metadata["cost"], ev.Metadata["cost"])
	}
	ev = check("prt_compaction", history.EventSession, history.ActorSystem, "", "kind", "auto", "overflow")
	if ev.Metadata["auto"] != true || ev.Metadata["overflow"] != false {
		t.Errorf("prt_compaction auto/overflow = %v/%v", ev.Metadata["auto"], ev.Metadata["overflow"])
	}

	// User message with no text parts -> fallback message event.
	ev = check("msg_user_compaction", history.EventMessage, history.ActorUser, "", "kind", "summary")
	if ev.Metadata["kind"] != "user_message" {
		t.Errorf("fallback kind = %v", ev.Metadata["kind"])
	}
	if s, ok := ev.Metadata["summary"].(map[string]any); !ok || s["diffs"] == nil {
		t.Errorf("fallback summary = %#v", ev.Metadata["summary"])
	}
	check("msg_user_empty", history.EventMessage, history.ActorUser, "", "kind")

	// Text part whose parent message does not exist -> agent actor (defensive).
	check("prt_orphan", history.EventMessage, history.ActorAgent, "orphan text")

	// Assistant messages emit no events; msg_asst_empty has no parts and no
	// event (only user messages fall back).
	for _, id := range []string{"msg_asst", "msg_asst_empty", "msg_user_hi"} {
		if _, ok := byID[id]; ok {
			t.Errorf("event %s must not exist (assistant/partful user message)", id)
		}
	}
}

func TestReadSession_Ordering(t *testing.T) {
	src := newFixtureSource(t)
	events, _, err := src.(*Source).ReadSessionWithReport(context.Background(), "ses_demo")
	if err != nil {
		t.Fatalf("ReadSessionWithReport: %v", err)
	}
	var last int64 = -1
	for _, e := range events {
		ts, err := time.Parse(isoLayout, e.Timestamp)
		if err != nil {
			t.Fatalf("bad timestamp %q: %v", e.Timestamp, err)
		}
		ms := ts.UnixMilli()
		if ms < last {
			t.Fatalf("events out of order: %s at %d after %d", e.ID, ms, last)
		}
		last = ms
	}
}

func TestReadSession_UnknownSession(t *testing.T) {
	src := newFixtureSource(t)
	_, err := src.ReadSession(context.Background(), "ses_nope")
	if err != ErrSessionNotFound {
		t.Fatalf("err = %v, want ErrSessionNotFound", err)
	}
}

func TestInspect(t *testing.T) {
	src := newFixtureSource(t)
	ctx := context.Background()

	// The demo path surfaces two distinct repositories (ambiguity surfaced,
	// never guessed away).
	repos, err := src.Inspect(ctx, fixtureRepo)
	if err != nil {
		t.Fatalf("Inspect: %v", err)
	}
	if len(repos) != 2 {
		t.Fatalf("Inspect(%s) = %d repos, want 2: %+v", fixtureRepo, len(repos), repos)
	}
	ids := map[string]bool{}
	for _, r := range repos {
		ids[r.ID] = true
		if r.Worktree != fixtureRepo {
			t.Errorf("repo %s worktree = %q", r.ID, r.Worktree)
		}
		if r.VCS != "git" {
			t.Errorf("repo %s vcs = %q", r.ID, r.VCS)
		}
		if r.Path != fixtureRepo {
			t.Errorf("repo %s path = %q", r.ID, r.Path)
		}
	}
	if !ids["proj_demo"] || !ids["proj_demo2"] {
		t.Errorf("Inspect ids = %v, want proj_demo and proj_demo2", ids)
	}

	// Inspecting a path inside the repo worktree also matches.
	sub, err := src.Inspect(ctx, filepath.Join(fixtureRepo, "src", "deep"))
	if err != nil {
		t.Fatalf("Inspect sub: %v", err)
	}
	if len(sub) != 2 {
		t.Errorf("Inspect(sub) = %d repos, want 2", len(sub))
	}

	// A path inside a project_directory row matches via that row: proj_demo
	// and proj_demo2 via the shared worktree, plus proj_row via its directory
	// row (its worktree is elsewhere).
	rowRepos, err := src.Inspect(ctx, "/fixture/work/repo/sub/inner")
	if err != nil {
		t.Fatalf("Inspect row dir: %v", err)
	}
	if len(rowRepos) != 3 {
		t.Errorf("Inspect(row dir) = %d repos, want 3: %+v", len(rowRepos), rowRepos)
	}
	rowIDs := map[string]bool{}
	for _, r := range rowRepos {
		rowIDs[r.ID] = true
	}
	if !rowIDs["proj_demo"] || !rowIDs["proj_demo2"] || !rowIDs["proj_row"] {
		t.Errorf("Inspect(row dir) ids = %v, want proj_demo, proj_demo2, proj_row", rowIDs)
	}

	// Unrelated path -> explicit empty result.
	none, err := src.Inspect(ctx, "/fixture/work/nowhere")
	if err != nil {
		t.Fatalf("Inspect none: %v", err)
	}
	if len(none) != 0 {
		t.Errorf("Inspect(nowhere) = %+v, want empty", none)
	}

	// The catch-all global project (worktree "/") is not matched by path.
	glob, err := src.Inspect(ctx, "/home/laiba")
	if err != nil {
		t.Fatalf("Inspect home: %v", err)
	}
	for _, r := range glob {
		if r.ID == "global" {
			t.Errorf("global project must not be returned for arbitrary paths: %+v", glob)
		}
	}
}

func TestDiscover(t *testing.T) {
	src := newFixtureSource(t)
	ctx := context.Background()

	repos, err := src.Inspect(ctx, fixtureRepo)
	if err != nil {
		t.Fatalf("Inspect: %v", err)
	}

	// Each shared-worktree repository discovers the sessions whose directory
	// is inside the repo root (both demo sessions + the archived one).
	sessions, err := src.Discover(ctx, repos[0])
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if len(sessions) != 3 {
		t.Fatalf("Discover = %d sessions, want 3: %+v", len(sessions), sessions)
	}
	byID := map[string]discovery.Session{}
	for _, s := range sessions {
		byID[s.ID] = s
	}
	if s, ok := byID["ses_demo"]; !ok {
		t.Fatalf("missing ses_demo")
	} else {
		if s.MessageCount != 5 || s.PartCount != 22 || s.TodoCount != 1 {
			t.Errorf("ses_demo counts = %d/%d/%d, want 5/22/1",
				s.MessageCount, s.PartCount, s.TodoCount)
		}
		if s.Agent != "build" || s.Version != "1.18.16" {
			t.Errorf("ses_demo agent/version = %q/%q", s.Agent, s.Version)
		}
		if s.Model != `{"id":"big-pickle","providerID":"opencode"}` {
			t.Errorf("ses_demo model = %q", s.Model)
		}
		if s.TimeCreated != 1000 || s.TimeUpdated != 2000 {
			t.Errorf("ses_demo times = %d/%d", s.TimeCreated, s.TimeUpdated)
		}
	}
	if s, ok := byID["ses_demo2"]; !ok {
		t.Errorf("missing ses_demo2")
	} else if s.MessageCount != 0 || s.PartCount != 0 || s.TodoCount != 0 {
		t.Errorf("ses_demo2 counts = %d/%d/%d", s.MessageCount, s.PartCount, s.TodoCount)
	}
	// Archived session: TimeArchived pointer must be set.
	if s, ok := byID["ses_archived"]; !ok {
		t.Errorf("missing ses_archived")
	} else if s.TimeArchived == nil || *s.TimeArchived != 9000 {
		t.Errorf("ses_archived TimeArchived = %v, want 9000", s.TimeArchived)
	}

	// Sessions outside the repo root are never returned.
	for _, s := range sessions {
		if s.ID == "ses_other" || s.ID == "ses_global" {
			t.Errorf("session %s does not belong to the repo", s.ID)
		}
	}

	// A repo with no sessions -> explicit empty (non-nil) state, not an error.
	empty, err := src.Discover(ctx, discovery.Repository{
		ID: "proj_nosessions", Worktree: "/fixture/work/empty",
	})
	if err != nil {
		t.Fatalf("Discover empty: %v", err)
	}
	if empty == nil || len(empty) != 0 {
		t.Errorf("Discover(empty) = %#v, want explicit empty slice", empty)
	}

	// A repo with no worktree/directories -> no roots -> no sessions.
	noRoots, err := src.Discover(ctx, discovery.Repository{ID: "proj_demo"})
	if err != nil {
		t.Fatalf("Discover no roots: %v", err)
	}
	if len(noRoots) != 0 {
		t.Errorf("Discover(no roots) = %#v, want empty", noRoots)
	}
}

func TestDiscover_GitWorktreeDirectory(t *testing.T) {
	// A session whose directory is inside a project_directory row with
	// strategy 'git_worktree' belongs to the repo.
	dir := t.TempDir()
	dbPath := buildFixtureDB(t, dir)
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := db.Exec(q, args...); err != nil {
			t.Fatalf("exec %q: %v", q, err)
		}
	}
	exec(`INSERT INTO project VALUES ('proj', '/main/repo', 'git', NULL)`)
	exec(`INSERT INTO project_directory VALUES ('proj', '/main/repo', NULL, NULL)`)
	exec(`INSERT INTO project_directory VALUES ('proj', '/worktrees/tw-1', NULL, 'git_worktree')`)
	exec(`INSERT INTO session VALUES ('ses_wt', 'proj', '/worktrees/tw-1', '', 'Worktree session', 'ao-agent',
		'{}', '1.18.16', 1, 2, NULL)`)
	exec(`INSERT INTO message VALUES ('msg_wt', 'ses_wt', 1, 1, '{"role":"user","time":{"created":1},"summary":{"diffs":[]}}')`)
	db.Close()

	src, err := New(dbPath)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	repos, err := src.Inspect(context.Background(), "/worktrees/tw-1")
	if err != nil {
		t.Fatalf("Inspect: %v", err)
	}
	if len(repos) != 1 || repos[0].ID != "proj" {
		t.Fatalf("Inspect(worktree path) = %+v, want proj", repos)
	}
	if len(repos[0].Directories) != 2 {
		t.Errorf("directories = %v, want 2 rows", repos[0].Directories)
	}
	sessions, err := src.Discover(context.Background(), repos[0])
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if len(sessions) != 1 || sessions[0].ID != "ses_wt" {
		t.Fatalf("Discover = %+v, want ses_wt", sessions)
	}
}

func TestNew_Errors(t *testing.T) {
	if _, err := New("/nonexistent/opencode.db"); err == nil {
		t.Fatal("New with missing file must error")
	}
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "notopencode.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if _, err := db.Exec(`CREATE TABLE unrelated (x TEXT)`); err != nil {
		t.Fatalf("create: %v", err)
	}
	db.Close()
	if _, err := New(dbPath); err == nil {
		t.Fatal("New with non-OpenCode schema must error")
	}
}

func TestDefaultDBPath(t *testing.T) {
	t.Setenv(DefaultDBEnv, "/custom/opencode.db")
	if got := DefaultDBPath(); got != "/custom/opencode.db" {
		t.Fatalf("env override = %q", got)
	}
	t.Setenv(DefaultDBEnv, "")
	t.Setenv("XDG_DATA_HOME", "/xdg")
	if got, want := DefaultDBPath(), "/xdg/opencode/opencode.db"; got != want {
		t.Fatalf("XDG override = %q, want %q", got, want)
	}
	t.Setenv("XDG_DATA_HOME", "")
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	if got, want := DefaultDBPath(), filepath.Join(home, ".local", "share", "opencode", "opencode.db"); got != want {
		t.Fatalf("home default = %q, want %q", got, want)
	}
}
