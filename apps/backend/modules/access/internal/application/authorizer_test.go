package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/authz"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/domain"
)

var testClock = value.FixedClock{T: time.Date(2026, 12, 15, 8, 0, 0, 0, time.UTC)}

// inUnit is a request context on a unit route: subject acting on unit.
func inUnit(subject string, unit value.ID, write bool) context.Context {
	ctx := tenancy.WithSubject(context.Background(), subject)
	return tenancy.With(ctx, tenancy.Scope{Subject: subject, Unit: unit, Write: write})
}

// TestAuthorizerMatrix decides every Pilot permission for every login role
// (spec 0005 NFR-003) and expects what the matrix says: Y and own allow; sR,
// sW and C refuse until support grants and console membership exist (ST-04.7);
// a read-only role never holds anything but reads; implicit permissions belong
// to everyone. TestMatrixMatchesSpec ties the matrix to the spec itself.
func TestAuthorizerMatrix(t *testing.T) {
	t.Parallel()
	unit := value.NewID()
	access := map[string]application.Access{}
	for _, r := range domain.LoginRoles() {
		access[string(r)] = member(r.ReadOnly(), r)
	}
	az := application.NewAuthorizer(&fakeMemberships{access: access}, nil, time.Minute, testClock, false)
	for _, perm := range pilotPermissions() {
		g, _ := domain.Pilot(perm)
		for _, r := range domain.LoginRoles() {
			cell := g.Cell(r)
			want := domain.Implicit(perm) ||
				((cell == domain.CellAll || cell == domain.CellOwn) &&
					(!r.ReadOnly() || domain.IsRead(perm)) && !domain.ConsoleOnly(perm))
			err := az.Authorize(inUnit(string(r), unit, !r.ReadOnly()), perm)
			if got := err == nil; got != want {
				t.Errorf("%s as %s: allowed = %v, want %v (%v)", perm, r, got, want, err)
			}
			if err != nil && !errors.Is(err, authz.ErrForbidden) {
				t.Errorf("%s as %s: a refusal must be ErrForbidden: %v", perm, r, err)
			}
		}
	}
}

func pilotPermissions() []string {
	var perms []string
	seen := map[string]bool{}
	for _, r := range domain.LoginRoles() {
		for _, g := range domain.Permissions(r) {
			if !seen[g.Permission] {
				seen[g.Permission] = true
				perms = append(perms, g.Permission)
			}
		}
	}
	return perms
}

func TestAuthorizerRefuses(t *testing.T) {
	t.Parallel()
	unit := value.NewID()
	repo := &fakeMemberships{access: map[string]application.Access{
		"operator":     member(false, domain.Operator),
		"teacher":      member(false, domain.HomeroomTeacher),
		"board-as-op":  member(true, domain.Operator), // a read-only membership caps every role
		"roleless":     member(false),
		"elsewhere-op": {}, // a member of another unit only
	}}
	az := application.NewAuthorizer(repo, nil, time.Minute, testClock, false)
	for _, tc := range []struct {
		name string
		ctx  context.Context
		perm string
	}{
		{"no subject", context.Background(), "finance.deposit.read"},
		{"unknown permission", inUnit("operator", unit, true), "finance.money.print"},
		{"later-release permission", inUnit("operator", unit, true), "finance.savings_va_instruction.create"},
		{"homeroom teacher edits profile", inUnit("teacher", unit, true), "org.unit.update"},
		{"read-only membership writes", inUnit("board-as-op", unit, false), "finance.savings_card.block"},
		{"member without roles", inUnit("roleless", unit, true), "finance.savings_card.block"},
		{"not a member of the unit", inUnit("elsewhere-op", unit, true), "finance.savings_card.block"},
		{"console permission", tenancy.WithSubject(context.Background(), "operator"), "finance.reconciliation_run.read"},
	} {
		if err := az.Authorize(tc.ctx, tc.perm); !errors.Is(err, authz.ErrForbidden) {
			t.Errorf("%s: err = %v, want ErrForbidden", tc.name, err)
		}
	}
	if err := az.Authorize(inUnit("operator", unit, true), "org.unit.update"); err != nil {
		t.Errorf("operator edits profile: %v", err)
	}
	if err := az.Authorize(inUnit("operator", unit, true), "finance.savings_card.block"); err != nil {
		t.Errorf("operator blocks a savings card: %v", err)
	}
	if err := az.Authorize(inUnit("board-as-op", unit, false), "access.membership.read"); err != nil {
		t.Errorf("a read-only operator still reads: %v", err)
	}
}

func TestAuthorizerWithoutUnit(t *testing.T) {
	t.Parallel()
	repo := &fakeMemberships{access: map[string]application.Access{
		"principal": member(false, domain.Principal),
		"teller":    member(false, domain.Teller),
	}}
	az := application.NewAuthorizer(repo, nil, time.Minute, testClock, false)
	ctx := func(s string) context.Context { return tenancy.WithSubject(context.Background(), s) }
	if err := az.Authorize(ctx("principal"), "access.role.read"); err != nil {
		t.Errorf("a principal lists roles in any unit: %v", err)
	}
	if err := az.Authorize(ctx("teller"), "access.role.read"); !errors.Is(err, authz.ErrForbidden) {
		t.Errorf("a teller does not list roles: %v", err)
	}
	if err := az.Authorize(ctx("nobody"), "auth.me.read"); err != nil {
		t.Errorf("an implicit permission needs no role: %v", err)
	}
}

func TestAuthorizerLocalDev(t *testing.T) {
	t.Parallel()
	repo := &fakeMemberships{}
	ctx := inUnit(tenancy.LocalSubject, value.NewID(), true)
	if err := application.NewAuthorizer(repo, nil, time.Minute, testClock, true).Authorize(ctx, "finance.savings_card.block"); err != nil {
		t.Errorf("the local subject holds everything in local dev: %v", err)
	}
	if err := application.NewAuthorizer(repo, nil, time.Minute, testClock, false).Authorize(ctx, "finance.savings_card.block"); err == nil {
		t.Error("the local subject outside local dev is a stranger")
	}
}

func TestAuthorizerUnavailable(t *testing.T) {
	t.Parallel()
	az := application.NewAuthorizer(&fakeMemberships{}, nil, time.Minute, testClock, false)
	err := az.Authorize(inUnit("broken", value.NewID(), true), "finance.deposit.read")
	if err == nil || errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("a database error must be neither allowed nor forbidden: %v", err)
	}
}

// TestAuthorizerCache proves reads cost no query on a warm cache (NFR-002),
// share the answer the tenancy resolver just read, and that writes read again.
func TestAuthorizerCache(t *testing.T) {
	t.Parallel()
	unit := value.NewID()
	repo := &fakeMemberships{access: map[string]application.Access{"treasurer": member(false, domain.Treasurer)}}
	m := application.NewMemberships(repo, false)
	az := application.NewAuthorizer(repo, m, time.Minute, testClock, false)
	ctx := inUnit("treasurer", unit, true)
	if _, err := m.Resolve(ctx, "treasurer", unit); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		if err := az.Authorize(ctx, "finance.deposit.read"); err != nil {
			t.Fatal(err)
		}
	}
	if n := repo.reads.Load(); n != 1 {
		t.Fatalf("reads after resolve and three warm reads = %d, want 1", n)
	}
	if err := az.Authorize(ctx, "finance.savings_card.block"); err != nil {
		t.Fatal(err)
	}
	if n := repo.reads.Load(); n != 2 {
		t.Fatalf("a write must read again: reads = %d, want 2", n)
	}
	repo.access["treasurer"] = member(false) // the role is revoked
	if err := az.Authorize(ctx, "finance.savings_card.block"); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("a revoked role must not write, even with a warm cache: %v", err)
	}
}

func TestFoundationPermission(t *testing.T) {
	t.Parallel()
	repo := &fakeMemberships{access: map[string]application.Access{"principal": member(false, domain.Principal)}}
	az := application.NewAuthorizer(repo, nil, time.Minute, testClock, false)
	scope := tenancy.Scope{Subject: "principal", Foundation: value.NewID(), Units: []value.ID{value.NewID(), value.NewID()}}
	ctx := tenancy.With(tenancy.WithSubject(t.Context(), scope.Subject), scope)
	if err := az.Authorize(ctx, "org.foundation_unit.read"); err != nil {
		t.Fatal(err)
	}
	if repo.reads.Load() != 2 {
		t.Fatalf("checked %d units, want both", repo.reads.Load())
	}
	if err := az.Authorize(ctx, "org.unit.update"); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("foundation write: %v", err)
	}
	if err := az.Authorize(tenancy.WithSubject(ctx, "other"), "org.foundation_unit.read"); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("wrong subject: %v", err)
	}
	repo.access["principal"] = member(false)
	if err := az.Authorize(authz.FreshReads(ctx), "org.foundation_unit.read"); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("deferred read kept a revoked role: %v", err)
	}
}

func TestMembershipExpiresAfterTTL(t *testing.T) {
	t.Parallel()
	clock := &value.FixedClock{T: time.Unix(100, 0)}
	repo := &fakeMemberships{access: map[string]application.Access{"treasurer": member(false, domain.Treasurer)}}
	az := application.NewAuthorizer(repo, nil, time.Minute, clock, false)
	ctx := inUnit("treasurer", value.NewID(), true)
	if err := az.Authorize(ctx, "finance.deposit.read"); err != nil {
		t.Fatal(err)
	}
	repo.access["treasurer"] = member(false)
	clock.T = clock.T.Add(59 * time.Second)
	if err := az.Authorize(ctx, "finance.deposit.read"); err != nil {
		t.Fatalf("cache expired early: %v", err)
	}
	clock.T = clock.T.Add(2 * time.Second)
	if err := az.Authorize(ctx, "finance.deposit.read"); !errors.Is(err, authz.ErrForbidden) || repo.reads.Load() != 2 {
		t.Fatalf("expired read: %v, queries %d", err, repo.reads.Load())
	}
}

type consoleStaff string

func (c consoleStaff) ConsoleMember(_ context.Context, subject string) (bool, error) {
	return subject == string(c), nil
}

// A permission shared with school roles is decided by console membership for a
// console identity with no unit (spec 0005 CellConsole).
func TestAuthorizerSharedConsolePermission(t *testing.T) {
	t.Parallel()
	az := application.NewAuthorizer(&fakeMemberships{}, nil, time.Minute, testClock, false)
	az.Console = consoleStaff("staff")
	console := func(subject string) context.Context {
		return tenancy.WithConsoleIdentity(tenancy.WithSubject(context.Background(), subject))
	}
	for _, perm := range []string{"entitlement.agreement.read", "billing.plan.read"} {
		if err := az.Authorize(console("staff"), perm); err != nil {
			t.Errorf("console staff %s: %v", perm, err)
		}
		if err := az.Authorize(console("stranger"), perm); !errors.Is(err, authz.ErrForbidden) {
			t.Errorf("unlisted console identity %s: %v", perm, err)
		}
		if err := az.Authorize(tenancy.WithSubject(context.Background(), "staff"), perm); !errors.Is(err, authz.ErrForbidden) {
			t.Errorf("tenant identity %s: %v", perm, err)
		}
	}
}

func TestDeferredReadBypassesWarmRole(t *testing.T) {
	repo := &fakeMemberships{access: map[string]application.Access{"treasurer": member(false, domain.Treasurer)}}
	az := application.NewAuthorizer(repo, nil, time.Minute, testClock, false)
	ctx := inUnit("treasurer", value.NewID(), true)
	if err := az.Authorize(ctx, "finance.deposit.read"); err != nil {
		t.Fatal(err)
	}
	repo.access["treasurer"] = member(false)
	if err := az.Authorize(authz.FreshReads(ctx), "finance.deposit.read"); !errors.Is(err, authz.ErrForbidden) {
		t.Fatal("revoked reader retained access")
	}
}
