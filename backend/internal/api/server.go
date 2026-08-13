// Package api exposes the Threadline HTTP API (frozen route table in
// docs/architecture.md §5) over the standard library net/http. It wires the
// storage.Store, discovery.OpenCodeSource, context.Extractor and an exporter
// into the handlers.
package api

import (
	"context"
	"net/http"
	"sync"

	tcontext "threadline/internal/context"
	"threadline/internal/discovery"
	"threadline/internal/storage"
)

// Exporter renders an AO-ready artifact from a DevelopmentContext. It mirrors
// the frozen ao.Exporter contract (docs/workers/backend.md §5) but uses a
// plain string format so the backend stub satisfies it and the integration
// worker can adapt the real ao package's ao.Format with a one-line wrapper in
// main.go.
type Exporter interface {
	// Export renders the artifact. The returned string is the exact content to
	// copy to the clipboard or save to a file.
	Export(ctx context.Context, dc *tcontext.DevelopmentContext, format string) (string, error)
}

// ExportFormats are the accepted values for the export/ao request.
var ExportFormats = map[string]bool{
	"clipboard": true, // content ready to copy
	"markdown":  true, // Markdown continuation artifact
	"json":      true, // DevelopmentContext JSON
}

// Server assembles the HTTP API. It is built by main.go from the store, the
// OpenCode source, the extractor and the exporter, and served via Routes().
type Server struct {
	store     storage.Store
	source    discovery.OpenCodeSource
	extractor tcontext.Extractor
	exporter  Exporter

	projectsMu sync.Mutex
	projects   map[string]discovery.Repository // id -> inspected repository
}

// New builds the API server. source/extractor/exporter are wired by main.go;
// until the leaf workers land they are the stubs in backend/cmd/threadline.
func New(store storage.Store, source discovery.OpenCodeSource, extractor tcontext.Extractor, exporter Exporter) *Server {
	return &Server{
		store:     store,
		source:    source,
		extractor: extractor,
		exporter:  exporter,
		projects:  map[string]discovery.Repository{},
	}
}

// Routes returns the fully-assembled http.Handler: the exact route table
// wrapped in CORS, request logging and panic recovery.
func (s *Server) Routes() http.Handler {
	return withMiddleware(s.mux())
}
