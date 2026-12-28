//go:build integration

package integration

import (
	"context"
	"errors"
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
	a := fx.New(fx.NopLogger, app.Kernel(ctx, cfg, slog.New(slog.DiscardHandler)), mods, testAuth, app.OnFirstUse, app.Handler(&h), fx.Populate(&svc, &bus),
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
		if !strings.HasPrefix(path, "org/") && !strings.HasPrefix(path, "auth/") {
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
	exec("UPDATE access.membership SET read_only=true WHERE account_id=$1", first)
	check(call(first, u, "POST", "auth/invitations/"+value.NewID().String()+"/revoke", ""), 403, "")
	exec("UPDATE access.membership SET read_only=false WHERE account_id=$1", first)
	exec("UPDATE auth.account SET status='deactivated',deactivated_at=now() WHERE id=$1", second)
	check(call(principal, u, "POST", "memberships/"+first.String()+"/revoke", ""), 422, "last-operator")
	check(call(principal, u, "PATCH", "memberships/"+first.String(), `{"roles":["teller"]}`), 422, "last-operator")
	exec("UPDATE auth.account SET status='active',deactivated_at=NULL WHERE id=$1", second)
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
	grant := "{\"access\":\"write\",\"hours\":1,\"reason\":\"Periksa data\"}"
	check(call(principal, u, "POST", "support-grants", grant), 201, "active")
	check(call(console, other, "GET", "memberships", ""), 403, "no-membership")
	check(call(console, u, "GET", "memberships", ""), 200, "operator")
	var uses int
	if err := d.Owner.QueryRow(ctx, "SELECT count(*) FROM audit.entry WHERE unit_id=$1 AND action='access.support_grant.use'", u).Scan(&uses); err != nil || uses != 1 {
		t.Fatalf("first support read audit count %d, error %v", uses, err)
	}
	check(call(console, u, "GET", "support-grants", ""), 200, "Periksa data")
	check(call(console, u, "POST", "memberships", "{}"), 403, "")
	check(call(console, u, "PATCH", "memberships/"+principal.String(), `{"roles":["operator"]}`), 403, "")
	check(call(console, u, "POST", "memberships/"+principal.String()+"/revoke", ""), 403, "")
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
	progress := func(unit value.ID) *httptest.ResponseRecorder {
		return call(console, none, "GET", "console/units/"+unit.String()+"/onboarding", "")
	}
	check(progress(u), 200, `"state":"staffed"`)
	check(progress(other), 200, `"state":"none"`)
	check(call(principal, none, "GET", "console/units/"+u.String()+"/onboarding", ""), 403, "")
	check(call(console, none, "GET", "console/units/"+value.NewID().String()+"/onboarding", ""), 404, "not-found")
	check(call(console, none, "POST", "console/units/"+other.String()+"/onboarding-grants", onboard), 201, "onboarding")
	check(progress(other), 200, `"state":"open"`)
	support := tenancy.WithConsoleIdentity(tenancy.WithSubject(ctx, console.String()))
	support = tenancy.With(support, tenancy.Scope{Unit: other, Subject: console.String(), Write: true, Support: "write"})
	if err := svc.CanGrant(support, []string{"operator"}); err != nil {
		t.Fatalf("onboarding first operator: %v", err)
	}
	if err := svc.CanGrant(support, []string{"principal"}); !errors.Is(err, access.ErrRoleNotGrantable) {
		t.Fatalf("onboarding principal: %v", err)
	}
	granted := func(id value.ID) context.Context {
		return tenancy.With(support, tenancy.Scope{Unit: other, Subject: console.String(), Write: true, Support: "write", SupportGrantID: id})
	}
	if ids, err := svc.AccountsInUnits(granted(value.NewID()), []value.ID{other}); err != nil || len(ids) != 0 {
		t.Fatalf("accounts of the unit being prepared: %v, %v", ids, err)
	}
	for name, ask := range map[string]struct {
		ctx  context.Context
		unit value.ID
	}{"without a grant": {granted(value.ID{}), other}, "another unit": {granted(value.NewID()), u}} {
		if _, err := svc.AccountsInUnits(ask.ctx, []value.ID{ask.unit}); !errors.Is(err, access.ErrForbidden) {
			t.Fatalf("accounts %s: %v", name, err)
		}
	}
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
	if err := svc.GrantFromInvitation(invitation, tx, u, invitee, revoked, []string{"teller"}); !errors.Is(err, access.ErrInvitationInvalid) {
		t.Fatalf("revoked inviter: %v", err)
	}
	for _, actor := range []value.ID{first, second} {
		if err := svc.GrantFromInvitation(invitation, tx, u, invitee, actor, []string{"principal"}); !errors.Is(err, access.ErrInvitationInvalid) {
			t.Fatalf("stale role ceiling: %v", err)
		}
	}
	if err := svc.GrantFromInvitation(invitation, tx, u, invitee, principal, []string{"teller"}); err != nil {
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
	if err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		return svc.GrantBoard(tenancy.WithSubject(ctx, principal.String()), tx, f, board)
	}); err == nil {
		t.Fatal("board account mismatch")
	}
	if err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error { return svc.GrantBoard(tenancy.WithSubject(ctx, board.String()), tx, f, board) }); err != nil {
		t.Fatal(err)
	}
	unitCtx := tenancy.With(ctx, tenancy.Scope{Unit: u, Foundation: f, Write: true})
	if err := pgx.BeginFunc(unitCtx, pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(unitCtx, tx); err != nil {
			return err
		}
		var visible bool
		if err := tx.QueryRow(unitCtx, "SELECT nullif(current_setting('app.foundation_id',true),'') IS NOT NULL OR EXISTS(SELECT FROM access.board_grant)").Scan(&visible); err != nil {
			return err
		}
		if visible {
			return errors.New("unit sees board scope")
		}
		for _, foundation := range []value.ID{f, value.NewID()} {
			if _, err := tx.Exec(ctx, "SELECT set_config('app.foundation_id',$1,true)", foundation.String()); err != nil {
				return err
			}
			if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT FROM access.board_grant)").Scan(&visible); err != nil {
				return err
			}
			if visible != (foundation == f) {
				return errors.New("board grant crossed foundations")
			}
		}
		return nil
	}); err != nil {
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
	check(call(board, u, "POST", "auth/invitations/"+value.NewID().String()+"/revoke", ""), 403, "")
	path := "console/foundations/" + f.String() + "/board-members"
	check(call(console, none, "GET", path, ""), 200, board.String())
	check(call(console, none, "POST", path+"/"+board.String()+"/revoke", ""), 200, board.String())
	check(call(board, added, "GET", "me/access", ""), 403, "no-membership")
	// Race two inclusive assignment ends. Exactly one operator must remain.
	exec("UPDATE access.membership SET status='active',revoked_at=NULL WHERE account_id=$1", revoked)
	ended := make(chan error, 2)
	for _, id := range []value.ID{first, second} {
		e, err := event.New(people.StaffAssignmentEnded, u, clock.Now(), people.StaffAssignmentEndedV1{UnitID: u, StaffID: staff[id], EndsOn: value.Today(clock)})
		if err != nil {
			t.Fatal(err)
		}
		go func() {
			err := bus.Dispatch(ctx, e)
			if err == nil {
				err = bus.Dispatch(ctx, e)
			}
			ended <- err
		}()
	}
	for range 2 {
		if err := <-ended; err != nil {
			t.Fatal(err)
		}
	}
	var retained, alerts, refusals int
	if err := d.Owner.QueryRow(ctx, `SELECT (SELECT count(*) FROM access.membership WHERE account_id IN ($1,$2) AND ends_on IS NULL),
 (SELECT count(*) FROM access.outbox WHERE name=$3),(SELECT count(*) FROM audit.entry WHERE action='access.membership.expiry_refused')`, first, second, access.OperatorExpiryRefused).Scan(&retained, &alerts, &refusals); err != nil || retained != 1 || alerts != 1 || refusals != 1 {
		t.Fatalf("retained %d alerts %d refusals %d: %v", retained, alerts, refusals, err)
	}
	exec("UPDATE access.membership SET ends_on=NULL WHERE account_id IN ($1,$2)", first, second)
	exec("UPDATE auth.account SET status='deactivated',deactivated_at=now() WHERE id=$1", second)
	dispatch(people.StaffAssignmentEnded, u, people.StaffAssignmentEndedV1{UnitID: u, StaffID: staff[first], EndsOn: value.Today(clock)})
	var protected bool
	if err := d.Owner.QueryRow(ctx, "SELECT ends_on IS NULL FROM access.membership WHERE account_id=$1", first).Scan(&protected); err != nil || !protected {
		t.Fatalf("sole active operator expired: %v", err)
	}
	dispatch(people.StaffAssignmentEnded, u, people.StaffAssignmentEndedV1{UnitID: u, StaffID: staff[principal], EndsOn: value.Today(clock).AddDays(1)})
	check(call(principal, u, "GET", "memberships/"+principal.String(), ""), 200, `"version":2`)
	clock.T = clock.T.Add(24 * time.Hour)
	check(call(principal, u, "GET", "me/access", ""), 200, "principal")
	clock.T = clock.T.Add(24 * time.Hour)
	if err := pgx.BeginFunc(invitation, pool, func(tx pgx.Tx) error {
		return svc.GrantFromInvitation(invitation, tx, u, invitee, principal, []string{"teller"})
	}); !errors.Is(err, access.ErrInvitationInvalid) {
		t.Fatalf("expired inviter: %v", err)
	}
	check(call(principal, u, "GET", "me/access", ""), 403, "no-membership")
}
