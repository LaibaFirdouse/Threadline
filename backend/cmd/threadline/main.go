// Command threadline starts the Threadline Go backend.
//
// It assembles the HTTP API (backend/internal/api) from the frozen leaf
// interfaces (docs/workers/backend.md) using LOCAL STUB implementations until
// the OpenCode-adapter / context-engine / AO-exporter workers land. The
// integration worker replaces the stubs in stubs.go with the real
// constructors; nothing else needs to change.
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
	"threadline/internal/storage"
)

func main() {
	addr := envOr("THREADLINE_ADDR", "127.0.0.1:8787")
	dataDir := defaultDataDir()

	store, err := storage.New(dataDir)
	if err != nil {
		log.Fatalf("threadline: init store: %v", err)
	}

	// Leaf interfaces: stubs until the adapter/context-engine/exporter workers
	// land (see stubs.go for integration notes).
	source := &stubSource{}
	provider := &stubProvider{}
	extractor := &stubExtractor{provider: provider}
	exporter := &stubExporter{}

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
		log.Printf("threadline opencode db (used by adapter): %s", defaultOpenCodeDBPath())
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
// The OpenCode adapter consumes this read-only; the backend stub does not
// touch it, but the path is logged so the integration worker knows the source.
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
