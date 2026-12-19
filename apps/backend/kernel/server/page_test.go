package server_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/cendekia-app/platform/apps/backend/kernel/server"
)

func TestResolveSearch(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		query string
		valid bool
	}{
		{"limit=50", true},
		{"q=kelas+dua", true},
		{"q", false},
		{"q=", false},
		{"q=%ZZ", false},
		{"q=%FF", false},
	} {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/?"+tc.query, nil)
		ctx := humatest.NewContext(&huma.Operation{}, req, httptest.NewRecorder())
		if errs := server.ResolveSearch(ctx); (len(errs) == 0) != tc.valid {
			t.Errorf("query %q: got %v, want valid=%t", tc.query, errs, tc.valid)
		}
	}
}
