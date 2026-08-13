package api

import (
	"net/http"

	"threadline/internal/discovery"
)

// mux builds the exact, frozen route table (docs/architecture.md §5). No other
// endpoints exist. Path parameters use Go 1.22+ ServeMux wildcards.
func (s *Server) mux() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/projects/inspect", s.handleInspect)
	mux.HandleFunc("POST /api/projects/{id}/discover-opencode", s.handleDiscoverOpenCode)

	mux.HandleFunc("POST /api/sessions/{id}/analyze", s.handleAnalyze)
	mux.HandleFunc("GET /api/sessions/{id}", s.handleGetSession)
	mux.HandleFunc("PUT /api/sessions/{id}/context", s.handlePutContext)
	mux.HandleFunc("POST /api/sessions/{id}/save", s.handleSave)
	mux.HandleFunc("POST /api/sessions/{id}/export/ao", s.handleExport)

	// Unknown paths return the documented JSON error shape instead of the
	// ServeMux text/plain default.
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "not_found", "unknown route")
	})
	return mux
}

// registerProject records an inspected repository so the discover endpoint can
// look it up by id.
func (s *Server) registerProject(repo discovery.Repository) {
	s.projectsMu.Lock()
	defer s.projectsMu.Unlock()
	if repo.ID != "" {
		s.projects[repo.ID] = repo
	}
}

// projectByID returns a previously inspected repository, or ok=false.
func (s *Server) projectByID(id string) (discovery.Repository, bool) {
	s.projectsMu.Lock()
	defer s.projectsMu.Unlock()
	repo, ok := s.projects[id]
	return repo, ok
}
