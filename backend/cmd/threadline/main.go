// Command threadline runs the Threadline Go backend: a local HTTP service
// (JSON over 127.0.0.1) that owns source adapters, history normalization,
// context extraction, evidence validation, AO export, and local session state.
//
// The frontend talks to this service only over local HTTP. See
// docs/architecture.md for the API contract.
//
// Port: 8470 by default, overridable via THREADLINE_PORT.
package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
)

// Version is the backend version reported by GET /api/health.
const Version = "0.1.0"

// ServiceName is the backend service identifier reported by GET /api/health.
const ServiceName = "threadline-backend"

// DefaultPort is used when THREADLINE_PORT is not set.
const DefaultPort = "8470"

type healthResponse struct {
	Status  string `json:"status"`
	Service string `json:"service"`
	Version string `json:"version"`
}

type apiError struct {
	Error  string `json:"error"`
	Status string `json:"status"`
}

// newMux builds the HTTP router for the Threadline API (Go 1.22+ method and
// wildcard patterns). Session endpoints are registered but return 501 for now.
func newMux() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", handleHealth)
	mux.HandleFunc("POST /api/sessions/import", notImplemented("import session"))
	mux.HandleFunc("POST /api/sessions/{id}/analyze", notImplemented("analyze session"))
	mux.HandleFunc("GET /api/sessions/{id}", notImplemented("get session"))
	mux.HandleFunc("POST /api/sessions/{id}/export/ao", notImplemented("export AO continuation context"))

	return corsMiddleware(mux)
}

// handleHealth reports liveness: 200 {"status":"ok","service":...,"version":...}.
func handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, healthResponse{
		Status:  "ok",
		Service: ServiceName,
		Version: Version,
	})
}

// notImplemented returns a handler that answers 501 with a JSON error body,
// matching the architecture's session endpoints until they are implemented.
func notImplemented(endpoint string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusNotImplemented, apiError{
			Error:  endpoint + " is not implemented yet",
			Status: "not_implemented",
		})
	}
}

// corsMiddleware applies a minimal CORS allow-list for localhost development
// (the Vite dev server and the Electron renderer). This is not authentication.
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if isAllowedOrigin(origin) {
			h := w.Header()
			h.Set("Access-Control-Allow-Origin", origin)
			h.Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			h.Set("Access-Control-Allow-Headers", "Content-Type")
			h.Add("Vary", "Origin")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// isAllowedOrigin reports whether origin may call the API. Allowed: any
// http(s) origin on localhost/127.0.0.1 (any port, covers Vite dev server and
// Electron renderer during local development) and the "null" origin sent by
// file:// pages in the packaged Electron shell.
func isAllowedOrigin(origin string) bool {
	if origin == "" {
		return true // same-origin / non-browser requests are not CORS-bound
	}
	if origin == "null" {
		return true // file:// pages in the packaged Electron renderer
	}
	u, err := url.Parse(origin)
	if err != nil {
		return false
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	return host == "localhost" || host == "127.0.0.1" || host == "::1"
}

// writeJSON writes v as a JSON response with the given status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("writeJSON: encode response: %v", err)
	}
}

func main() {
	port := os.Getenv("THREADLINE_PORT")
	if port == "" {
		port = DefaultPort
	}
	addr := "127.0.0.1:" + port

	srv := &http.Server{
		Addr:    addr,
		Handler: newMux(),
	}

	log.Printf("%s v%s listening on http://%s (local only)", ServiceName, Version, addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("server: %v", err)
	}
}
