//go:build e2e

package e2e

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// TestSavingsJourney migrates a fresh database with the real binary, serves it,
// and walks a homeroom teacher's day: read a balance, record a collective
// deposit, retry it with the same Idempotency-Key, and read the new balance.
// Another unit's account stays invisible throughout.
func TestSavingsJourney(t *testing.T) {
	d := pg.NewDatabase(t)
	job(t, []string{"DATABASE_URL=" + d.OwnerURL}, "migrate")

	unitA, unitB := value.NewID(), value.NewID()
	accA, accB := value.NewID(), value.NewID()
	if _, err := d.Owner.Exec(t.Context(),
		`INSERT INTO finance.savings_account (id, unit_id, student_id) VALUES ($1, $2, $3), ($4, $5, $6)`,
		accA, unitA, value.NewID(), accB, unitB, value.NewID()); err != nil {
		t.Fatal(err)
	}

	base := serve(t, []string{"DATABASE_URL=" + d.AppURL, "CLERK_SECRET_KEY="})
	call := func(method, path string, body any, key string) (int, map[string]any) {
		t.Helper()
		var buf bytes.Buffer
		if body != nil {
			if err := json.NewEncoder(&buf).Encode(body); err != nil {
				t.Fatal(err)
			}
		}
		req, err := http.NewRequestWithContext(t.Context(), method, base+path, &buf)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Unit-ID", unitA.String())
		if key != "" {
			req.Header.Set("Idempotency-Key", key)
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var out map[string]any
		_ = json.NewDecoder(res.Body).Decode(&out)
		return res.StatusCode, out
	}
	deposit := map[string]any{"note": "Setoran Senin", "lines": []map[string]any{{"accountId": accA.String(), "amount": 10000}}}

	if code, _ := call(http.MethodGet, "/api/v1/finance/savings/accounts/"+accB.String(), nil, ""); code != http.StatusNotFound {
		t.Fatalf("other unit's account: status %d, want 404", code)
	}
	code, first := call(http.MethodPost, "/api/v1/finance/savings/deposits/collective", deposit, "monday-7a")
	if code != http.StatusCreated {
		t.Fatalf("deposit: status %d (%v)", code, first)
	}
	code, retry := call(http.MethodPost, "/api/v1/finance/savings/deposits/collective", deposit, "monday-7a")
	if code != http.StatusCreated || retry["id"] != first["id"] {
		t.Fatalf("retry with the same key: status %d, batch %v, want 201 and batch %v", code, retry["id"], first["id"])
	}
	code, acc := call(http.MethodGet, "/api/v1/finance/savings/accounts/"+accA.String(), nil, "")
	if code != http.StatusOK || acc["balance"] != float64(10000) {
		t.Fatalf("balance after one deposit and one retry: status %d, %v, want 10000", code, acc["balance"])
	}
	if code, _ := call(http.MethodGet, "/api/v1/org/levels", nil, ""); code != http.StatusOK {
		t.Fatalf("org levels: status %d", code)
	}
}
