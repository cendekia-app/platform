//go:build e2e

package e2e

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5"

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
	// Tenant resolution checks the directory before the account lookup.
	// Both units must exist so the 404 exercises account isolation.
	foundation, institution := value.NewID(), value.NewID()
	seed := &pgx.Batch{}
	agreementID := value.NewID()
	seed.Queue(`INSERT INTO entitlement.agreement(id,foundation_id,reference,plan_code,student_quota,starts_on,ends_on,created_by)
VALUES($1,$2,'test','test',1000,'2000-01-01','2100-01-01','test')`, agreementID, foundation)
	for _, key := range []string{"core", "finance"} {
		seed.Queue(`INSERT INTO entitlement.activation(id,agreement_id,unit_id,module,starts_on,ends_on,created_by)
VALUES($1,$2,$3,$4,'2000-01-01','2100-01-01','test')`, value.NewID(), agreementID, unitA, key)
	}
	seed.Queue(`INSERT INTO org.foundation (id, name) VALUES ($1, 'Yayasan Contoh')`, foundation)
	seed.Queue(`INSERT INTO org.institution (id, foundation_id, name) VALUES ($1, $2, 'Lembaga Contoh')`, institution, foundation)
	seed.Queue(`INSERT INTO org.unit (id, institution_id, name, level)
		VALUES ($1, $3, 'TK', 'tk'), ($2, $3, 'MI', 'mi')`, unitA, unitB, institution)
	seed.Queue(`INSERT INTO finance.savings_account (id, unit_id, student_id) VALUES ($1, $2, $3), ($4, $5, $6)`,
		accA, unitA, value.NewID(), accB, unitB, value.NewID())
	if err := d.Owner.SendBatch(t.Context(), seed).Close(); err != nil {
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
	if code, problem := call(http.MethodPost, "/api/v1/finance/savings/deposits/collective", deposit, "monday-7a"); code != http.StatusConflict || problem["type"] != "https://cendekia.app/problems/savings-not-cleared" {
		t.Fatal(code, problem)
	}
	d.ClearSavings(t, unitA)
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
