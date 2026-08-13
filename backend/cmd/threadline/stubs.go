// Stub implementations of the frozen leaf interfaces, wired in main.go until
// the leaf workers land.
//
// INTEGRATION NOTES (for the integration worker; see docs/workers/backend.md
// "main.go wiring"): replace these types with the real constructors —
//
//   - stubSource   -> opencode.New(dbPath)            (returns discovery.OpenCodeSource)
//   - stubProvider -> the context-engine provider     (context.Provider)
//   - stubExtractor-> the context-engine extractor    (context.Extractor)
//   - stubExporter -> the ao exporter (adapt ao.Format to the api.Exporter
//     string format if needed)
//
// Do NOT change the api.Server constructor or the frozen interface signatures
// to match these stubs; they already satisfy the interfaces as-is.
package main

import (
	"context"
	"errors"

	tcontext "threadline/internal/context"
	"threadline/internal/discovery"
	"threadline/internal/history"
)

// errAdapterNotImplemented is the clear error returned by the stub source for
// ReadSession until the OpenCode adapter lands.
var errAdapterNotImplemented = errors.New("opencode adapter not implemented: wire opencode.New(dbPath) in main.go (integration worker)")

// stubSource satisfies discovery.OpenCodeSource using local git inspection
// only; it has no knowledge of opencode.db (that belongs to the adapter).
type stubSource struct{}

func (s *stubSource) Inspect(ctx context.Context, path string) ([]discovery.Repository, error) {
	gi, err := discovery.InspectGit(path)
	if err != nil {
		return nil, err
	}
	return []discovery.Repository{{
		ID:       discovery.LocalID(gi.Root),
		Path:     path,
		Worktree: gi.Root,
		VCS:      gi.VCS,
	}}, nil
}

func (s *stubSource) Discover(ctx context.Context, repo discovery.Repository) ([]discovery.Session, error) {
	// STUB: one clearly-labeled placeholder candidate so the full route flow
	// (inspect -> discover -> create session -> analyze) can be exercised end
	// to end. The real adapter returns sessions from opencode.db.
	return []discovery.Session{{
		ID:        "stub-session",
		Title:     "STUB: OpenCode adapter not wired (integration worker replaces)",
		Directory: repo.Worktree,
		Path:      repo.Path,
	}}, nil
}

func (s *stubSource) ReadSession(ctx context.Context, sessionID string) ([]history.HistoryEvent, error) {
	return nil, errAdapterNotImplemented
}

// stubProvider satisfies context.Provider by always falling back to
// heuristics: ErrUnavailable tells the extractor not to rely on AI.
type stubProvider struct{}

func (p *stubProvider) Summarize(req tcontext.SummarizeRequest) (tcontext.SummarizeResponse, error) {
	return tcontext.SummarizeResponse{}, tcontext.ErrUnavailable
}

// stubExtractor satisfies context.Extractor but does not implement extraction;
// the context-engine worker provides the real implementation.
type stubExtractor struct {
	provider tcontext.Provider // retained for the future extractor
}

func (e *stubExtractor) Analyze(ctx context.Context, sessionID string, events []history.HistoryEvent) (*tcontext.DevelopmentContext, error) {
	return nil, errors.New("context extraction not implemented: wire the context-engine extractor in main.go (integration worker)")
}

// stubExporter satisfies api.Exporter but does not render; the AO-exporter
// worker provides the real implementation.
type stubExporter struct{}

func (e *stubExporter) Export(ctx context.Context, dc *tcontext.DevelopmentContext, format string) (string, error) {
	return "", errors.New("ao exporter not implemented: wire the ao exporter in main.go (integration worker)")
}
