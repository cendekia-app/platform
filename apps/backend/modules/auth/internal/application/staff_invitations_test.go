package application

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/domain"
)

type fakeInvites struct {
	IdentityProvider
	inv                  domain.Invitation
	link, revoked, email string
	outage, failCommit   bool
	accepted             int
}

func (f *fakeInvites) CreateInvitation(_ context.Context, _, redirect string, _ int) (ClerkInvitation, error) {
	if f.outage {
		return ClerkInvitation{}, ErrIdentityUnavailable
	}
	f.link = redirect
	return ClerkInvitation{ID: "inv_1", URL: "https://example.test/ticket"}, nil
}
func (f *fakeInvites) RevokeInvitation(_ context.Context, id string) error {
	f.revoked = id
	return nil
}
func (f *fakeInvites) PrimaryVerifiedEmail(context.Context, string) (string, error) {
	if f.outage {
		return "", ErrIdentityUnavailable
	}
	return f.email, nil
}
func (*fakeInvites) CheckStaff(context.Context, value.ID, value.Date) error { return nil }
func (*fakeInvites) CanGrant(context.Context, []string) error               { return nil }
func (f *fakeInvites) Create(_ context.Context, _ string, i domain.Invitation, issue func() (ClerkInvitation, error)) (domain.Invitation, bool, error) {
	if _, err := issue(); err != nil {
		return domain.Invitation{}, false, err
	}
	if f.failCommit {
		return domain.Invitation{}, false, errors.New("enqueue failed")
	}
	f.inv = i
	return i, false, nil
}
func (f *fakeInvites) ByToken(_ context.Context, digest [32]byte) (domain.Invitation, error) {
	if digest != f.inv.TokenHash {
		return domain.Invitation{}, domain.ErrInvitationNotFound
	}
	return f.inv, nil
}
func (f *fakeInvites) Accept(context.Context, string, [32]byte, string, string) (Account, value.ID, bool, error) {
	f.accepted++
	return Account{}, f.inv.UnitID, false, nil
}

func TestInviteProviderFailure(t *testing.T) {
	t.Parallel()
	f := &fakeInvites{outage: true}
	svc := StaffInvitations{Store: f, Identity: f, Permissions: f, WebOrigin: "https://example.test", Clock: value.FixedClock{T: time.Unix(123456789, 0)}}
	ctx := tenancy.With(t.Context(), tenancy.Scope{Unit: value.NewID(), Subject: value.NewID().String(), Write: true})
	staff := value.NewID()
	create := func() error {
		_, _, err := svc.Create(ctx, "key", staff, "staff@example.test", []string{"treasurer"})
		return err
	}
	if err := create(); !errors.Is(err, ErrIdentityUnavailable) || f.link != "" {
		t.Fatal("created during outage")
	}
	f.outage = false
	f.failCommit = true
	if err := create(); err == nil || f.revoked != "inv_1" {
		t.Fatal("provider ticket survived rollback")
	}
	f.failCommit = false
	if err := create(); err != nil {
		t.Fatal(err)
	}
	_, token, ok := strings.Cut(f.link, "/undangan#token=")
	if !ok || len(token) != 43 || strings.Contains(f.link, "?token=") {
		t.Fatal("missing token")
	}
	accept := func() error {
		_, _, _, err := svc.Accept(t.Context(), "key", token, "user_test")
		return err
	}
	f.outage = true
	if err := accept(); !errors.Is(err, ErrIdentityUnavailable) {
		t.Fatal("accepted during outage")
	}
	f.outage = false
	f.email = "other@example.test"
	if err := accept(); !errors.Is(err, domain.ErrEmailMismatch) || f.accepted != 0 {
		t.Fatal("mismatch reached grant")
	}
	f.email = f.inv.Email
	if err := accept(); err != nil || f.accepted != 1 {
		t.Fatal("retry did not reach grant")
	}
}
