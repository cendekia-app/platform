package http

import (
	"strings"
	"testing"
)

func TestActivationContract(t *testing.T) {
	t.Parallel()
	mux := newConsoleTestMux(t, nil, nil)
	const url = "/console/activation-records"
	const body = `{"unitId":"00000000-0000-7000-8000-000000000001","activatedOn":"2026-12-20","signedDocumentUploadId":"00000000-0000-7000-8000-000000000002"}`
	for _, tc := range []struct {
		method, path, body string
		status             int
	}{
		{"GET", url, "", 501}, {"POST", url, body, 501}, {"GET", url + "?limit=201", "", 422}, {"POST", url, "{}", 422},
	} {
		w := doConsoleReq(t, mux, tc.method, tc.path, tc.body, map[string]string{"Idempotency-Key": "test"})
		if tc.status == 501 && (!strings.Contains(w.Body.String(), "https://cendekia.app/problems/not-implemented") || !strings.Contains(w.Header().Get("Content-Type"), "application/problem+json")) {
			t.Errorf("missing problem response: %s", w.Body.String())
		}
		if w.Code != tc.status {
			t.Errorf("%s %s: %d %s", tc.method, tc.path, w.Code, w.Body.String())
		}
	}
}
