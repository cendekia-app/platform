package server_test

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/server"
)

func newRouter() http.Handler {
	return server.NewRouter(server.Options{
		Unit:    "api",
		Version: "test",
		Timeout: time.Second,
		Log:     slog.New(slog.DiscardHandler),
	})
}

func TestHealth(t *testing.T) {
	t.Parallel()
	rec := httptest.NewRecorder()
	newRouter().ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	var body map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body["unit"] != "api" {
		t.Fatalf("unexpected body %v", body)
	}
}

func TestPanicBecomesProblem(t *testing.T) {
	t.Parallel()
	r := server.NewRouter(server.Options{Unit: "api", Timeout: time.Second, Log: slog.New(slog.DiscardHandler)})
	r.API().HandleFunc("GET /api/boom", func(http.ResponseWriter, *http.Request) { panic("boom") })
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/boom", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/problem+json" {
		t.Fatalf("content type %q", ct)
	}
}

func TestAPIMiddlewareWrapsOnlyAPI(t *testing.T) {
	t.Parallel()
	deny := func(http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusUnauthorized) })
	}
	r := server.NewRouter(server.Options{
		Unit: "api", Timeout: time.Second, Log: slog.New(slog.DiscardHandler),
		APIMiddleware: []server.Middleware{deny},
	})
	r.API().HandleFunc("GET /api/v1/ping", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })

	for path, want := range map[string]int{"/api/v1/ping": http.StatusUnauthorized, "/health": http.StatusOK} {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
		if rec.Code != want {
			t.Errorf("%s: status %d, want %d", path, rec.Code, want)
		}
		if rec.Header().Get(server.RequestIDHeader) == "" {
			t.Errorf("%s: missing %s", path, server.RequestIDHeader)
		}
	}
}

// TestCORSPreflightAllowsRequestHeaders checks that a browser on an allowed
// origin may send every request header the API contracts declare, including
// If-Match on membership updates.
func TestCORSPreflightAllowsRequestHeaders(t *testing.T) {
	t.Parallel()
	h := server.NewRouter(server.Options{
		Unit:        "api",
		Timeout:     time.Second,
		CORSOrigins: []string{"https://app.example.test"},
		Log:         slog.New(slog.DiscardHandler),
	})
	for _, header := range []string{"Authorization", "Content-Type", "X-Unit-ID", "Idempotency-Key", "If-Match"} {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodOptions, "/api/v1/access/memberships/x", nil)
		req.Header.Set("Origin", "https://app.example.test")
		req.Header.Set("Access-Control-Request-Method", http.MethodPatch)
		req.Header.Set("Access-Control-Request-Headers", header)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Header().Get("Access-Control-Allow-Origin") != "https://app.example.test" {
			t.Errorf("%s: preflight refused (status %d, headers %v)", header, rec.Code, rec.Header())
		}
	}
}

func TestCORSExposesTheReplayMarker(t *testing.T) {
	t.Parallel()
	h := server.NewRouter(server.Options{
		Unit:        "api",
		Timeout:     time.Second,
		CORSOrigins: []string{"https://app.example.test"},
		Log:         slog.New(slog.DiscardHandler),
	})
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/access/memberships", nil)
	req.Header.Set("Origin", "https://app.example.test")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if got := rec.Header().Get("Access-Control-Expose-Headers"); got != "Idempotent-Replayed" {
		t.Fatalf("Access-Control-Expose-Headers = %q, want Idempotent-Replayed", got)
	}
}
