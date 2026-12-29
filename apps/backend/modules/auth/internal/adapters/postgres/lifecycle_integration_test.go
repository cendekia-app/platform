//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/auth"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/domain"
)

type provider struct {
	checkUnlocked func()
	application.UnwiredIdentity
	bans                       int
	url, ticket                string
	revokes                    int
	down                       bool
	banned, address            string
	lookups, sessions, factors int
}

func (p *provider) BanUser(_ context.Context, user string) error {
	if p.down {
		return application.ErrIdentityUnavailable
	}
	p.bans++
	p.banned = user
	return nil
}

func (p *provider) UnbanUser(context.Context, string) error {
	if p.down {
		return application.ErrIdentityUnavailable
	}
	if p.checkUnlocked != nil {
		p.checkUnlocked()
	}
	p.banned = ""
	return nil
}

func (p *provider) RevokeSessions(context.Context, string) error { p.sessions++; return nil }

func (p *provider) DisableMFA(context.Context, string) error { p.factors++; return nil }

func (p *provider) CreateInvitation(_ context.Context, _, link string, _ int) (application.ClerkInvitation, error) {
	return application.ClerkInvitation{ID: p.ticket, URL: link}, nil
}

type members struct {
	owner   *pgxpool.Pool
	console string
	unit    value.ID
	board   value.ID
	staff   value.ID
	access.Service
	id   value.ID
	move error
}

func (m *members) AccountsInUnits(context.Context, []value.ID) ([]value.ID, error) {
	return []value.ID{m.id}, nil
}

func (p *provider) PrimaryVerifiedEmail(context.Context, string) (string, error) {
	if p.checkUnlocked != nil {
		p.checkUnlocked()
	}
	p.lookups++
	if p.address != "" {
		return p.address, nil
	}
	return "staff@example.test", nil
}

func (*members) CanGrant(context.Context, []string) error { return nil }

func (m *members) CanMoveSignIn(context.Context, value.ID, value.ID) error { return m.move }

func fixture(t *testing.T) (postgres.Invitations, context.Context, domain.Invitation, *provider, *members) {
	t.Helper()
	d := pg.NewDatabase(t)
	ctx := t.Context()
	pg.Migrate(t, d.OwnerURL, auth.Module, audit.Module, access.Module)
	pool, err := db.OpenPool(ctx, d.AppURL, auth.Name, 4)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	now := time.Unix(123456789, 0)
	f := &effects{foundation: value.NewID()}
	p, m := &provider{url: d.ReconcileURL}, &members{owner: d.Owner, console: d.ConsoleURL}
	r := postgres.Invitations{Pool: pool, Audit: audit.NewService(pool), Effects: f, Clock: value.FixedClock{T: now}, Identity: p, Roles: m}
	i, _ := domain.NewInvitation(now, value.NewID(), value.NewID(), value.NewID(), "staff@example.test", []string{"treasurer"})
	scope := tenancy.With(tenancy.WithSubject(ctx, i.InvitedBy.String()), tenancy.Scope{Unit: i.UnitID, Foundation: f.foundation, Subject: i.InvitedBy.String(), Write: true})
	if _, _, err := r.Create(scope, "create", i, func() (application.ClerkInvitation, error) { return application.ClerkInvitation{ID: "ticket"}, nil }); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Owner.Exec(ctx, "INSERT INTO auth.account(id,clerk_user_id,kind,staff_id,foundation_id) VALUES($1,'sender','staff',$2,$3)", i.InvitedBy, value.NewID(), f.foundation); err != nil {
		t.Fatal(err)
	}
	return r, scope, i, p, m
}

func TestRotation(t *testing.T) {
	t.Parallel()
	r, ctx, i, p, m := fixture(t)
	next, replay, err := r.Resend(ctx, i.ID, "again")
	if err != nil || replay || next.TokenHash == i.TokenHash || next.Status != "pending" || next.ExpiresAt.Sub(r.Clock.Now()) != 7*24*time.Hour {
		t.Fatalf("rotate: %v", err)
	}
	if old, err := r.ByToken(t.Context(), i.TokenHash); err != nil || old.Status != "revoked" {
		t.Fatalf("the old link is %s: %v", old.Status, err)
	}
	var replaces value.ID
	if err := m.owner.QueryRow(ctx, "SELECT replaces_id FROM auth.invitation WHERE id=$1", next.ID).Scan(&replaces); err != nil || replaces != i.ID || p.revokes != 1 {
		t.Fatalf("replaces %s, %d provider revocations: %v", replaces, p.revokes, err)
	}
	if _, _, _, err := r.Accept(t.Context(), "old", i.TokenHash, "old", i.Email); !errors.Is(err, domain.ErrInvitationRevoked) {
		t.Fatalf("old: %v", err)
	}
	if same, retry, err := r.Resend(ctx, i.ID, "again"); err != nil || !retry || same.ID != next.ID {
		t.Fatalf("retry: %v", err)
	}
	if _, err := r.Revoke(ctx, next.ID, false); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := r.Accept(t.Context(), "new", next.TokenHash, "new", i.Email); !errors.Is(err, domain.ErrInvitationRevoked) {
		t.Fatalf("new: %v", err)
	}
}

func TestProviderOutage(t *testing.T) {
	t.Parallel()
	r, ctx, i, p, m := fixture(t)
	a, _, _, err := r.Accept(t.Context(), "accept", i.TokenHash, "old", i.Email)
	if err != nil {
		t.Fatal(err)
	}
	m.id = a.ID
	m.staff = i.StaffID
	p.down = true
	if _, err = r.Change(ctx, a.ID, false); !errors.Is(err, application.ErrIdentityUnavailable) {
		t.Fatalf("ban: %v", err)
	}
	if _, err = r.Change(ctx, a.ID, true); !errors.Is(err, application.ErrIdentityUnavailable) {
		t.Fatalf("unban: %v", err)
	}
	current, err := (postgres.Accounts{Pool: r.Pool}).ByClerkUser(ctx, "old")
	if err != nil || current.Status != "deactivated" {
		t.Fatalf("local denial: %v", err)
	}
	p.down = false
	if _, err = r.Change(ctx, a.ID, true); err != nil {
		t.Fatal(err)
	}
	if err = r.RetryUnit(ctx); err != nil || p.banned != "" {
		t.Fatalf("stale ban: %v", err)
	}
}

func TestRelink(t *testing.T) {
	t.Parallel()
	r, ctx, i, p, m := fixture(t)
	a, _, _, err := r.Accept(t.Context(), "accept", i.TokenHash, "old", i.Email)
	if err != nil {
		t.Fatal(err)
	}
	p.checkUnlocked = func() {
		if _, err := m.owner.Exec(ctx, "SELECT id FROM auth.account WHERE id=$1 FOR UPDATE NOWAIT", a.ID); err != nil {
			t.Errorf("provider called under account lock: %v", err)
		}
	}
	m.id = a.ID
	m.staff = i.StaffID
	email := "new@example.test"
	_, link, _, err := r.Reset(ctx, a.ID, "reset", &email)
	if err != nil || link == nil || p.sessions != 1 || p.factors != 1 {
		t.Fatalf("reset: %v", err)
	}
	if _, same, replayed, err := r.Reset(ctx, a.ID, "reset", &email); err != nil || !replayed || same == nil || same.ID != link.ID || p.sessions != 1 || p.factors != 1 {
		t.Fatalf("reset replay: %v", err)
	}
	if _, _, _, err = r.Accept(t.Context(), "wrong", link.TokenHash, "new", i.Email); !errors.Is(err, domain.ErrEmailMismatch) {
		t.Fatalf("wrong: %v", err)
	}
	updated, _, _, err := r.Accept(t.Context(), "right", link.TokenHash, "new", email)
	if err != nil || updated.ID != a.ID || p.banned != "old" {
		t.Fatalf("relink: %v", err)
	}
}

// 0003 FR-021: the right to move the sign-in is asked again when the link is sent once more and when it is used.
func TestRelinkNeedsTheRightEveryTime(t *testing.T) {
	t.Parallel()
	r, ctx, i, p, m := fixture(t)
	a, _, _, err := r.Accept(t.Context(), "accept", i.TokenHash, "old", i.Email)
	if err != nil {
		t.Fatal(err)
	}
	m.id, m.staff = a.ID, i.StaffID
	email := "new@example.test"
	m.move = access.ErrRoleNotGrantable
	if _, _, _, err = r.Reset(ctx, a.ID, "refused", &email); !errors.Is(err, access.ErrRoleNotGrantable) || p.lookups != 0 || p.sessions != 0 {
		t.Fatalf("reset without the right: %v", err)
	}
	if _, _, _, err = r.Reset(ctx, a.ID, "same address", nil); err != nil {
		t.Fatalf("reset that keeps the address: %v", err)
	}
	m.move = nil
	_, link, _, err := r.Reset(ctx, a.ID, "reset", &email)
	if err != nil {
		t.Fatal(err)
	}
	m.move = access.ErrRoleNotGrantable
	if _, _, err = r.Resend(ctx, link.ID, "again"); !errors.Is(err, access.ErrRoleNotGrantable) {
		t.Fatalf("resend without the right: %v", err)
	}
	if _, _, _, err = r.Accept(t.Context(), "use", link.TokenHash, "new", email); !errors.Is(err, access.ErrInvitationInvalid) || p.banned != "" {
		t.Fatalf("link used after the right was lost: %v", err)
	}
	m.move = nil
	p.address = strings.ToUpper(email)
	if _, _, err = r.Resend(ctx, link.ID, "again"); !errors.Is(err, application.ErrNotResendable) {
		t.Fatalf("resend to the address already in use: %v", err)
	}
	p.address = ""
	resent, _, err := r.Resend(ctx, link.ID, "again")
	if err != nil || resent.PreviousEmail != "staff@example.test" {
		t.Fatalf("a resent link must tell the address in use: %q %v", resent.PreviousEmail, err)
	}
	link = &resent
	sender := func(status string) {
		if _, err := m.owner.Exec(ctx, "UPDATE auth.account SET status=$2,deactivated_at=CASE WHEN $2='deactivated' THEN now() END WHERE id=$1", i.InvitedBy, status); err != nil {
			t.Fatal(err)
		}
	}
	sender("deactivated")
	if _, _, _, err = r.Accept(t.Context(), "use", link.TokenHash, "new", email); !errors.Is(err, access.ErrInvitationInvalid) {
		t.Fatalf("link used after its sender was deactivated: %v", err)
	}
	sender("active")
	for _, unit := range []value.ID{value.NewID(), i.UnitID} { // a child at another school counts as much
		family := value.NewID()
		if _, err = m.owner.Exec(ctx, "INSERT INTO auth.guardian_account(id,unit_id,foundation_id,guardian_id,account_id,linked_at) VALUES($1,$2,(SELECT foundation_id FROM auth.account WHERE id=$4),$3,$4,now())", family, unit, value.NewID(), a.ID); err != nil {
			t.Fatal(err)
		}
		other := "other@example.test"
		if _, _, _, err = r.Reset(ctx, a.ID, "parent", &other); !errors.Is(err, access.ErrRoleNotGrantable) {
			t.Fatalf("a parent's sign-in moved without the PIN: %v", err)
		}
		if _, _, _, err = r.Accept(t.Context(), "use", link.TokenHash, "new", email); !errors.Is(err, access.ErrInvitationInvalid) {
			t.Fatalf("link used on a parent's account: %v", err)
		}
		if _, err = m.owner.Exec(ctx, "UPDATE auth.guardian_account SET status='revoked',revoked_at=now() WHERE id=$1", family); err != nil {
			t.Fatal(err)
		}
	}
	if updated, _, _, err := r.Accept(t.Context(), "use", link.TokenHash, "new", email); err != nil || updated.ID != a.ID {
		t.Fatalf("link used with the right: %v", err)
	}
}

func (m *members) MembersWithRole(_ context.Context, role string) ([]value.ID, error) {
	if role == "treasurer" {
		return []value.ID{m.staff}, nil
	}
	return nil, nil
}

func (p *provider) RevokeInvitation(context.Context, string) error {
	if p.down {
		return application.ErrIdentityUnavailable
	}
	p.revokes++
	return nil
}

func (m *members) BoardUnits(context.Context, value.ID) ([]value.ID, error) {
	return []value.ID{m.unit}, nil
}

func (m *members) GrantBoard(_ context.Context, _ pgx.Tx, _ value.ID, id value.ID) error {
	m.board = id
	return nil
}

func TestBoardScope(t *testing.T) {
	t.Parallel()
	r, ctx, i, _, m := fixture(t)
	s, _ := tenancy.From(ctx)
	m.unit = i.UnitID
	r.Boards = m
	var err error
	r.Console, err = db.OpenConsolePool(t.Context(), m.console, 2)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Console.Pool.Close)
	if _, _, err := r.Board(tenancy.WithConsole(ctx), s.Foundation, "board@example.test", "board"); !errors.Is(err, tenancy.ErrForbidden) {
		t.Fatalf("tenant: %v", err)
	}
	console := tenancy.WithConsole(tenancy.WithConsoleIdentity(tenancy.WithSubject(t.Context(), value.NewID().String())))
	b, _, err := r.Board(console, s.Foundation, "board@example.test", "board")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.Revoke(ctx, b.ID, false); !errors.Is(err, application.ErrMissing) {
		t.Fatalf("tenant revoke: %v", err)
	}
	other := value.NewID()
	if err := pgx.BeginFunc(ctx, r.Pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "SELECT set_config('app.foundation_id',$1,true),set_config('auth.board',$2,true)", other.String(), s.Foundation.String()); err != nil {
			return err
		}
		var visible bool
		if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT FROM invitation WHERE id=$1)", b.ID).Scan(&visible); err != nil {
			return err
		}
		if visible {
			return errors.New("board invitation visible across foundations")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	list, _, err := r.List(console, application.Page{Board: &s.Foundation, Limit: 10})
	if err != nil || len(list) != 1 || list[0].ID != b.ID {
		t.Fatalf("board list: %v", err)
	}
	a, _, _, err := r.Accept(t.Context(), "accept", b.TokenHash, "board", b.Email)
	if err != nil || a.Kind != "board" || a.StaffID != nil || a.ID != m.board {
		t.Fatalf("grant: %v", err)
	}
	b, _, err = r.Board(console, s.Foundation, "other@example.test", "other")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = r.Revoke(console, b.ID, true); err != nil {
		t.Fatal(err)
	}
}

func TestExpiryRetry(t *testing.T) {
	t.Parallel()
	r, _, i, p, _ := fixture(t)
	clock := value.FixedClock{T: i.ExpiresAt}
	p.down = true
	if err := auth.Maintain(t.Context(), p.url, p, clock); !errors.Is(err, application.ErrIdentityUnavailable) {
		t.Fatalf("outage: %v", err)
	}
	old, err := r.ByToken(t.Context(), i.TokenHash)
	if err != nil || old.Status != "expired" {
		t.Fatalf("expiry: %v", err)
	}
	p.down = false
	for range 2 {
		if err := auth.Maintain(t.Context(), p.url, p, clock); err != nil {
			t.Fatal(err)
		}
	}
	if p.revokes != 1 {
		t.Fatalf("revocations %d", p.revokes)
	}
}

func TestAccountScope(t *testing.T) {
	t.Parallel()
	r, ctx, i, _, _ := fixture(t)
	if _, err := r.Change(ctx, i.InvitedBy, false); !errors.Is(err, application.ErrSelf) {
		t.Fatalf("self: %v", err)
	}
	if _, _, _, err := r.Reset(ctx, value.NewID(), "reset", nil); !errors.Is(err, application.ErrMissing) {
		t.Fatalf("outside unit: %v", err)
	}
}

func TestBanDelivery(t *testing.T) {
	t.Parallel()
	r, ctx, i, p, m := fixture(t)
	a, _, _, err := r.Accept(t.Context(), "accept", i.TokenHash, "old", i.Email)
	if err != nil {
		t.Fatal(err)
	}
	m.id = a.ID
	p.down = true
	if _, err = r.Change(ctx, a.ID, false); !errors.Is(err, application.ErrIdentityUnavailable) {
		t.Fatalf("ban: %v", err)
	}
	bus := event.NewLocalBus()
	if err := r.Subscribe(bus); err != nil {
		t.Fatal(err)
	}
	e, err := event.New(domain.AccountDeactivated, i.UnitID, r.Clock.Now(), domain.AccountDeactivatedV1{AccountID: a.ID, UnitID: i.UnitID, DeactivatedAt: r.Clock.Now()})
	if err != nil {
		t.Fatal(err)
	}
	relay := tenancy.With(t.Context(), tenancy.Scope{Unit: i.UnitID, Subject: event.RelaySubject, Write: true})
	if err := bus.Dispatch(relay, e); err == nil {
		t.Fatal("lost retry")
	}
	p.down = false
	for range 2 {
		if err := bus.Dispatch(relay, e); err != nil {
			t.Fatal(err)
		}
	}
	if p.banned != "old" || p.bans != 1 {
		t.Fatalf("bans: %d", p.bans)
	}
}

func (*provider) HasSecondFactor(context.Context, string) (bool, error) { return true, nil }

func TestAccountDirectory(t *testing.T) {
	t.Parallel()
	r, ctx, i, _, m := fixture(t)
	a, _, _, err := r.Accept(t.Context(), "accept", i.TokenHash, "old", i.Email)
	if err != nil {
		t.Fatal(err)
	}
	page := application.Page{Limit: 1, Status: "active"}
	if rows, _, err := r.Accounts(ctx, page); err != nil || len(rows) != 0 {
		t.Fatalf("out of scope: %v", err)
	}
	m.id = a.ID
	rows, next, err := r.Accounts(ctx, page)
	if err != nil || len(rows) != 1 || rows[0].ID != a.ID || next != nil {
		t.Fatalf("in scope: %v", err)
	}
	got, err := r.Get(ctx, a.ID)
	if err != nil || got.MFAEnrolled == nil || !*got.MFAEnrolled {
		t.Fatalf("MFA: %v", err)
	}
	if _, err := r.Change(ctx, a.ID, false); err != nil {
		t.Fatal(err)
	}
	if rows, _, err := r.Accounts(ctx, page); err != nil || len(rows) != 0 {
		t.Fatalf("inactive: %v", err)
	}
}

type recordedAudit struct {
	audit.Service
	actions []string
}

func (a *recordedAudit) Record(ctx context.Context, tx pgx.Tx, e audit.Entry) error {
	if len(e.Changes) != 1 || e.Changes[0].Field != "status" {
		return errors.New("expected only a status change")
	}
	if err := a.Service.Record(ctx, tx, e); err != nil {
		return err
	}
	a.actions = append(a.actions, e.Action)
	return nil
}

func TestLifecycleAudit(t *testing.T) {
	t.Parallel()
	r, ctx, i, _, m := fixture(t)
	log := &recordedAudit{Service: r.Audit}
	r.Audit = log
	next, _, err := r.Resend(ctx, i.ID, "again")
	if err != nil {
		t.Fatal(err)
	}
	a, _, _, err := r.Accept(t.Context(), "accept", next.TokenHash, "user", i.Email)
	if err != nil {
		t.Fatal(err)
	}
	m.id, m.staff = a.ID, i.StaffID
	for _, active := range []bool{false, true} {
		if _, err := r.Change(ctx, a.ID, active); err != nil {
			t.Fatal(err)
		}
	}
	email := "relink@example.test"
	_, link, _, err := r.Reset(ctx, a.ID, "reset", &email)
	if err != nil || link == nil {
		t.Fatalf("reset: %v", err)
	}
	r.Clock = value.FixedClock{T: link.ExpiresAt}
	for range 2 {
		if err := r.RetryUnit(ctx); err != nil {
			t.Fatal(err)
		}
	}
	want := []string{
		"auth.invitation.revoke", "auth.invitation.resend", "auth.invitation.accept",
		"auth.account.deactivate", "auth.account.reactivate",
		"auth.invitation.create", "auth.account.reset", "auth.invitation.expire",
	}
	if !slices.Equal(log.actions, want) {
		t.Fatalf("actions: %v", log.actions)
	}
}

func TestOperatorDeactivation(t *testing.T) {
	t.Parallel()
	r, ctx, i, p, m := fixture(t)
	first, _, _, err := r.Accept(t.Context(), "accept", i.TokenHash, "initial", i.Email)
	if err != nil {
		t.Fatal(err)
	}
	s, _ := tenancy.From(ctx)
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := m.owner.Exec(ctx, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	add := func(id value.ID) {
		exec("INSERT INTO access.membership(account_id,unit_id,foundation_id) VALUES($1,$2,$3)", id, i.UnitID, s.Foundation)
		exec("INSERT INTO access.membership_role(account_id,unit_id,role) VALUES($1,$2,'operator')", id, i.UnitID)
	}
	add(first.ID)
	m.id = first.ID
	refuse := func() {
		t.Helper()
		if _, err := r.Change(ctx, first.ID, false); !errors.Is(err, application.ErrLast) {
			t.Fatalf("last operator: %v", err)
		}
	}
	refuse()
	second := value.NewID()
	exec("INSERT INTO auth.account(id,clerk_user_id,kind,staff_id,foundation_id,status,deactivated_at) VALUES($1,'peer','staff',$2,$3,'deactivated',now())", second, value.NewID(), s.Foundation)
	add(second)
	refuse()
	exec("UPDATE auth.account SET status='active',deactivated_at=NULL WHERE id=$1", second)
	results := make(chan error, 2)
	for actor, target := range map[value.ID]value.ID{first.ID: second, second: first.ID} {
		go func() {
			scope := s
			scope.Subject = actor.String()
			repo := r
			repo.Roles = &members{id: target}
			_, e := repo.Change(tenancy.With(tenancy.WithSubject(ctx, scope.Subject), scope), target, false)
			results <- e
		}()
	}
	one, two := <-results, <-results
	if one != nil {
		one, two = two, one
	}
	if one != nil || !errors.Is(two, application.ErrLast) || p.bans != 1 {
		t.Fatalf("concurrent deactivation: %v %v", one, two)
	}
	var kept int
	if err := m.owner.QueryRow(ctx, "SELECT count(*) FROM access.membership WHERE revoked_at IS NULL").Scan(&kept); err != nil || kept != 2 {
		t.Fatalf("%d memberships after a deactivation, want 2: %v", kept, err)
	}
}

func TestResetValidationAndRollback(t *testing.T) {
	t.Parallel()
	r, ctx, i, p, m := fixture(t)
	a, _, _, err := r.Accept(t.Context(), "accept", i.TokenHash, "initial", i.Email)
	if err != nil {
		t.Fatal(err)
	}
	m.id, m.staff = a.ID, i.StaffID
	for _, email := range []string{"", "broken", "Name <new@example.test>", " new@example.test", "STAFF@example.test", strings.Repeat("a", 250) + "@b.test"} {
		if _, _, _, err := r.Reset(ctx, a.ID, "invalid", &email); !errors.Is(err, application.ErrResetEmail) || p.lookups != 0 || p.sessions != 0 || p.factors != 0 {
			t.Fatalf("invalid email accepted or provider called: %v", err)
		}
	}
	if _, err := m.owner.Exec(ctx, `CREATE FUNCTION auth.fail_reset() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'rollback reset'; END $$;
 CREATE CONSTRAINT TRIGGER fail_reset AFTER INSERT ON auth.sign_in_reset DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION auth.fail_reset()`); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := r.Reset(ctx, a.ID, "fail", nil); err == nil || !strings.Contains(err.Error(), "rollback reset") || p.sessions != 0 || p.factors != 0 {
		t.Fatalf("failed commit leaked reset: %v", err)
	}
	p.ticket = "relink"
	email := "new@example.test"
	if _, _, _, err := r.Reset(ctx, a.ID, "fail-relink", &email); err == nil || p.revokes != 1 || p.sessions != 0 || p.factors != 0 {
		t.Fatalf("failed save kept the provider invitation: %d revocations, %v", p.revokes, err)
	}
}

func TestProviderLease(t *testing.T) {
	t.Parallel()
	r, ctx, i, p, m := fixture(t)
	a, _, _, err := r.Accept(t.Context(), "accept", i.TokenHash, "old", i.Email)
	if err != nil {
		t.Fatal(err)
	}
	m.id = a.ID
	p.down = true
	if _, err = r.Change(ctx, a.ID, false); !errors.Is(err, application.ErrIdentityUnavailable) {
		t.Fatalf("ban: %v", err)
	}
	p.down = false
	lease := func(offset string) {
		t.Helper()
		tag, err := m.owner.Exec(ctx, "UPDATE auth.provider_retry SET leased_until=clock_timestamp()+$2::interval WHERE id=$1", a.ID, offset)
		if err != nil || tag.RowsAffected() != 1 {
			t.Fatalf("set lease: %d rows, %v", tag.RowsAffected(), err)
		}
	}
	// Another worker is calling the provider: neither a retry nor a reactivation may interleave.
	lease("1 minute")
	if err = r.RetryUnit(ctx); !errors.Is(err, application.ErrIdentityUnavailable) || p.bans != 0 {
		t.Fatalf("held lease: %d bans, %v", p.bans, err)
	}
	if _, err = r.Change(ctx, a.ID, true); !errors.Is(err, application.ErrIdentityUnavailable) {
		t.Fatalf("reactivated during a ban: %v", err)
	}
	// That worker crashed: the next run takes the job over once.
	lease("-1 second")
	for range 2 {
		if err = r.RetryUnit(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if p.bans != 1 || p.banned != "old" {
		t.Fatalf("expired lease: %d bans of %q", p.bans, p.banned)
	}
}

func TestUnbanDelivery(t *testing.T) {
	t.Parallel()
	r, ctx, i, p, m := fixture(t)
	a, _, _, err := r.Accept(t.Context(), "accept", i.TokenHash, "initial", i.Email)
	if err != nil {
		t.Fatal(err)
	}
	p.checkUnlocked = func() {
		if _, err := m.owner.Exec(ctx, "SELECT id FROM auth.account WHERE id=$1 FOR UPDATE NOWAIT", a.ID); err != nil {
			t.Errorf("provider called under account lock: %v", err)
		}
	}
	m.id = a.ID
	if _, err = r.Change(ctx, a.ID, false); err != nil {
		t.Fatal(err)
	}
	p.down = true
	if _, err = r.Change(ctx, a.ID, true); !errors.Is(err, application.ErrIdentityUnavailable) {
		t.Fatalf("expected outage: %v", err)
	}
	p.down = false
	bus := event.NewLocalBus()
	if err := r.Subscribe(bus); err != nil {
		t.Fatal(err)
	}
	var e event.Event
	if err := m.owner.QueryRow(ctx, "SELECT id,name,unit_id,occurred_at,payload FROM auth.outbox WHERE name='auth.unban_requested'").Scan(&e.ID, &e.Name, &e.UnitID, &e.OccurredAt, &e.Payload); err != nil {
		t.Fatal(err)
	}
	relay := tenancy.With(t.Context(), tenancy.Scope{Unit: i.UnitID, Subject: event.RelaySubject, Write: true})
	for range 2 {
		if err := bus.Dispatch(relay, e); err != nil {
			t.Fatal(err)
		}
	}
	got, err := r.Get(ctx, a.ID)
	if err != nil || got.Status != "active" || p.banned != "" || got.Version != a.Version+2 {
		t.Fatalf("activation: %s %v", got.Status, err)
	}
}
