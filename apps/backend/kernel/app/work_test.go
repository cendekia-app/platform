package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

type taskIdentity bool

func (v taskIdentity) Valid(*http.Request) bool { return bool(v) }
func TestPrivateRelay(t *testing.T) {
	for _, ok := range []bool{false, true} {
		called := false
		handler := relayHandler(taskIdentity(ok), func(context.Context) error { called = true; return nil })
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/internal/relay", nil))
		if called != ok || (!ok && w.Code != 401) || (ok && w.Code != 204) {
			t.Fatalf("valid %t, called %t, status %d", ok, called, w.Code)
		}
	}
}
