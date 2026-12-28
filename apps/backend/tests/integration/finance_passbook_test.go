//go:build integration

package integration

import (
	"strings"
	"testing"
)

func TestPassbookByRole(t *testing.T) {
	t.Parallel()
	w := newSavingsWorld(t)
	path := "/finance/savings/accounts/" + w.accounts["a1"].String() + "/passbook?from=2027-01-01&to=2027-12-31"
	for _, role := range []string{"treasurer", "homeroom_a"} {
		r := w.call(w.subjects[role], "GET", path, "", "Accept", "application/pdf")
		if r.Code != 200 || !strings.HasPrefix(r.Body.String(), "%PDF-1.4") || !strings.Contains(r.Body.String(), "Siswa a1") || !strings.Contains(r.Body.String(), "Saldo akhir") || r.Header().Get("Cache-Control") != "private, no-store" {
			t.Errorf("%s passbook: %d %s", role, r.Code, r.Header().Get("Content-Type"))
		}
	}
	w.must(w.call(w.subjects["homeroom_b"], "GET", path, ""), 404)
}
