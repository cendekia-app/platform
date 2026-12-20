package http

import (
	"strings"
	"testing"
)

func TestSupportContract(t *testing.T) {
	t.Parallel()
	mux := newConsoleTestMux(t, nil, nil)
	const list = "/console/support-tickets"
	const item = list + "/00000000-0000-7000-8000-000000000001"
	const create = `{"foundationId":"00000000-0000-7000-8000-000000000001","channel":"phone","category":"bug","reporterRole":"operator","summary":"Import blocked","receivedAt":"2027-01-04T02:00:00Z"}`
	for _, tc := range []struct {
		method, path, body string
		status             int
	}{
		{"GET", list, "", 501}, {"POST", list, create, 501}, {"GET", item, "", 501}, {"PATCH", item, `{"category":"other"}`, 501},
		{"POST", item + "/respond", `{"respondedAt":"2027-01-04T02:40:00Z"}`, 501},
		{"POST", item + "/resolve", `{"resolution":"Fixed import"}`, 501}, {"POST", item + "/reopen", "", 501},
		{"GET", list + "?limit=201", "", 422}, {"POST", list, "{}", 422}, {"PATCH", item, `{"category":"bad"}`, 422},
		{"PATCH", item, "{}", 422},
	} {
		w := doConsoleReq(t, mux, tc.method, tc.path, tc.body, map[string]string{"Idempotency-Key": "test", "If-Match": `"1"`})
		if w.Code != tc.status || (tc.status == 501 && (!strings.Contains(w.Body.String(), "not-implemented") || !strings.Contains(w.Header().Get("Content-Type"), "application/problem+json"))) {
			t.Errorf("%s %s: %d %s", tc.method, tc.path, w.Code, w.Body.String())
		}
	}
}
