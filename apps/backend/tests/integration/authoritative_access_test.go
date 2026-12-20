//go:build integration

package integration

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/auth"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

func TestAuthoritativeAccess(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	d := pg.NewDatabase(t)
	mods := fx.Options(access.Module, audit.Module, org.Module, auth.Module)
	migrate(t, d.OwnerURL, mods)
	f, u, other := value.NewID(), value.NewID(), value.NewID()
	principal, first, second, console := value.NewID(), value.NewID(), value.NewID(), value.NewID()
	seedOrgUnits(t, d.Owner, f, u, other)
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := d.Owner.Exec(ctx, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	staff := map[value.ID]value.ID{}
	for id, role := range map[value.ID]string{principal: "principal", first: "operator", second: "operator"} {
		staff[id] = value.NewID()
		exec("INSERT INTO auth.account(id,clerk_user_id,kind,staff_id,foundation_id) VALUES($1,$1::uuid::text,'staff',$2,$3)", id, staff[id], f)
		exec("INSERT INTO access.membership(account_id,unit_id,foundation_id) VALUES($1,$2,$3)", id, u, f)
		exec("INSERT INTO access.membership_role(account_id,unit_id,role) VALUES($1,$2,$3)", id, u, role)
	}
	exec("INSERT INTO access.console_member(account_id,created_by) VALUES($1,$1)", console)
	cfg := testConfig(d.AppURL)
	cfg.ConsoleDatabaseURL = d.ConsoleURL
	cfg.ClerkSecretKey = "not-a-real-key"
	clock := &value.FixedClock{T: time.Date(2027, 1, 4, 3, 0, 0, 0, time.UTC)}
	var h http.Handler
	var svc access.Service
	var bus event.Bus
	a := fx.New(fx.NopLogger, app.Kernel(ctx, cfg, slog.New(slog.DiscardHandler)), mods, testAuth, app.Handler(&h), fx.Populate(&svc, &bus),
		fx.Replace(fx.Annotate(clock, fx.As(new(value.Clock)))))
	if err := a.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = a.Stop(context.Background()) })
	call := func(id, unit value.ID, method, path, body string) *httptest.ResponseRecorder {
		c := tenancy.WithSubject(ctx, id.String())
		if id == console {
			c = tenancy.WithConsoleIdentity(c)
		}
		if !strings.HasPrefix(path, "org/") {
			path = "access/" + path
		}
		req := httptest.NewRequestWithContext(c, method, "/api/v1/"+path, strings.NewReader(body))
		req.Header.Set(testSubject, id.String())
		if unit != (value.ID{}) {
			req.Header.Set(tenancy.Header, unit.String())
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("If-Match", "\"1\"")
		req.Header.Set("Idempotency-Key", "request")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return w
	}
	check := func(w *httptest.ResponseRecorder, status int, contains string) {
		t.Helper()
		if w.Code != status || !strings.Contains(w.Body.String(), contains) {
			t.Fatalf("want %d %s got %d %s", status, contains, w.Code, w.Body.String())
		}
	}
	check(call(principal, other, "GET", "me/access", ""), 403, "no-membership")
	check(call(principal, u, "GET", "me/access", ""), 200, "principal")
	for _, id := range []value.ID{first, second} {
		check(call(id, u, "GET", "me/access", ""), 200, "operator")
	}
	results := make(chan *httptest.ResponseRecorder, 2)
	for _, id := range []value.ID{first, second} {
		go func() { results <- call(principal, u, "POST", fmt.Sprintf("memberships/%s/revoke", id), "") }()
	}
	one, two := <-results, <-results
	if one.Code != 200 {
		one, two = two, one
	}
	check(one, 200, "revoked")
	check(two, 422, "last-operator")
	revoked := first
	if strings.Contains(one.Body.String(), second.String()) {
		revoked = second
	}
	check(call(revoked, u, "GET", "me/access", ""), 403, "no-membership")
	check(call(console, u, "GET", "memberships", ""), 403, "no-membership")
	grant := "{\"access\":\"read\",\"hours\":1,\"reason\":\"Periksa data\"}"
	check(call(principal, u, "POST", "support-grants", grant), 201, "active")
	check(call(console, other, "GET", "memberships", ""), 403, "no-membership")
	check(call(console, u, "GET", "memberships", ""), 200, "operator")
	var uses int
	if err := d.Owner.QueryRow(ctx, "SELECT count(*) FROM audit.entry WHERE unit_id=$1 AND action='access.support_grant.use'", u).Scan(&uses); err != nil || uses != 1 {
		t.Fatalf("first support read audit count %d, error %v", uses, err)
	}
	check(call(console, u, "GET", "support-grants", ""), 200, "Periksa data")
	check(call(console, u, "POST", "memberships", "{}"), 403, "")
	clock.T = clock.T.Add(time.Hour)
	check(call(console, u, "GET", "memberships", ""), 403, "no-membership")

	none := value.ID{}
	check(call(principal, none, "GET", "org/me/units", ""), 200, u.String())
	check(call(revoked, none, "GET", "org/me/units", ""), 200, `"items":[]`)
	forged := call(principal, other, "GET", "org/unit", "")
	check(forged, 403, "no-membership")
	check(call(principal, value.NewID(), "GET", "org/unit", ""), 403, forged.Body.String())
	onboard := `{"days":1,"reason":"Menyiapkan unit"}`
	check(call(console, none, "POST", "console/units/"+u.String()+"/onboarding-grants", onboard), 409, "unit-has-staff")
	check(call(console, none, "POST", "console/units/"+other.String()+"/onboarding-grants", onboard), 201, "onboarding")
	pool, err := db.OpenPool(ctx, d.AppURL, "access", 2)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	isolated := tenancy.With(ctx, tenancy.Scope{Unit: value.NewID(), Write: true, Foundation: value.NewID()})
	if err := pgx.BeginFunc(isolated, pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(isolated, tx); err != nil {
			return err
		}
		var visible bool
		if err := tx.QueryRow(isolated, "SELECT EXISTS(SELECT FROM access.support_grant) OR EXISTS(SELECT FROM access.creation)").Scan(&visible); err != nil {
			return err
		}
		if visible {
			return fmt.Errorf("unrelated unit can see grants or replay data")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	invitee := value.NewID()
	exec("INSERT INTO auth.account(id,clerk_user_id,kind,staff_id,foundation_id) VALUES($1,$1::uuid::text,'staff',$2,$3)", invitee, value.NewID(), f)
	invitation := tenancy.With(tenancy.WithSubject(ctx, invitee.String()), tenancy.Scope{Subject: invitee.String(), Unit: u, Foundation: f, Write: true})
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := svc.GrantFromInvitation(invitation, tx, u, invitee, []string{"teller"}); err != nil {
		t.Fatal(err)
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	check(call(invitee, u, "GET", "me/access", ""), 403, "no-membership")
	create := fmt.Sprintf(`{"accountId":"%s","roles":["teller"]}`, invitee)
	check(call(principal, u, "POST", "memberships", create), 201, "teller")
	for range 2 {
		go func() {
			results <- call(principal, u, "PATCH", "memberships/"+invitee.String(), `{"roles":["treasurer"]}`)
		}()
	}
	one, two = <-results, <-results
	if one.Code != 200 {
		one, two = two, one
	}
	check(one, 200, "treasurer")
	check(two, 412, "version-conflict")
	check(call(principal, u, "GET", "memberships?status=revoked", ""), 200, revoked.String())
	check(call(principal, u, "PATCH", "memberships/"+principal.String(), `{"roles":["operator"]}`), 422, "same-person-refused")
	board := value.NewID()
	exec("INSERT INTO auth.account(id,clerk_user_id,kind,foundation_id) VALUES($1,$1::uuid::text,'board',$2)", board, f)
	if err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error { return svc.GrantBoard(tenancy.WithSubject(ctx, board.String()), tx, f, board) }); err != nil {
		t.Fatal(err)
	}
	check(call(board, u, "GET", "me/access", ""), 200, "foundation_board")
	check(call(board, other, "GET", "me/access", ""), 200, "foundation_board")
	dispatch := func(name string, unit value.ID, payload any) {
		t.Helper()
		e, err := event.New(name, unit, clock.Now(), payload)
		if err != nil {
			t.Fatal(err)
		}
		for range 2 {
			if err := bus.Dispatch(ctx, e); err != nil {
				t.Fatal(err)
			}
		}
	}
	added := value.NewID()
	exec("INSERT INTO org.unit(id,name,institution_id,level) SELECT $1,'mts',institution_id,'mts' FROM org.unit WHERE id=$2", added, u)
	dispatch(org.UnitCreated, added, org.UnitCreatedV1{UnitID: added, FoundationID: f})
	check(call(board, added, "GET", "me/access", ""), 200, "foundation_board")
	check(call(board, added, "POST", "memberships", "{}"), 403, "")
	path := "console/foundations/" + f.String() + "/board-members"
	check(call(console, none, "GET", path, ""), 200, board.String())
	check(call(console, none, "POST", path+"/"+board.String()+"/revoke", ""), 200, board.String())
	check(call(board, added, "GET", "me/access", ""), 403, "no-membership")
	dispatch(people.StaffAssignmentEnded, u, people.StaffAssignmentEndedV1{UnitID: u, StaffID: staff[principal], EndsOn: value.Today(clock).AddDays(1)})
	check(call(principal, u, "GET", "memberships/"+principal.String(), ""), 200, `"version":2`)
	clock.T = clock.T.Add(24 * time.Hour)
	check(call(principal, u, "GET", "me/access", ""), 403, "no-membership")
}
