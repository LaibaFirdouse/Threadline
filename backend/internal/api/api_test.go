package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	tcontext "threadline/internal/context"
	"threadline/internal/discovery"
	"threadline/internal/history"
	"threadline/internal/storage"
)

// ---------------------------------------------------------------------------
// test doubles
// ---------------------------------------------------------------------------

type stubSource struct {
	repos       []discovery.Repository
	inspectErr  error
	candidates  []discovery.Session
	discoverErr error
	events      map[string][]history.HistoryEvent
	readErr     error
}

func (s *stubSource) Inspect(ctx context.Context, path string) ([]discovery.Repository, error) {
	if s.inspectErr != nil {
		return nil, s.inspectErr
	}
	return s.repos, nil
}

func (s *stubSource) Discover(ctx context.Context, repo discovery.Repository) ([]discovery.Session, error) {
	if s.discoverErr != nil {
		return nil, s.discoverErr
	}
	return s.candidates, nil
}

func (s *stubSource) ReadSession(ctx context.Context, sessionID string) ([]history.HistoryEvent, error) {
	if s.readErr != nil {
		return nil, s.readErr
	}
	return s.events[sessionID], nil
}

type stubExtractor struct {
	dc  *tcontext.DevelopmentContext
	err error
}

func (e *stubExtractor) Analyze(ctx context.Context, sessionID string, events []history.HistoryEvent) (*tcontext.DevelopmentContext, error) {
	return e.dc, e.err
}

type stubExporter struct {
	artifact string
	err      error
}

func (e *stubExporter) Export(ctx context.Context, dc *tcontext.DevelopmentContext, format string) (string, error) {
	return e.artifact, e.err
}

// ---------------------------------------------------------------------------
// helpers
// ---------------------------------------------------------------------------

func newTestAPI(t *testing.T, src discovery.OpenCodeSource, ex tcontext.Extractor, exp Exporter) (http.Handler, storage.Store) {
	t.Helper()
	st := storage.NewMemStore()
	return New(st, src, ex, exp).Routes(), st
}

func do(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	var rdr *bytes.Reader
	if body == "" {
		rdr = bytes.NewReader(nil)
	} else {
		rdr = bytes.NewReader([]byte(body))
	}
	req := httptest.NewRequest(method, path, rdr)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func decodeError(t *testing.T, rec *httptest.ResponseRecorder) apiErrorBody {
	t.Helper()
	var body apiErrorBody
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("error body not JSON: %v (%s)", err, rec.Body.String())
	}
	return body
}

func initTestRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v failed: %v\n%s", args, err, out)
		}
	}
	run("init", "-q", "-b", "main")
	run("config", "user.email", "test@example.com")
	run("config", "user.name", "Test")
	if err := os.WriteFile(filepath.Join(dir, "file.txt"), []byte("hi\n"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	run("add", ".")
	run("commit", "-q", "-m", "initial")
	return dir
}

func validEvent() history.HistoryEvent {
	return history.HistoryEvent{
		ID:        "evt-1",
		SessionID: "ses-1",
		Timestamp: "2026-08-13T19:00:00.000Z",
		Source:    history.SourceOpenCode,
		Actor:     history.ActorUser,
		Type:      history.EventMessage,
		Content:   "build the app",
	}
}

func validDC() *tcontext.DevelopmentContext {
	return &tcontext.DevelopmentContext{
		Intent: []tcontext.ContextItem{{
			ID:         "i-1",
			Summary:    "TaskFlow app",
			Confidence: tcontext.ConfidenceHigh,
			Evidence:   []tcontext.EvidenceRef{{EventID: "evt-1"}},
			Status:     tcontext.StatusActive,
			Kind:       tcontext.KindObserved,
		}},
	}
}

// createSession inserts a session directly (bypassing discover) for tests that
// start from an existing session.
func createSession(t *testing.T, st storage.Store, sess *storage.Session) {
	t.Helper()
	if err := st.Create(context.Background(), sess); err != nil {
		t.Fatalf("create session: %v", err)
	}
}

// ---------------------------------------------------------------------------
// inspect
// ---------------------------------------------------------------------------

func TestInspectGitRepo(t *testing.T) {
	dir := initTestRepo(t)
	h, _ := newTestAPI(t, &stubSource{}, &stubExtractor{}, &stubExporter{})

	rec := do(h, http.MethodPost, "/api/projects/inspect", `{"path":"`+dir+`"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body: %s", rec.Code, rec.Body.String())
	}
	var resp inspectResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Repository.Worktree != dir {
		t.Fatalf("worktree = %q, want %q", resp.Repository.Worktree, dir)
	}
	if resp.Repository.VCS != "git" {
		t.Fatalf("vcs = %q", resp.Repository.VCS)
	}
	if resp.Repository.ID == "" {
		t.Fatalf("repository id should be synthesized when the source returns none")
	}
	if resp.Git.Branch == "" || len(resp.Git.Head) != 40 {
		t.Fatalf("git info incomplete: %+v", resp.Git)
	}
}

func TestInspectUsesSourceRepoWhenPresent(t *testing.T) {
	dir := initTestRepo(t)
	src := &stubSource{repos: []discovery.Repository{{
		ID: "p-1", Path: dir, Worktree: dir, VCS: "git",
	}}}
	h, _ := newTestAPI(t, src, &stubExtractor{}, &stubExporter{})

	rec := do(h, http.MethodPost, "/api/projects/inspect", `{"path":"`+dir+`"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body: %s", rec.Code, rec.Body.String())
	}
	var resp inspectResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	if resp.Repository.ID != "p-1" {
		t.Fatalf("repository id = %q, want p-1", resp.Repository.ID)
	}
}

func TestInspectNotARepository(t *testing.T) {
	dir := t.TempDir() // not a git repo
	h, _ := newTestAPI(t, &stubSource{}, &stubExtractor{}, &stubExporter{})
	rec := do(h, http.MethodPost, "/api/projects/inspect", `{"path":"`+dir+`"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, body: %s", rec.Code, rec.Body.String())
	}
	if body := decodeError(t, rec); body.Error.Code != "bad_request" {
		t.Fatalf("error code = %q", body.Error.Code)
	}
}

func TestInspectMissingPath(t *testing.T) {
	h, _ := newTestAPI(t, &stubSource{}, &stubExtractor{}, &stubExporter{})
	rec := do(h, http.MethodPost, "/api/projects/inspect", `{}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestInspectSourceError(t *testing.T) {
	dir := initTestRepo(t)
	src := &stubSource{inspectErr: errors.New("db locked")}
	h, _ := newTestAPI(t, src, &stubExtractor{}, &stubExporter{})
	rec := do(h, http.MethodPost, "/api/projects/inspect", `{"path":"`+dir+`"}`)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, body: %s", rec.Code, rec.Body.String())
	}
}

// ---------------------------------------------------------------------------
// discover-opencode
// ---------------------------------------------------------------------------

func inspectAndGetID(t *testing.T, h http.Handler, dir string) string {
	t.Helper()
	rec := do(h, http.MethodPost, "/api/projects/inspect", `{"path":"`+dir+`"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("inspect failed: %d %s", rec.Code, rec.Body.String())
	}
	var resp inspectResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	return resp.Repository.ID
}

func TestDiscoverModeAListsCandidates(t *testing.T) {
	dir := initTestRepo(t)
	src := &stubSource{
		candidates: []discovery.Session{{
			ID: "ses_abc", Title: "TaskFlow proposal", Directory: dir,
		}},
	}
	h, _ := newTestAPI(t, src, &stubExtractor{}, &stubExporter{})
	id := inspectAndGetID(t, h, dir)

	rec := do(h, http.MethodPost, "/api/projects/"+id+"/discover-opencode", `{}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body: %s", rec.Code, rec.Body.String())
	}
	var resp discoverResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	if len(resp.Candidates) != 1 || resp.Candidates[0].ID != "ses_abc" {
		t.Fatalf("candidates = %+v", resp.Candidates)
	}
}

func TestDiscoverUnknownProject(t *testing.T) {
	h, _ := newTestAPI(t, &stubSource{}, &stubExtractor{}, &stubExporter{})
	rec := do(h, http.MethodPost, "/api/projects/nope/discover-opencode", `{}`)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestDiscoverModeBCreatesSession(t *testing.T) {
	dir := initTestRepo(t)
	src := &stubSource{
		candidates: []discovery.Session{{ID: "ses_abc", Title: "t", Directory: dir}},
	}
	h, _ := newTestAPI(t, src, &stubExtractor{}, &stubExporter{})
	id := inspectAndGetID(t, h, dir)

	rec := do(h, http.MethodPost, "/api/projects/"+id+"/discover-opencode", `{"sessionIds":["ses_abc"]}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body: %s", rec.Code, rec.Body.String())
	}
	var resp sessionResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	if resp.Session == nil {
		t.Fatalf("no session in response")
	}
	if resp.Session.ID != "ses_abc" || resp.Session.Status != storage.StatusPending {
		t.Fatalf("session = %+v", resp.Session)
	}
	if len(resp.Session.SourceSessionIDs) != 1 || resp.Session.SourceSessionIDs[0] != "ses_abc" {
		t.Fatalf("sourceSessionIds = %v", resp.Session.SourceSessionIDs)
	}
}

func TestDiscoverModeBEmptySelection(t *testing.T) {
	dir := initTestRepo(t)
	src := &stubSource{candidates: []discovery.Session{{ID: "ses_abc"}}}
	h, _ := newTestAPI(t, src, &stubExtractor{}, &stubExporter{})
	id := inspectAndGetID(t, h, dir)

	rec := do(h, http.MethodPost, "/api/projects/"+id+"/discover-opencode", `{"sessionIds":[]}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, body: %s", rec.Code, rec.Body.String())
	}
}

func TestDiscoverModeBUnknownSessionID(t *testing.T) {
	dir := initTestRepo(t)
	src := &stubSource{candidates: []discovery.Session{{ID: "ses_abc"}}}
	h, _ := newTestAPI(t, src, &stubExtractor{}, &stubExporter{})
	id := inspectAndGetID(t, h, dir)

	rec := do(h, http.MethodPost, "/api/projects/"+id+"/discover-opencode", `{"sessionIds":["ses_nope"]}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, body: %s", rec.Code, rec.Body.String())
	}
}

// ---------------------------------------------------------------------------
// analyze
// ---------------------------------------------------------------------------

func TestAnalyzeFailedWhenAdapterNotImplemented(t *testing.T) {
	src := &stubSource{readErr: errors.New("opencode adapter not implemented")}
	h, st := newTestAPI(t, src, &stubExtractor{dc: validDC()}, &stubExporter{})
	createSession(t, st, &storage.Session{
		ID:               "ses-1",
		Project:          discovery.Repository{ID: "p", Path: "/repo", Worktree: "/repo", VCS: "git"},
		SourceSessionIDs: []string{"ses-1"},
		Status:           storage.StatusPending,
	})

	rec := do(h, http.MethodPost, "/api/sessions/ses-1/analyze", `{}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("analyze failure should return 200 with failed status, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp analyzeResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	if resp.Status != storage.StatusFailed {
		t.Fatalf("status = %q, want failed", resp.Status)
	}
	if !strings.Contains(resp.Error, "not implemented") {
		t.Fatalf("error = %q, want not-implemented hint", resp.Error)
	}

	// The session persists the failed state for the frontend to poll.
	got, _ := st.Get(context.Background(), "ses-1")
	if got.Status != storage.StatusFailed || got.Error == "" {
		t.Fatalf("session = %+v", got)
	}
}

func TestAnalyzeReadyFullFlow(t *testing.T) {
	dir := initTestRepo(t)
	src := &stubSource{
		repos:      []discovery.Repository{{ID: "p-1", Path: dir, Worktree: dir, VCS: "git"}},
		candidates: []discovery.Session{{ID: "ses-1", Title: "t", Directory: dir}},
		events:     map[string][]history.HistoryEvent{"ses-1": {validEvent()}},
	}
	h, st := newTestAPI(t, src, &stubExtractor{dc: validDC()}, &stubExporter{})

	id := inspectAndGetID(t, h, dir)
	rec := do(h, http.MethodPost, "/api/projects/"+id+"/discover-opencode", `{"sessionIds":["ses-1"]}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("discover failed: %d %s", rec.Code, rec.Body.String())
	}

	rec = do(h, http.MethodPost, "/api/sessions/ses-1/analyze", `{}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("analyze status = %d, body: %s", rec.Code, rec.Body.String())
	}
	var resp analyzeResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	if resp.Status != storage.StatusReady {
		t.Fatalf("status = %q, want ready (error: %q)", resp.Status, resp.Error)
	}
	if resp.Context == nil || len(resp.Context.Intent) != 1 {
		t.Fatalf("context missing: %+v", resp.Context)
	}

	// Pipeline stages were persisted; the session ends ready.
	got, _ := st.Get(context.Background(), "ses-1")
	if got.Status != storage.StatusReady {
		t.Fatalf("session status = %q", got.Status)
	}
}

func TestAnalyzeValidationFailure(t *testing.T) {
	src := &stubSource{
		repos:  []discovery.Repository{{ID: "p", Path: "/repo", Worktree: "/repo", VCS: "git"}},
		events: map[string][]history.HistoryEvent{"ses-1": {validEvent()}},
	}
	bad := validDC()
	bad.Intent[0].Evidence = nil // violates the evidence-mandatory rule
	h, st := newTestAPI(t, src, &stubExtractor{dc: bad}, &stubExporter{})
	createSession(t, st, &storage.Session{
		ID:               "ses-1",
		Project:          discovery.Repository{ID: "p", Path: "/repo", Worktree: "/repo", VCS: "git"},
		SourceSessionIDs: []string{"ses-1"},
		Status:           storage.StatusPending,
	})

	rec := do(h, http.MethodPost, "/api/sessions/ses-1/analyze", `{}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body: %s", rec.Code, rec.Body.String())
	}
	var resp analyzeResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	if resp.Status != storage.StatusFailed || !strings.Contains(resp.Error, "validating") {
		t.Fatalf("status = %q, error = %q, want failed at validating", resp.Status, resp.Error)
	}
}

func TestAnalyzeAlreadyRunning(t *testing.T) {
	src := &stubSource{}
	h, st := newTestAPI(t, src, &stubExtractor{}, &stubExporter{})
	createSession(t, st, &storage.Session{
		ID:               "ses-1",
		Project:          discovery.Repository{ID: "p"},
		SourceSessionIDs: []string{"ses-1"},
		Status:           storage.StatusReading, // mid-pipeline
	})
	rec := do(h, http.MethodPost, "/api/sessions/ses-1/analyze", `{}`)
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, body: %s", rec.Code, rec.Body.String())
	}
}

func TestAnalyzeUnknownSession(t *testing.T) {
	h, _ := newTestAPI(t, &stubSource{}, &stubExtractor{}, &stubExporter{})
	rec := do(h, http.MethodPost, "/api/sessions/nope/analyze", `{}`)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d", rec.Code)
	}
}

// ---------------------------------------------------------------------------
// GET session / PUT context
// ---------------------------------------------------------------------------

func TestGetSession(t *testing.T) {
	h, st := newTestAPI(t, &stubSource{}, &stubExtractor{}, &stubExporter{})
	createSession(t, st, &storage.Session{
		ID: "ses-1", Project: discovery.Repository{ID: "p"}, Status: storage.StatusPending,
	})
	rec := do(h, http.MethodGet, "/api/sessions/ses-1", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body: %s", rec.Code, rec.Body.String())
	}
	var sess storage.Session
	if err := json.Unmarshal(rec.Body.Bytes(), &sess); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if sess.ID != "ses-1" {
		t.Fatalf("session = %+v", sess)
	}
}

func TestGetSessionUnknown(t *testing.T) {
	h, _ := newTestAPI(t, &stubSource{}, &stubExtractor{}, &stubExporter{})
	rec := do(h, http.MethodGet, "/api/sessions/nope", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestPutContextValid(t *testing.T) {
	h, st := newTestAPI(t, &stubSource{}, &stubExtractor{}, &stubExporter{})
	createSession(t, st, &storage.Session{
		ID: "ses-1", Project: discovery.Repository{ID: "p"}, Status: storage.StatusPending,
	})

	body := `{"context":{"intent":[{"id":"i-1","summary":"s","confidence":"high","evidence":[{"eventId":"e1"}],"status":"active","kind":"observed"}]}}`
	rec := do(h, http.MethodPut, "/api/sessions/ses-1/context", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body: %s", rec.Code, rec.Body.String())
	}
	var resp putContextResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	if len(resp.Context.Intent) != 1 {
		t.Fatalf("context = %+v", resp.Context)
	}

	got, _ := st.Get(context.Background(), "ses-1")
	if got.Context == nil || len(got.Context.Intent) != 1 {
		t.Fatalf("context not persisted: %+v", got.Context)
	}
}

func TestPutContextInvalidEvidence(t *testing.T) {
	h, st := newTestAPI(t, &stubSource{}, &stubExtractor{}, &stubExporter{})
	createSession(t, st, &storage.Session{ID: "ses-1", Project: discovery.Repository{ID: "p"}})

	body := `{"context":{"intent":[{"id":"i-1","summary":"s","confidence":"high","evidence":[],"status":"active","kind":"observed"}]}}`
	rec := do(h, http.MethodPut, "/api/sessions/ses-1/context", body)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, body: %s", rec.Code, rec.Body.String())
	}
}

func TestPutContextBadEnum(t *testing.T) {
	h, st := newTestAPI(t, &stubSource{}, &stubExtractor{}, &stubExporter{})
	createSession(t, st, &storage.Session{ID: "ses-1", Project: discovery.Repository{ID: "p"}})

	body := `{"context":{"intent":[{"id":"i-1","summary":"s","confidence":"uber","evidence":[{"eventId":"e1"}],"status":"active","kind":"observed"}]}}`
	rec := do(h, http.MethodPut, "/api/sessions/ses-1/context", body)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, body: %s", rec.Code, rec.Body.String())
	}
}

func TestPutContextUnknownSection(t *testing.T) {
	h, st := newTestAPI(t, &stubSource{}, &stubExtractor{}, &stubExporter{})
	createSession(t, st, &storage.Session{ID: "ses-1", Project: discovery.Repository{ID: "p"}})

	body := `{"context":{"nonsense":[{"id":"i-1","summary":"s","confidence":"high","evidence":[{"eventId":"e1"}],"status":"active","kind":"observed"}]}}`
	rec := do(h, http.MethodPut, "/api/sessions/ses-1/context", body)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, body: %s", rec.Code, rec.Body.String())
	}
}

func TestPutContextMissing(t *testing.T) {
	h, st := newTestAPI(t, &stubSource{}, &stubExtractor{}, &stubExporter{})
	createSession(t, st, &storage.Session{ID: "ses-1", Project: discovery.Repository{ID: "p"}})
	rec := do(h, http.MethodPut, "/api/sessions/ses-1/context", `{}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestPutContextUnknownSession(t *testing.T) {
	h, _ := newTestAPI(t, &stubSource{}, &stubExtractor{}, &stubExporter{})
	rec := do(h, http.MethodPut, "/api/sessions/nope/context", `{"context":{}}`)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d", rec.Code)
	}
}

// ---------------------------------------------------------------------------
// save
// ---------------------------------------------------------------------------

func readySession(t *testing.T, st storage.Store, worktree string) {
	t.Helper()
	sess := &storage.Session{
		ID:               "ses-save",
		Project:          discovery.Repository{ID: "p", Path: worktree, Worktree: worktree, VCS: "git"},
		SourceSessionIDs: []string{"ses-1"},
		Status:           storage.StatusReady,
		Context:          validDC(),
	}
	createSession(t, st, sess)
}

func TestSaveNotReady(t *testing.T) {
	h, st := newTestAPI(t, &stubSource{}, &stubExtractor{}, &stubExporter{})
	createSession(t, st, &storage.Session{ID: "ses-1", Project: discovery.Repository{ID: "p"}, Status: storage.StatusPending})
	rec := do(h, http.MethodPost, "/api/sessions/ses-1/save", `{}`)
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, body: %s", rec.Code, rec.Body.String())
	}
}

func TestSaveWritesArtifacts(t *testing.T) {
	worktree := initTestRepo(t)
	h, st := newTestAPI(t, &stubSource{}, &stubExtractor{}, &stubExporter{})
	readySession(t, st, worktree)

	rec := do(h, http.MethodPost, "/api/sessions/ses-save/save", `{}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body: %s", rec.Code, rec.Body.String())
	}
	var resp saveResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(resp.Written) != 2 {
		t.Fatalf("written = %v", resp.Written)
	}
	if resp.Manifest.Repository.Head == "" {
		t.Fatalf("manifest head should be recorded")
	}
	if resp.Manifest.ContextVersion != 1 {
		t.Fatalf("contextVersion = %d", resp.Manifest.ContextVersion)
	}
	for _, f := range []string{".threadline/context.md", ".threadline/manifest.json"} {
		if _, err := os.Stat(filepath.Join(worktree, f)); err != nil {
			t.Fatalf("%s not written: %v", f, err)
		}
	}

	// Second save increments the context version.
	rec = do(h, http.MethodPost, "/api/sessions/ses-save/save", `{}`)
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	if resp.Manifest.ContextVersion != 2 {
		t.Fatalf("contextVersion after second save = %d", resp.Manifest.ContextVersion)
	}
}

func TestSaveUnknownSession(t *testing.T) {
	h, _ := newTestAPI(t, &stubSource{}, &stubExtractor{}, &stubExporter{})
	rec := do(h, http.MethodPost, "/api/sessions/nope/save", `{}`)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d", rec.Code)
	}
}

// ---------------------------------------------------------------------------
// export/ao
// ---------------------------------------------------------------------------

func TestExportBadFormat(t *testing.T) {
	h, st := newTestAPI(t, &stubSource{}, &stubExtractor{}, &stubExporter{})
	createSession(t, st, &storage.Session{ID: "ses-1", Project: discovery.Repository{ID: "p"}, Status: storage.StatusReady, Context: validDC()})
	rec := do(h, http.MethodPost, "/api/sessions/ses-1/export/ao", `{"format":"pdf"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, body: %s", rec.Code, rec.Body.String())
	}
}

func TestExportNotReady(t *testing.T) {
	h, st := newTestAPI(t, &stubSource{}, &stubExtractor{}, &stubExporter{})
	createSession(t, st, &storage.Session{ID: "ses-1", Project: discovery.Repository{ID: "p"}, Status: storage.StatusPending})
	rec := do(h, http.MethodPost, "/api/sessions/ses-1/export/ao", `{"format":"markdown"}`)
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, body: %s", rec.Code, rec.Body.String())
	}
}

func TestExportOK(t *testing.T) {
	h, st := newTestAPI(t, &stubSource{}, &stubExtractor{}, &stubExporter{artifact: "# AO\n"})
	createSession(t, st, &storage.Session{ID: "ses-1", Project: discovery.Repository{ID: "p"}, Status: storage.StatusReady, Context: validDC()})

	rec := do(h, http.MethodPost, "/api/sessions/ses-1/export/ao", `{"format":"markdown"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body: %s", rec.Code, rec.Body.String())
	}
	var resp exportResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	if resp.Artifact != "# AO\n" || resp.Format != "markdown" {
		t.Fatalf("response = %+v", resp)
	}
}

func TestExportExporterError(t *testing.T) {
	h, st := newTestAPI(t, &stubSource{}, &stubExtractor{}, &stubExporter{err: errors.New("ao exporter not implemented")})
	createSession(t, st, &storage.Session{ID: "ses-1", Project: discovery.Repository{ID: "p"}, Status: storage.StatusReady, Context: validDC()})
	rec := do(h, http.MethodPost, "/api/sessions/ses-1/export/ao", `{"format":"json"}`)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, body: %s", rec.Code, rec.Body.String())
	}
}

// ---------------------------------------------------------------------------
// CORS / misc
// ---------------------------------------------------------------------------

func TestCORSAllowedOrigin(t *testing.T) {
	h, _ := newTestAPI(t, &stubSource{}, &stubExtractor{}, &stubExporter{})
	req := httptest.NewRequest(http.MethodOptions, "/api/projects/inspect", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	req.Header.Set("Access-Control-Request-Method", "POST")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("preflight status = %d", rec.Code)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:5173" {
		t.Fatalf("ACAO = %q", got)
	}
	if !strings.Contains(rec.Header().Get("Access-Control-Allow-Methods"), "POST") {
		t.Fatalf("allow-methods = %q", rec.Header().Get("Access-Control-Allow-Methods"))
	}
}

func TestCORS127OriginEchoed(t *testing.T) {
	h, _ := newTestAPI(t, &stubSource{}, &stubExtractor{}, &stubExporter{})
	rec := do(h, http.MethodGet, "/api/sessions/nope", "")
	// no Origin: no CORS headers, normal 404 JSON
	if rec.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("unexpected ACAO without origin")
	}

	req := httptest.NewRequest(http.MethodGet, "/api/sessions/nope", nil)
	req.Header.Set("Origin", "http://127.0.0.1:5173")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "http://127.0.0.1:5173" {
		t.Fatalf("ACAO = %q", got)
	}
}

func TestCORSDisallowedOrigin(t *testing.T) {
	h, _ := newTestAPI(t, &stubSource{}, &stubExtractor{}, &stubExporter{})
	req := httptest.NewRequest(http.MethodGet, "/api/sessions/nope", nil)
	req.Header.Set("Origin", "http://evil.example")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("ACAO must not be set for disallowed origin")
	}
}

func TestUnknownRouteJSONError(t *testing.T) {
	h, _ := newTestAPI(t, &stubSource{}, &stubExtractor{}, &stubExporter{})
	rec := do(h, http.MethodGet, "/api/does-not-exist", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d", rec.Code)
	}
	body := decodeError(t, rec)
	if body.Error.Code != "not_found" {
		t.Fatalf("error code = %q", body.Error.Code)
	}
}
