package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(newMux())
}

func getJSON(t *testing.T, client *http.Client, url string) (*http.Response, []byte) {
	t.Helper()
	res, err := client.Get(url)
	if err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}
	t.Cleanup(func() { res.Body.Close() })
	var buf strings.Builder
	if _, err := io.Copy(&buf, res.Body); err != nil {
		t.Fatalf("read body: %v", err)
	}
	return res, []byte(buf.String())
}

func TestHealthEndpoint(t *testing.T) {
	srv := newTestServer(t)

	res, body := getJSON(t, srv.Client(), srv.URL+"/api/health")
	if res.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/health status = %d, want 200 (body: %s)", res.StatusCode, body)
	}
	if ct := res.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}

	var health healthResponse
	if err := json.Unmarshal(body, &health); err != nil {
		t.Fatalf("decode health body %s: %v", body, err)
	}
	if health.Status != "ok" {
		t.Errorf("status = %q, want %q", health.Status, "ok")
	}
	if health.Service != ServiceName {
		t.Errorf("service = %q, want %q", health.Service, ServiceName)
	}
	if health.Version != Version {
		t.Errorf("version = %q, want %q", health.Version, Version)
	}
}

func TestSessionEndpointsReturnNotImplemented(t *testing.T) {
	srv := newTestServer(t)
	cases := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{"import", http.MethodPost, "/api/sessions/import", `{"source":"opencode","path":"/tmp/session.json"}`},
		{"analyze", http.MethodPost, "/api/sessions/session-1/analyze", ""},
		{"get", http.MethodGet, "/api/sessions/session-1", ""},
		{"export_ao", http.MethodPost, "/api/sessions/session-1/export/ao", ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var req *http.Request
			var err error
			if tc.body != "" {
				req, err = http.NewRequest(tc.method, srv.URL+tc.path, strings.NewReader(tc.body))
			} else {
				req, err = http.NewRequest(tc.method, srv.URL+tc.path, nil)
			}
			if err != nil {
				t.Fatalf("new request: %v", err)
			}
			res, err := srv.Client().Do(req)
			if err != nil {
				t.Fatalf("%s %s: %v", tc.method, tc.path, err)
			}
			defer res.Body.Close()

			if res.StatusCode != http.StatusNotImplemented {
				t.Fatalf("%s %s status = %d, want 501", tc.method, tc.path, res.StatusCode)
			}

			var apiErr apiError
			if err := json.NewDecoder(res.Body).Decode(&apiErr); err != nil {
				t.Fatalf("decode error body: %v", err)
			}
			if apiErr.Error == "" {
				t.Error("error body has empty error message")
			}
			if apiErr.Status != "not_implemented" {
				t.Errorf("error body status = %q, want %q", apiErr.Status, "not_implemented")
			}
		})
	}
}

func TestWildcardSessionID(t *testing.T) {
	srv := newTestServer(t)
	res, body := getJSON(t, srv.Client(), srv.URL+"/api/sessions/any-id-with-dashes")
	if res.StatusCode != http.StatusNotImplemented {
		t.Fatalf("wildcard session GET status = %d, want 501 (body: %s)", res.StatusCode, body)
	}
}

func TestCORSPreflightAllowedOrigins(t *testing.T) {
	srv := newTestServer(t)
	for _, origin := range []string{
		"http://localhost:5173", // Vite dev server (default port)
		"http://127.0.0.1:5173",
		"http://localhost:4173", // Vite preview
		"http://127.0.0.1:9999", // any localhost dev port
	} {
		req, err := http.NewRequest(http.MethodOptions, srv.URL+"/api/sessions/import", nil)
		if err != nil {
			t.Fatalf("new request: %v", err)
		}
		req.Header.Set("Origin", origin)
		req.Header.Set("Access-Control-Request-Method", "POST")

		res, err := srv.Client().Do(req)
		if err != nil {
			t.Fatalf("preflight for %s: %v", origin, err)
		}
		res.Body.Close()

		if res.StatusCode != http.StatusNoContent {
			t.Errorf("preflight for %s status = %d, want 204", origin, res.StatusCode)
		}
		if got := res.Header.Get("Access-Control-Allow-Origin"); got != origin {
			t.Errorf("preflight for %s ACAO = %q, want %q", origin, got, origin)
		}
	}
}

func TestCORSPreflightRejectsForeignOrigin(t *testing.T) {
	srv := newTestServer(t)
	req, err := http.NewRequest(http.MethodOptions, srv.URL+"/api/sessions/import", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Origin", "http://evil.example")

	res, err := srv.Client().Do(req)
	if err != nil {
		t.Fatalf("preflight: %v", err)
	}
	res.Body.Close()

	if got := res.Header.Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("ACAO = %q for foreign origin, want empty", got)
	}
}
