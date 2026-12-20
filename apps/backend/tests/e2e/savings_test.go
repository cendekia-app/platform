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
	seed.Queue(`INSERT INTO org.foundation (id, name) VALUES ($1, 'Yayasan Contoh')`, foundation)
	seed.Queue(`INSERT INTO org.institution (id, foundation_id, name) VALUES ($1, $2, 'Lembaga Contoh')`, institution, foundation)
	seed.Queue(`INSERT INTO org.unit (id, institution_id, name, level)
		VALUES ($1, $3, 'TK', 'tk'), ($2, $3, 'MI', 'mi')`, unitA, unitB, institution)
	if err := d.Owner.SendBatch(t.Context(), seed).Close(); err != nil {
		t.Fatal(err)
	}

	base := serve(t, []string{"DATABASE_URL=" + d.AppURL, "CLERK_SECRET_KEY="})
	// Accounts are listed only for students the people module knows. Student
	// creation is not live yet, so the fixture inserts them as the owner, the
	// same way it inserts the organisation.
	studentA, studentB := value.NewID(), value.NewID()
	if _, err := d.Owner.Exec(t.Context(), `INSERT INTO people.student
		(id, unit_id, foundation_id, full_name, name_key, gender, birth_date, admission_kind, status_since)
		VALUES ($1, $2, $5, 'Siswa Contoh', 'siswa contoh', 'female', '2018-03-04', 'new', '2024-07-15'),
		       ($3, $4, $5, 'Siswa Contoh', 'siswa contoh', 'female', '2018-03-04', 'new', '2024-07-15')`,
		studentA, unitA, studentB, unitB, foundation); err != nil {
		t.Fatal(err)
	}
	// A linked account reads its balance from the ledger account of its student.
	ledgerA, ledgerB := value.NewID(), value.NewID()
	if _, err := d.Owner.Exec(t.Context(), `INSERT INTO finance.ledger_account (id, unit_id, kind, holder_kind, holder_id, normal_side)
		VALUES ($1, $2, 'student_savings', 'student', $3, 'credit'), ($4, $5, 'student_savings', 'student', $6, 'credit')`,
		ledgerA, unitA, studentA, ledgerB, unitB, studentB); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Owner.Exec(t.Context(), `INSERT INTO finance.savings_account (id, unit_id, student_id, ledger_account_id, opened_on)
		VALUES ($1, $2, $3, $4, current_date), ($5, $6, $7, $8, current_date)`,
		accA, unitA, studentA, ledgerA, accB, unitB, studentB, ledgerB); err != nil {
		t.Fatal(err)
	}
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
		t.Fatalf("balance after one deposit and one retry: status %d, %v, want 10000", code, acc)
	}
	if code, _ := call(http.MethodGet, "/api/v1/org/levels", nil, ""); code != http.StatusOK {
		t.Fatalf("org levels: status %d", code)
	}
}
