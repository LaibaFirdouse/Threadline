// Command threadline starts the Threadline Go backend.
//
// It assembles the HTTP API (backend/internal/api) from the frozen leaf
// interfaces (docs/workers/backend.md): the OpenCode adapter
// (backend/internal/sources/opencode), the context engine
// (backend/internal/context), and the AO exporter
// (backend/internal/exporters/ao). The API routes and wire shapes are frozen
// in docs/architecture.md §5.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"threadline/internal/api"
	tcontext "threadline/internal/context"
	"threadline/internal/exporters/ao"
	"threadline/internal/sources/opencode"
	"threadline/internal/storage"
)

func main() {
	addr := envOr("THREADLINE_ADDR", "127.0.0.1:8787")
	dataDir := defaultDataDir()

	store, err := storage.New(dataDir)
	if err != nil {
		log.Fatalf("threadline: init store: %v", err)
	}

	// Leaf interfaces (docs/workers/backend.md "main.go wiring"): the real
	// adapter, extractor, and exporter replace the backend stubs.
	dbPath := defaultOpenCodeDBPath()
	source, err := opencode.New(dbPath)
	if err != nil {
		log.Fatalf("threadline: opencode adapter: %v (set THREADLINE_OPENCODE_DB to point at an OpenCode store)", err)
	}
	if c, ok := source.(interface{ Close() error }); ok {
		defer func() {
			if err := c.Close(); err != nil {
				log.Printf("threadline: close opencode store: %v", err)
			}
		}()
	}

	// The context engine is deterministic and offline: the default Noop
	// provider reports ErrUnavailable, so analysis always falls back to
	// heuristics and never depends on an AI service (docs/workers/context-engine.md).
	extractor := tcontext.NewHeuristicExtractor(tcontext.NoopProvider{})

	// The AO exporter renders the continuation artifact from a validated
	// DevelopmentContext; the adapter translates the frozen api.Exporter
	// string format into the ao.Format type.
	exporter := &aoExporter{exporter: ao.New()}

	srv := api.New(store, source, extractor, exporter)

	httpSrv := &http.Server{
		Addr:              addr,
		Handler:           srv.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		log.Printf("threadline backend listening on http://%s", addr)
		log.Printf("threadline data dir: %s", dataDir)
		log.Printf("threadline opencode db: %s", dbPath)
		errCh <- httpSrv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("threadline: server error: %v", err)
		}
	case <-ctx.Done():
		log.Printf("threadline: shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := httpSrv.Shutdown(shutdownCtx); err != nil {
			log.Printf("threadline: shutdown error: %v", err)
		}
	}
}

// aoExporter adapts the frozen api.Exporter (string format) to the real
// ao.Exporter (ao.Format). The api package deliberately keeps a plain string
// format so the backend stub could satisfy the interface; the real exporter
// validates the value at render time (docs/workers/backend.md §5).
type aoExporter struct {
	exporter ao.Exporter
}

// Export renders the AO-ready artifact, translating the API's string format
// into the exporter's ao.Format.
func (a *aoExporter) Export(ctx context.Context, dc *tcontext.DevelopmentContext, format string) (string, error) {
	return a.exporter.Export(ctx, dc, ao.Format(format))
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// defaultDataDir returns THREADLINE_DATA_DIR, else $XDG_DATA_HOME/threadline,
// else ~/.local/share/threadline. Session JSON files are stored here.
func defaultDataDir() string {
	if v := os.Getenv("THREADLINE_DATA_DIR"); v != "" {
		return v
	}
	return filepath.Join(dataHome(), "threadline")
}

// defaultOpenCodeDBPath returns THREADLINE_OPENCODE_DB, else
// $XDG_DATA_HOME/opencode/opencode.db, else ~/.local/share/opencode/opencode.db.
// The OpenCode adapter consumes this read-only.
func defaultOpenCodeDBPath() string {
	if v := os.Getenv("THREADLINE_OPENCODE_DB"); v != "" {
		return v
	}
	return filepath.Join(dataHome(), "opencode", "opencode.db")
}

func dataHome() string {
	if v := os.Getenv("XDG_DATA_HOME"); v != "" {
		return v
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "."
	}
	return filepath.Join(home, ".local", "share")
}

// compile-time check that the adapter satisfies the API's exporter contract.
var _ api.Exporter = (*aoExporter)(nil)
