package http

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/domain"
)

type store struct {
	inv    domain.Invitation
	err    error
	replay bool
}

func (s *store) Create(_ context.Context, _ string, i domain.Invitation, issue func() (application.ClerkInvitation, error)) (domain.Invitation, bool, error) {
	if _, err := issue(); err != nil {
		return domain.Invitation{}, false, err
	}
	s.inv = i
	return i, s.replay, s.err
}
func (s *store) ByToken(_ context.Context, d [32]byte) (domain.Invitation, error) {
	if d != s.inv.TokenHash {
		return domain.Invitation{}, domain.ErrInvitationNotFound
	}
	return s.inv, nil
}
func (s *store) Accept(context.Context, string, [32]byte, string, string) (application.Account, value.ID, bool, error) {
	return application.Account{ID: value.NewID(), Kind: "staff", Status: "active", Version: 1}, s.inv.UnitID, s.replay, s.err
}

type ports struct {
	application.UnwiredIdentity
	grant error
}

func (ports) CheckStaff(context.Context, value.ID, value.Date) error { return nil }
func (p ports) CanGrant(context.Context, []string) error             { return p.grant }
func (ports) CreateInvitation(context.Context, string, string, int) (application.ClerkInvitation, error) {
	return application.ClerkInvitation{ID: "inv_1", URL: "https://example.test/t"}, nil
}
func (ports) PrimaryVerifiedEmail(context.Context, string) (string, error) {
	return "guru@example.test", nil
}
func (ports) UnitName(context.Context, value.ID) (string, error) { return "MTs Contoh", nil }

func newHandlers(s *store, p ports) invitationHandlers {
	return invitationHandlers{uc: &application.StaffInvitations{Store: s, Permissions: p, Identity: p, Units: p,
		Clock: value.FixedClock{T: time.Unix(1_700_000_000, 0)}, WebOrigin: "https://example.test"}}
}

func status(err error) int {
	var p *app.ProblemDetails
	if errors.As(err, &p) {
		return p.Status
	}
	return 0
}

func TestCreateInvitation(t *testing.T) {
	t.Parallel()
	ctx := tenancy.With(t.Context(), tenancy.Scope{Unit: value.NewID(), Subject: value.NewID().String(), Write: true})
	in := &createInvitationInput{Body: CreateInvitationRequest{StaffID: value.NewID(), Email: "Guru@Example.test", Roles: []string{"treasurer"}}}
	out, err := newHandlers(&store{}, ports{}).create(ctx, in)
	if err != nil || out.Body.Status != "pending" || out.Body.MaskedEmail != "g***@example.test" {
		t.Fatalf("create: %+v %v", out, err)
	}
	if got := out.Body.ExpiresAt.Sub(out.Body.CreatedAt); got != 168*time.Hour {
		t.Fatalf("expiry window %v", got)
	}
	for name, tc := range map[string]struct {
		st   *store
		p    ports
		want int
	}{
		"account exists":   {&store{err: domain.ErrAccountExists}, ports{}, 409},
		"pending":          {&store{err: domain.ErrInvitationPending}, ports{}, 409},
		"role not allowed": {&store{}, ports{grant: access.ErrRoleNotGrantable}, 422},
		"unwired access":   {&store{}, ports{grant: application.ErrUnavailable}, 501},
	} {
		if _, err := newHandlers(tc.st, tc.p).create(ctx, in); status(err) != tc.want {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestInspectAndAcceptInvitation(t *testing.T) {
	t.Parallel()
	inv, token := domain.NewInvitation(time.Unix(1_700_000_000, 0), value.NewID(), value.NewID(), value.NewID(), "guru@example.test", []string{"treasurer"})
	h := newHandlers(&store{inv: inv}, ports{})
	p, err := h.inspect(t.Context(), &inspectInvitationInput{Token: token})
	if err != nil || *p.Body.UnitName != "MTs Contoh" || p.Body.MaskedEmail != "g***@example.test" {
		t.Fatalf("inspect: %+v %v", p, err)
	}
	if _, err := h.inspect(t.Context(), &inspectInvitationInput{Token: "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"}); status(err) != 404 {
		t.Fatalf("unknown token: %v", err)
	}
	in := &acceptInvitationInput{Body: InvitationToken{Token: token}}
	if _, err := h.accept(t.Context(), in); status(err) != 403 {
		t.Fatalf("no session identity must be refused: %v", err)
	}
	ctx := context.WithValue(t.Context(), clerkUserKey{}, "user_test")
	out, err := h.accept(ctx, in)
	if err != nil || out.Body.UnitID == nil || out.IdempotentReplayed != "" {
		t.Fatalf("accept: %+v %v", out, err)
	}
	for want, e := range map[int]error{403: domain.ErrEmailMismatch, 409: domain.ErrInvitationUsed, 503: application.ErrIdentityUnavailable} {
		if _, err := newHandlers(&store{inv: inv, err: e}, ports{}).accept(ctx, in); status(err) != want {
			t.Errorf("%v: %v", e, err)
		}
	}
}

func TestUnwiredInvitationsFailClosed(t *testing.T) {
	t.Parallel()
	h := invitationHandlers{uc: &application.StaffInvitations{Store: &store{}, Permissions: application.UnwiredPermissions{},
		Identity: application.UnwiredIdentity{}, Units: application.UnwiredUnits{}, Clock: value.FixedClock{}}}
	ctx := tenancy.With(t.Context(), tenancy.Scope{Unit: value.NewID(), Subject: value.NewID().String(), Write: true})
	_, err := h.create(ctx, &createInvitationInput{Body: CreateInvitationRequest{StaffID: value.NewID(), Email: "a@example.test", Roles: []string{"treasurer"}}})
	if status(err) != 501 {
		t.Fatalf("unwired create: %v", err)
	}
}

func TestInvitationKeyMismatch(t *testing.T) {
	t.Parallel()
	var p *app.ProblemDetails
	if !errors.As(invitationProblem(domain.ErrKeyReused), &p) || p.Status != 422 || p.Type != problemBase+"idempotency-key-reused" {
		t.Fatal("unexpected key reuse problem")
	}
}

func TestInvitationCeilingProblem(t *testing.T) {
	t.Parallel()
	var p *app.ProblemDetails
	if !errors.As(invitationProblem(access.ErrInvitationInvalid), &p) || p.Status != 422 || p.Type != problemBase+"invitation-no-longer-valid" {
		t.Fatal("unexpected stale invitation problem")
	}
}

func TestResetEmailProblem(t *testing.T) {
	t.Parallel()
	var p *app.ProblemDetails
	if !errors.As(lifecycleProblem(application.ErrResetEmail), &p) || p.Status != 422 {
		t.Fatal("expected 422 for invalid reset email")
	}
}
