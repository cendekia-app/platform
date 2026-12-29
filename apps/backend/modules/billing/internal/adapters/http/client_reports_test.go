package http

import "testing"

func TestReportContractValidation(t *testing.T) {
	t.Parallel()
	mux := newConsoleTestMux(t, nil, nil)
	const path = "/console/client-reports"
	const id = "00000000-0000-7000-8000-000000000001"
	const item = path + "/" + id
	for _, tc := range []struct{ method, path, body string }{
		{"GET", path, ""}, {"GET", item, ""}, {"GET", path + "?foundationId=" + id + "&limit=201", ""},
		{"POST", path, `{"foundationId":"` + id + `","month":"2027-13","availability":10001,"backupDaysSucceeded":32,"restoreDrillOutcome":"other"}`},
		{"POST", item + "/sent?foundationId=" + id, `{"sentAt":"2027-02-01T00:00:00Z","sentChannel":"fax"}`},
	} {
		w := doConsoleReq(t, mux, tc.method, tc.path, tc.body, map[string]string{"Idempotency-Key": "test", "If-Match": `"1"`})
		if w.Code != 422 {
			t.Errorf("%s %s: got %d", tc.method, tc.path, w.Code)
		}
	}
}
