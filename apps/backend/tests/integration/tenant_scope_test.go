//go:build integration

package integration

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

// TestTenantScope proves the unit header is checked against memberships: a
// forged or unknown unit is refused, and a read-only member (a foundation
// board member) reads but cannot write.
func TestTenantScope(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, access.Module, finance.Module, org.Module)

	unitA, unitB := value.NewID(), value.NewID()
	seedOrgUnits(t, d.Owner, value.NewID(), unitA, unitB)
	d.ClearSavings(t, unitA)
	acc := value.NewID()
	if _, err := d.Owner.Exec(ctx,
		`INSERT INTO finance.savings_account (id, unit_id, student_id) VALUES ($1, $2, $3)`, acc, unitA, value.NewID()); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Owner.Exec(ctx, `INSERT INTO access.membership (unit_id, subject, read_only)
		VALUES ($1, 'teacher-a', false), ($2, 'teacher-b', false), ($1, 'board', true)`, unitA, unitB); err != nil {
		t.Fatal(err)
	}
	// The treasurer may read accounts and take deposits; the board only reads.
	if _, err := d.Owner.Exec(ctx, `INSERT INTO access.membership_role (unit_id, subject, role)
		VALUES ($1, 'teacher-a', 'treasurer'), ($2, 'teacher-b', 'treasurer'), ($1, 'board', 'foundation_board')`, unitA, unitB); err != nil {
		t.Fatal(err)
	}
	router := handler(t, d.AppURL, access.Module, finance.Module, org.Module)

	call := func(subject, unit, method, path, body string) int {
		t.Helper()
		req := httptest.NewRequestWithContext(ctx, method, path, strings.NewReader(body))
		req.Header.Set(testSubject, subject)
		req.Header.Set(tenancy.Header, unit)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", value.NewID().String())
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec.Code
	}
	get := "/api/v1/finance/savings/accounts/" + acc.String()
	post := "/api/v1/finance/savings/deposits/collective"
	body := `{"lines":[{"accountId":"` + acc.String() + `","amount":1000}]}`

	for _, tc := range []struct {
		name, subject, unit, method, path, body string
		want                                    int
	}{
		{"member reads its unit", "teacher-a", unitA.String(), http.MethodGet, get, "", http.StatusOK},
		{"member writes its unit", "teacher-a", unitA.String(), http.MethodPost, post, body, http.StatusCreated},
		{"forged header: another unit's member", "teacher-b", unitA.String(), http.MethodGet, get, "", http.StatusForbidden},
		{"unknown unit looks the same as a forbidden one", "teacher-a", value.NewID().String(), http.MethodGet, get, "", http.StatusForbidden},
		{"no unit header", "teacher-a", "", http.MethodGet, get, "", http.StatusBadRequest},
		{"not signed in", "", unitA.String(), http.MethodGet, get, "", http.StatusUnauthorized},
		{"read-only member reads", "board", unitA.String(), http.MethodGet, get, "", http.StatusOK},
		{"read-only member cannot write", "board", unitA.String(), http.MethodPost, post, body, http.StatusForbidden},
	} {
		if got := call(tc.subject, tc.unit, tc.method, tc.path, tc.body); got != tc.want {
			t.Errorf("%s: status %d, want %d", tc.name, got, tc.want)
		}
	}
}

// TestMembershipIsolation proves memberships follow the tenancy rules: a unit
// sees only its own members, a person sees only their own memberships, and a
// read-only scope cannot add a member, even with the right unit_id.
func TestMembershipIsolation(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, access.Module)
	unitA, unitB := value.NewID(), value.NewID()
	if _, err := d.Owner.Exec(ctx, `INSERT INTO access.membership (unit_id, subject)
		VALUES ($1, 'teacher-a'), ($2, 'teacher-b'), ($2, 'both'), ($1, 'both')`, unitA, unitB); err != nil {
		t.Fatal(err)
	}
	app, err := pgxpool.New(ctx, d.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Close)
	count := func(setup string, args ...any) int {
		t.Helper()
		tx, err := app.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx.Rollback(ctx) }()
		if _, err := tx.Exec(ctx, setup, args...); err != nil {
			t.Fatal(err)
		}
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM access.membership`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := count(`SELECT set_config('app.unit_id', $1, true)`, unitA.String()); n != 2 {
		t.Errorf("unit A sees %d members, want 2", n)
	}
	if n := count(`SELECT set_config('app.subject', 'both', true)`); n != 2 {
		t.Errorf("a person sees %d of their memberships, want 2", n)
	}
	if n := count(`SELECT 1`); n != 0 {
		t.Errorf("no scope sees %d members, want 0", n)
	}

	tx, err := app.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SELECT set_config('app.unit_ids', $1, true)`, unitA.String()); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO access.membership (unit_id, subject) VALUES ($1, 'intruder')`, unitA); err == nil {
		t.Fatal("a read-only scope added a member")
	}
}
