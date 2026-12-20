//go:build integration

package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

// TestTenantIsolation proves through the public HTTP API that one unit can
// never read or change another unit's savings, even with a valid account ID.
func TestTenantIsolation(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	d := pg.NewDatabase(t)

	migrate(t, d.OwnerURL, access.Module, finance.Module, org.Module)
	unitA, unitB := value.NewID(), value.NewID()
	seedOrgUnits(t, d.Owner, value.NewID(), unitA, unitB)
	accA, accB := value.NewID(), value.NewID()
	if _, err := d.Owner.Exec(ctx,
		`INSERT INTO finance.savings_account (id, unit_id, student_id) VALUES ($1, $2, $3), ($4, $5, $6)`,
		accA, unitA, value.NewID(), accB, unitB, value.NewID()); err != nil {
		t.Fatal(err)
	}

	if _, err := d.Owner.Exec(ctx, `INSERT INTO access.membership (unit_id, subject) VALUES ($1, 'teacher-a')`, unitA); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Owner.Exec(ctx, `INSERT INTO access.membership_role (unit_id, subject, role) VALUES ($1, 'teacher-a', 'treasurer')`, unitA); err != nil {
		t.Fatal(err)
	}
	router := handler(t, d.AppURL, access.Module, finance.Module, org.Module)

	asA := func(method, path string, body any, key string) *httptest.ResponseRecorder {
		t.Helper()
		var buf bytes.Buffer
		if body != nil {
			if err := json.NewEncoder(&buf).Encode(body); err != nil {
				t.Fatal(err)
			}
		}
		req := httptest.NewRequestWithContext(ctx, method, path, &buf)
		req.Header.Set(tenancy.Header, unitA.String())
		req.Header.Set(testSubject, "teacher-a")
		req.Header.Set("Content-Type", "application/json")
		if key != "" {
			req.Header.Set("Idempotency-Key", key)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}
	deposit := func(acc value.ID, amount int64) map[string]any {
		return map[string]any{"lines": []map[string]any{{"accountId": acc.String(), "amount": amount}}}
	}

	if rec := asA(http.MethodGet, "/api/v1/finance/savings/accounts/"+accA.String(), nil, ""); rec.Code != http.StatusOK {
		t.Fatalf("A reading its own account: status %d, body %s", rec.Code, rec.Body)
	}
	if rec := asA(http.MethodGet, "/api/v1/finance/savings/accounts/"+accB.String(), nil, ""); rec.Code != http.StatusNotFound {
		t.Fatalf("A reading B's account: status %d, want 404", rec.Code)
	}
	if rec := asA(http.MethodPost, "/api/v1/finance/savings/deposits/collective", deposit(accA, 2500), "y"); rec.Code != http.StatusConflict || !bytes.Contains(rec.Body.Bytes(), []byte("savings-not-cleared")) {
		t.Fatalf("deposit without clearance: %d %s", rec.Code, rec.Body.String())
	}
	d.ClearSavings(t, unitA)
	if rec := asA(http.MethodPost, "/api/v1/finance/savings/deposits/collective", deposit(accB, 1000), "x"); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("A depositing into B's account: status %d, want 422", rec.Code)
	}
	if rec := asA(http.MethodPost, "/api/v1/finance/savings/deposits/collective", deposit(accA, 2500), "y"); rec.Code != http.StatusCreated {
		t.Fatalf("A depositing into its own account: status %d, body %s", rec.Code, rec.Body)
	}

	rec := asA(http.MethodGet, "/api/v1/finance/savings/accounts/"+accA.String(), nil, "")
	var got struct {
		Balance int64 `json:"balance"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil || got.Balance != 2500 {
		t.Fatalf("balance = %d (%v), want 2500", got.Balance, err)
	}
	var outbox int
	if err := d.Owner.QueryRow(ctx, `SELECT count(*) FROM finance.outbox`).Scan(&outbox); err != nil || outbox != 1 {
		t.Fatalf("outbox rows = %d (%v), want 1", outbox, err)
	}
}
