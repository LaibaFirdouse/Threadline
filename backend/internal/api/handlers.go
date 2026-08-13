package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"time"

	"threadline/internal/context"
	"threadline/internal/discovery"
	"threadline/internal/history"
	"threadline/internal/storage"
)

// ---------------------------------------------------------------------------
// POST /api/projects/inspect
// ---------------------------------------------------------------------------

type inspectRequest struct {
	Path string `json:"path"`
}

type inspectResponse struct {
	Repository discovery.Repository `json:"repository"`
	Git        gitInfoResponse      `json:"git"`
}

// gitInfoResponse is the frozen git view: branch + head.
type gitInfoResponse struct {
	Branch string `json:"branch"`
	Head   string `json:"head"`
}

// handleInspect inspects a local repository path: git identity (worktree,
// branch, HEAD) plus the OpenCode repositories the source associates with it.
func (s *Server) handleInspect(w http.ResponseWriter, r *http.Request) {
	var req inspectRequest
	if err := decodeBody(w, r, &req); err != nil {
		return
	}
	if req.Path == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "path is required")
		return
	}
	abs, err := filepath.Abs(req.Path)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid path: "+err.Error())
		return
	}
	if !discovery.IsDir(abs) {
		writeError(w, http.StatusBadRequest, "bad_request", "path is not a directory: "+abs)
		return
	}

	gi, err := discovery.InspectGit(abs)
	if err != nil {
		if errors.Is(err, discovery.ErrNotRepository) {
			writeError(w, http.StatusBadRequest, "bad_request", "not a git repository: "+err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "internal", "failed reading git info: "+err.Error())
		return
	}

	// OpenCode association (stub until the adapter lands; returns a repo
	// synthesized from the local git identity).
	repos, err := s.source.Inspect(r.Context(), abs)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "source inspection failed: "+err.Error())
		return
	}

	repo := pickRepository(repos, gi.Root, abs)
	for _, candidate := range repos {
		s.registerProject(candidate)
	}
	s.registerProject(repo)

	writeJSON(w, http.StatusOK, inspectResponse{
		Repository: repo,
		Git:        gitInfoResponse{Branch: gi.Branch, Head: gi.Head},
	})
}

// pickRepository chooses the repository to return: the one whose worktree is
// the git root, else the first source record, else a synthesized record so the
// flow works even when the source has no OpenCode association yet.
func pickRepository(repos []discovery.Repository, root, abs string) discovery.Repository {
	for _, repo := range repos {
		if repo.Worktree == root {
			return repo
		}
	}
	if len(repos) > 0 {
		return repos[0]
	}
	return discovery.Repository{
		ID:       discovery.LocalID(root),
		Path:     abs,
		Worktree: root,
		VCS:      "git",
	}
}

// ---------------------------------------------------------------------------
// POST /api/projects/{id}/discover-opencode
// ---------------------------------------------------------------------------

type discoverRequest struct {
	SessionIDs    []string `json:"sessionIds"`
	HasSessionIDs bool     // whether "sessionIds" was present (even if empty)
}

// UnmarshalJSON distinguishes Mode A ("{}" / absent key) from Mode B
// ("sessionIds" present, possibly empty → explicit confirmation request).
func (d *discoverRequest) UnmarshalJSON(data []byte) error {
	var raw struct {
		SessionIDs *[]string `json:"sessionIds"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	if raw.SessionIDs != nil {
		d.SessionIDs = *raw.SessionIDs
		d.HasSessionIDs = true
	}
	return nil
}

type discoverResponse struct {
	Candidates []discovery.Session `json:"candidates"`
}

type sessionResponse struct {
	Session *storage.Session `json:"session"`
}

// handleDiscoverOpenCode has two modes:
//   - {}                     lists candidate OpenCode sessions (Mode A);
//   - {"sessionIds":[...]}   confirms the selection (explicit user
//     confirmation) and creates the Threadline session (Mode B).
func (s *Server) handleDiscoverOpenCode(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	repo, ok := s.projectByID(id)
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", "unknown project: "+id)
		return
	}

	candidates, err := s.source.Discover(r.Context(), repo)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "source discovery failed: "+err.Error())
		return
	}

	var req discoverRequest
	if err := decodeBody(w, r, &req); err != nil {
		return
	}

	// Mode A: list candidates (no sessionIds in the request).
	if !req.HasSessionIDs {
		writeJSON(w, http.StatusOK, discoverResponse{Candidates: candidates})
		return
	}

	// Mode B: explicit user confirmation of session selection.
	if len(req.SessionIDs) == 0 {
		writeError(w, http.StatusBadRequest, "bad_request", "sessionIds must be non-empty")
		return
	}
	known := map[string]bool{}
	for _, c := range candidates {
		known[c.ID] = true
	}
	for _, sid := range req.SessionIDs {
		if !known[sid] {
			writeError(w, http.StatusBadRequest, "bad_request", "unknown session id: "+sid)
			return
		}
	}

	sess := &storage.Session{
		ID:               req.SessionIDs[0], // threadline id = primary opencode session id (frozen)
		Project:          repo,
		SourceSessionIDs: append([]string(nil), req.SessionIDs...),
		Status:           storage.StatusPending,
		CreatedAt:        time.Now().UTC().Format(time.RFC3339),
	}
	if err := s.store.Create(r.Context(), sess); err != nil {
		if errors.Is(err, storage.ErrConflict) {
			// Idempotent confirm: re-selecting an already-created Threadline
			// session returns it so the UI can continue into analyze/review
			// without a dead-end 409 (integration: main user flow).
			existing, getErr := s.store.Get(r.Context(), sess.ID)
			if getErr != nil {
				writeError(w, http.StatusInternalServerError, "internal", "read existing session: "+getErr.Error())
				return
			}
			// Refresh source selection / project association from this confirm.
			existing.Project = repo
			existing.SourceSessionIDs = append([]string(nil), req.SessionIDs...)
			if updErr := s.store.Update(r.Context(), existing); updErr != nil {
				writeError(w, http.StatusInternalServerError, "internal", "update existing session: "+updErr.Error())
				return
			}
			writeJSON(w, http.StatusOK, sessionResponse{Session: existing})
			return
		}
		writeError(w, http.StatusInternalServerError, "internal", "create session: "+err.Error())
		return
	}

	// Refresh timestamps set by the store for the response.
	created, err := s.store.Get(r.Context(), sess.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "read session: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, sessionResponse{Session: created})
}

// ---------------------------------------------------------------------------
// POST /api/sessions/{id}/analyze
// ---------------------------------------------------------------------------

type analyzeResponse struct {
	SessionID string                      `json:"sessionId"`
	Status    string                      `json:"status"`
	Context   *context.DevelopmentContext `json:"context,omitempty"`
	Error     string                      `json:"error,omitempty"`
}

// handleAnalyze orchestrates the pipeline for one Threadline session:
// discovering -> reading -> normalizing -> extracting -> validating ->
// preparing -> ready (or failed). Synchronous for MVP; every stage is
// persisted so the frontend can poll GET /api/sessions/{id}.
func (s *Server) handleAnalyze(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	sess, err := s.store.Get(r.Context(), id)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "unknown session: "+id)
			return
		}
		writeError(w, http.StatusInternalServerError, "internal", "read session: "+err.Error())
		return
	}
	if storage.RunningStatuses[sess.Status] {
		writeError(w, http.StatusConflict, "conflict", "analysis already running (status: "+sess.Status+")")
		return
	}

	fail := func(stage string, stageErr error) {
		sess.Status = storage.StatusFailed
		sess.Error = stage + ": " + stageErr.Error()
		sess.Progress = "failed"
		sess.Context = nil
		_ = s.store.Update(r.Context(), sess)
		writeJSON(w, http.StatusOK, analyzeResponse{SessionID: id, Status: storage.StatusFailed, Error: sess.Error})
	}
	setStage := func(status, progress string) bool {
		sess.Status = status
		sess.Progress = progress
		if err := s.store.Update(r.Context(), sess); err != nil {
			writeError(w, http.StatusInternalServerError, "internal", "update session: "+err.Error())
			return false
		}
		return true
	}

	// discovering: confirm the repository is associated with the source.
	if !setStage(storage.StatusDiscovering, "Discovering OpenCode history for project") {
		return
	}
	if _, err := s.source.Inspect(r.Context(), sess.Project.Path); err != nil {
		fail("discovering", err)
		return
	}

	// reading: pull canonical events per source session via the adapter.
	if !setStage(storage.StatusReading, "Reading source sessions") {
		return
	}
	var events []history.HistoryEvent
	for i, sid := range sess.SourceSessionIDs {
		if !setStage(storage.StatusReading, fmt.Sprintf("Reading source session %d of %d", i+1, len(sess.SourceSessionIDs))) {
			return
		}
		evs, err := s.source.ReadSession(r.Context(), sid)
		if err != nil {
			fail("reading", err)
			return
		}
		events = append(events, evs...)
	}

	// normalizing: validate + chronological order (history.Normalize).
	if !setStage(storage.StatusNormalizing, "Normalizing events") {
		return
	}
	events, err = history.Normalize(events)
	if err != nil {
		fail("normalizing", err)
		return
	}

	// extracting: the context-engine extractor consumes only canonical events.
	if !setStage(storage.StatusExtracting, "Extracting context") {
		return
	}
	dc, err := s.extractor.Analyze(r.Context(), sess.ID, events)
	if err != nil {
		fail("extracting", err)
		return
	}

	// validating: structural evidence validation (enums, non-empty evidence).
	if !setStage(storage.StatusValidating, "Validating evidence") {
		return
	}
	if err := validateContext(dc); err != nil {
		fail("validating", err)
		return
	}

	// preparing: attach the portable context and mark the session ready.
	if !setStage(storage.StatusPreparing, "Preparing portable context") {
		return
	}
	normalizeSections(dc)
	sess.Context = dc
	if !setStage(storage.StatusReady, "Ready") {
		return
	}
	writeJSON(w, http.StatusOK, analyzeResponse{SessionID: id, Status: storage.StatusReady, Context: dc})
}

// ---------------------------------------------------------------------------
// GET /api/sessions/{id}
// ---------------------------------------------------------------------------

func (s *Server) handleGetSession(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	sess, err := s.store.Get(r.Context(), id)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "unknown session: "+id)
			return
		}
		writeError(w, http.StatusInternalServerError, "internal", "read session: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, sess)
}

// ---------------------------------------------------------------------------
// PUT /api/sessions/{id}/context
// ---------------------------------------------------------------------------

type putContextRequest struct {
	Context json.RawMessage `json:"context"`
}

type putContextResponse struct {
	SessionID string                      `json:"sessionId"`
	Context   *context.DevelopmentContext `json:"context"`
}

// handlePutContext replaces the session's editable context (the ten sections).
// Validation: known sections only; every item has non-empty evidence and valid
// confidence/status/kind enums.
func (s *Server) handlePutContext(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	sess, err := s.store.Get(r.Context(), id)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "unknown session: "+id)
			return
		}
		writeError(w, http.StatusInternalServerError, "internal", "read session: "+err.Error())
		return
	}

	var req putContextRequest
	if err := decodeBody(w, r, &req); err != nil {
		return
	}
	if len(req.Context) == 0 || string(req.Context) == "null" {
		writeError(w, http.StatusBadRequest, "bad_request", "context is required")
		return
	}

	// "Known sections only": reject any top-level key that is not one of the
	// ten frozen sections, while staying lenient inside items.
	var sections map[string]json.RawMessage
	if err := json.Unmarshal(req.Context, &sections); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid context: "+err.Error())
		return
	}
	for key := range sections {
		if !contextSections[key] {
			writeError(w, http.StatusBadRequest, "bad_request", "unknown context section: "+key)
			return
		}
	}

	var dc context.DevelopmentContext
	if err := json.Unmarshal(req.Context, &dc); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid context: "+err.Error())
		return
	}
	normalizeSections(&dc)
	if err := validateContext(&dc); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid context: "+err.Error())
		return
	}

	sess.Context = &dc
	if err := s.store.Update(r.Context(), sess); err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "update session: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, putContextResponse{SessionID: id, Context: &dc})
}

// ---------------------------------------------------------------------------
// POST /api/sessions/{id}/save
// ---------------------------------------------------------------------------

type saveResponse struct {
	SessionID string                   `json:"sessionId"`
	Written   []string                 `json:"written"`
	Manifest  *storage.ContextManifest `json:"manifest"`
}

// handleSave writes .threadline/context.md + .threadline/manifest.json into
// the repository worktree root for a ready session.
func (s *Server) handleSave(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	sess, err := s.store.Get(r.Context(), id)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "unknown session: "+id)
			return
		}
		writeError(w, http.StatusInternalServerError, "internal", "read session: "+err.Error())
		return
	}
	if sess.Status != storage.StatusReady {
		writeError(w, http.StatusConflict, "conflict", "session not ready (status: "+sess.Status+")")
		return
	}
	if sess.Project.Worktree == "" {
		writeError(w, http.StatusInternalServerError, "internal", "session has no repository worktree")
		return
	}

	written, manifest, err := storage.SaveRepoArtifacts(sess.Project.Worktree, sess)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "save failed: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, saveResponse{SessionID: id, Written: written, Manifest: manifest})
}

// ---------------------------------------------------------------------------
// POST /api/sessions/{id}/export/ao
// ---------------------------------------------------------------------------

type exportRequest struct {
	Format string `json:"format"`
}

type exportResponse struct {
	SessionID string `json:"sessionId"`
	Format    string `json:"format"`
	Artifact  string `json:"artifact"`
}

// handleExport generates an AO-ready continuation artifact from the session's
// DevelopmentContext. The backend always returns content; clipboard handling
// is a frontend concern.
func (s *Server) handleExport(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	sess, err := s.store.Get(r.Context(), id)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "unknown session: "+id)
			return
		}
		writeError(w, http.StatusInternalServerError, "internal", "read session: "+err.Error())
		return
	}

	var req exportRequest
	if err := decodeBody(w, r, &req); err != nil {
		return
	}
	if !ExportFormats[req.Format] {
		writeError(w, http.StatusBadRequest, "bad_request", "unsupported format (want clipboard|markdown|json)")
		return
	}
	if sess.Status != storage.StatusReady {
		writeError(w, http.StatusConflict, "conflict", "session not ready (status: "+sess.Status+")")
		return
	}
	if sess.Context == nil {
		writeError(w, http.StatusConflict, "conflict", "session has no context")
		return
	}

	artifact, err := s.exporter.Export(r.Context(), sess.Context, req.Format)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "export failed: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, exportResponse{SessionID: id, Format: req.Format, Artifact: artifact})
}
