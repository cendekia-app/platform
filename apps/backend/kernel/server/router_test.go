package server_test

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/server"
)

func newRouter() http.Handler {
	return server.NewRouter(server.Options{
		Unit:    "api",
		Version: "v1.2.3",
		Commit:  "0123456789012345678901234567890123456789",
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
	if len(body) != 2 || body["status"] != "ok" || body["unit"] != "api" {
		t.Fatalf("unexpected body %v", body)
	}
}

func TestVersion(t *testing.T) {
	t.Parallel()
	rec := httptest.NewRecorder()
	newRouter().ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/version", nil))
	want := `{"commit":"0123456789012345678901234567890123456789","unit":"api","version":"v1.2.3"}`
	if got := strings.TrimSpace(rec.Body.String()); rec.Code != http.StatusOK || got != want {
		t.Fatalf("status %d, body %s, want %s", rec.Code, got, want)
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

// A browser preflight from an allowed origin may send every request header the
// API contract defines, including If-Match, X-Foundation-ID, X-Child-ID, X-Invitation-Token and X-Gate-Credential.
func TestCORSAllowsContractHeaders(t *testing.T) {
	t.Parallel()
	r := server.NewRouter(server.Options{
		Unit: "api", Timeout: time.Second, Log: slog.New(slog.DiscardHandler),
		CORSOrigins: []string{"https://app.example.test"},
	})
	for _, h := range []string{"authorization", "content-type", "x-unit-id", "idempotency-key", "if-match", "x-foundation-id", "x-child-id", "x-invitation-token", "x-gate-credential"} {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodOptions, "/api/v1/org/units", nil)
		req.Header.Set("Origin", "https://app.example.test")
		req.Header.Set("Access-Control-Request-Method", http.MethodPatch)
		req.Header.Set("Access-Control-Request-Headers", h)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if got := rec.Header().Get("Access-Control-Allow-Headers"); got == "" {
			t.Errorf("preflight for %s: no Access-Control-Allow-Headers (status %d)", h, rec.Code)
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
