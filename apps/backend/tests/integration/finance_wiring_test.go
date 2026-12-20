//go:build integration

package integration

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// TestSavingsFailsClosedWithoutStaffAndEnrolment boots finance with the real access, audit, auth, people, roster and
// setting modules. Their providers are wired, but two are still missing: people staff (a signed-in account has no
// staff record, #169) and roster enrolment (ClassGroupOf and StudentsIn, #828). Until they land, every deposit and
// every class-scoped read is refused or answers 501 for the missing feature: never served, and never a server
// error. The account list without a class does not depend on them and is no longer 501.
func TestSavingsFailsClosedWithoutStaffAndEnrolment(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	d := pg.NewDatabase(t)
	mods := make([]fx.Option, 0, len(servingModules))
	for _, m := range servingModules {
		mods = append(mods, m)
	}
	migrate(t, d.OwnerURL, mods...)
	unit, f := value.NewID(), value.NewID()
	seedOrgUnits(t, d.Owner, f, unit)
	for _, role := range []string{"treasurer", "homeroom_teacher"} {
		if _, err := d.Owner.Exec(ctx, `INSERT INTO access.membership (unit_id, subject, read_only) VALUES ($1, $2, false)`, unit, role); err != nil {
			t.Fatal(err)
		}
		if _, err := d.Owner.Exec(ctx, `INSERT INTO access.membership_role (unit_id, subject, role) VALUES ($1, $2, $2)`, unit, role); err != nil {
			t.Fatal(err)
		}
	}
	router := signedInHandler(t, d.AppURL, mods...)
	class := value.NewID().String()
	call := func(role, method, path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(ctx, method, "/api/v1/finance"+path, strings.NewReader(body))
		req.Header.Set(testSubject, role)
		req.Header.Set(tenancy.Header, unit.String())
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", "wiring-"+role)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}
	deposit := `{"classGroupId":"` + class + `","lines":[{"accountId":"` + value.NewID().String() + `","amount":5000}]}`
	for _, role := range []string{"treasurer", "homeroom_teacher"} {
		for _, c := range []struct{ method, path, body string }{
			{http.MethodPost, "/savings/deposits/collective", deposit},
			{http.MethodGet, "/savings/deposit-suggestions?classGroupId=" + class, ""},
			{http.MethodGet, "/savings/accounts?classGroupId=" + class, ""},
		} {
			rec := call(role, c.method, c.path, c.body)
			switch rec.Code {
			case http.StatusOK, http.StatusCreated:
				t.Errorf("%s %s %s: served (%d) without a staff record", role, c.method, c.path, rec.Code)
			default:
				if rec.Code >= http.StatusInternalServerError && rec.Code != http.StatusNotImplemented {
					t.Errorf("%s %s %s: %d %s", role, c.method, c.path, rec.Code, rec.Body)
				}
			}
		}
	}
	if rec := call("treasurer", http.MethodGet, "/savings/accounts", ""); rec.Code == http.StatusNotImplemented {
		t.Errorf("account list: 501")
	}
}
