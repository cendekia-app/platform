//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"log/slog"
	"slices"

	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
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
	application.UnwiredIdentity
	bans              int
	url               string
	revokes           int
	down              bool
	banned            string
	sessions, factors int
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
	p.banned = ""
	return nil
}

func (p *provider) RevokeSessions(context.Context, string) error { p.sessions++; return nil }

func (p *provider) DisableMFA(context.Context, string) error { p.factors++; return nil }

func (*provider) CreateInvitation(_ context.Context, _, link string, _ int) (application.ClerkInvitation, error) {
	return application.ClerkInvitation{URL: link}, nil
}

type members struct {
	console string
	unit    value.ID
	board   value.ID
	staff   value.ID
	access.Service
	id value.ID
}

func (m *members) AccountsInUnits(context.Context, []value.ID) ([]value.ID, error) {
	return []value.ID{m.id}, nil
}

func (*members) IsLastOperator(context.Context, value.ID) (bool, error) { return false, nil }

func (*members) CanGrant(context.Context, []string) error { return nil }

func fixture(t *testing.T) (postgres.Invitations, context.Context, domain.Invitation, *provider, *members) {
	t.Helper()
	d := pg.NewDatabase(t)
	ctx := t.Context()
	if err := fx.New(app.Kernel(ctx, config.Config{DatabaseURL: d.OwnerURL}, slog.New(slog.DiscardHandler)), auth.Module, audit.Module, app.Migrate).Err(); err != nil {
		t.Fatal(err)
	}
	pool, err := db.OpenPool(ctx, d.AppURL, auth.Name, 4)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	now := time.Unix(123456789, 0)
	f := &effects{foundation: value.NewID()}
	p, m := &provider{url: d.ReconcileURL}, &members{console: d.ConsoleURL}
	r := postgres.Invitations{Pool: pool, Audit: audit.NewService(pool), Effects: f, Clock: value.FixedClock{T: now}, Identity: p, Roles: m}
	i, _ := domain.NewInvitation(now, value.NewID(), value.NewID(), value.NewID(), "staff@example.test", []string{"treasurer"})
	scope := tenancy.With(tenancy.WithSubject(ctx, i.InvitedBy.String()), tenancy.Scope{Unit: i.UnitID, Foundation: f.foundation, Subject: i.InvitedBy.String(), Write: true})
	if _, _, err := r.Create(scope, "create", i, func() (application.ClerkInvitation, error) { return application.ClerkInvitation{ID: "ticket"}, nil }); err != nil {
		t.Fatal(err)
	}
	return r, scope, i, p, m
}

func TestRotation(t *testing.T) {
	t.Parallel()
	r, ctx, i, _, _ := fixture(t)
	next, replay, err := r.Resend(ctx, i.ID, "again")
	if err != nil || replay || next.TokenHash == i.TokenHash {
		t.Fatalf("rotate: %v", err)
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
