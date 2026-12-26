package app_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/jackc/pgx/v5/pgconn"

	_ "github.com/cendekia-app/platform/apps/backend/kernel/app"
)

// An unexpected failure tells the caller nothing about the server; its kind goes to the log.
func TestUnexpectedErrorStaysOnTheServer(t *testing.T) {
	var logs bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(old) })

	mux := http.NewServeMux()
	api := humago.New(mux, huma.DefaultConfig("test", "1"))
	fail := map[string]error{
		"/db":    fmt.Errorf("insert plan: %w", &pgconn.PgError{Code: "42501", Message: "permission denied for table plan"}),
		"/plain": errors.New("student Budi has no class"),
	}
	for path, err := range fail {
		huma.Register(api, huma.Operation{OperationID: "op" + strings.Trim(path, "/"), Method: http.MethodGet, Path: path},
			func(context.Context, *struct{}) (*struct{}, error) { return nil, err })
	}
	for path := range fail {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
		body := w.Body.String()
		if w.Code != http.StatusInternalServerError || !strings.Contains(body, "Terjadi kesalahan di server") {
			t.Errorf("%s: %d %s", path, w.Code, body)
		}
		for _, secret := range []string{"permission denied", "plan", "Budi"} {
			if strings.Contains(body, secret) || strings.Contains(logs.String(), "Budi") {
				t.Errorf("%s leaks %q: %s", path, secret, body)
			}
		}
	}
	if strings.Contains(logs.String(), "permission denied") {
		t.Errorf("the log repeats the database's message:\n%s", logs.String())
	}
	for _, want := range []string{"operation=opdb", "sqlstate=42501", "operation=opplain", "error_type="} {
		if !strings.Contains(logs.String(), want) {
			t.Errorf("log lacks %s:\n%s", want, logs.String())
		}
	}
}

// A person who leaves the page cancels its requests. Nothing failed, so nothing is logged as a failure.
func TestCancelledRequestIsNotLoggedAsFailure(t *testing.T) {
	var logs bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(old) })

	mux := http.NewServeMux()
	api := humago.New(mux, huma.DefaultConfig("test", "1"))
	huma.Get(api, "/slow", func(ctx context.Context, _ *struct{}) (*struct{}, error) {
		return nil, fmt.Errorf("list: %w", ctx.Err())
	})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	mux.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(ctx, http.MethodGet, "/slow", nil))
	if logs.Len() != 0 {
		t.Fatalf("logged a cancelled request: %s", logs.String())
	}
}
