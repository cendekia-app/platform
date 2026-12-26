package application

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/domain"
)

// GuardianStore keeps guardian invitations and links. Accept decides everything again under the invitation's lock.
type GuardianStore interface {
	Invite(ctx context.Context, key string, inv domain.GuardianInvitation, email string, issue func() (ClerkInvitation, error)) (domain.GuardianInvitation, bool, error)
	ByToken(ctx context.Context, digest [32]byte) (domain.GuardianInvitation, error)
	Accept(ctx context.Context, digest [32]byte, foundation value.ID, user string) (Account, bool, error)
	Status(ctx context.Context, guardian value.ID) (*domain.GuardianLink, *domain.GuardianInvitation, error)
	RevokeInvitation(ctx context.Context, id value.ID) (domain.GuardianInvitation, error)
	RevokeLink(ctx context.Context, id value.ID) (domain.GuardianLink, error)
}

// GuardianRecords is what auth asks about the guardian in a unit scope.
type GuardianRecords interface {
	// GuardianPIN reports whether the guardian exists in the unit (ErrMissing otherwise) and has a PIN.
	GuardianPIN(ctx context.Context, guardian value.ID) (set bool, err error)
	// CheckPIN verifies the desk PIN and counts a wrong one.
	CheckPIN(ctx context.Context, guardian value.ID, pin string) error
	// VisibleChildren names the children the guardian could see.
	VisibleChildren(ctx context.Context, guardian value.ID) ([]VisibleChild, error)
	Foundation(ctx context.Context, unit value.ID) (value.ID, error)
}

// VisibleChild is a child a guardian may see once linked.
type VisibleChild struct {
	ID   value.ID
	Name string
}

// GuardianAccess lets a school link a guardian to a sign-in (spec 0036).
type GuardianAccess struct {
	Store     GuardianStore
	Records   GuardianRecords
	Identity  IdentityProvider
	Units     UnitNames
	Clock     value.Clock
	WebOrigin string
}

// GuardianStatus is everything an operator needs to give or end one guardian's access.
type GuardianStatus struct {
	PINSet     bool
	Children   []VisibleChild
	Link       *domain.GuardianLink
	Invitation *domain.GuardianInvitation
}

// Status reads one guardian's access in the scoped unit.
func (g GuardianAccess) Status(ctx context.Context, guardian value.ID) (GuardianStatus, error) {
	var out GuardianStatus
	var err error
	if out.PINSet, err = g.Records.GuardianPIN(ctx, guardian); err != nil {
		return out, err
	}
	if out.Children, err = g.Records.VisibleChildren(ctx, guardian); err != nil {
		return out, err
	}
	out.Link, out.Invitation, err = g.Store.Status(ctx, guardian)
	if out.Invitation != nil {
		out.Invitation.Status = out.Invitation.State(g.Clock.Now())
	}
	return out, err
}

// Invite emails the guardian a single-use link and replaces an earlier open one.
func (g GuardianAccess) Invite(ctx context.Context, key string, guardian value.ID, email string) (domain.GuardianInvitation, bool, error) {
	scope, ok := tenancy.From(ctx)
	actor, err := value.ParseID(scope.Subject)
	if !ok || !scope.Write || err != nil || scope.Unit == (value.ID{}) || scope.SupportGrantID != (value.ID{}) {
		return domain.GuardianInvitation{}, false, tenancy.ErrForbidden
	}
	set, err := g.Records.GuardianPIN(ctx, guardian)
	if err != nil {
		return domain.GuardianInvitation{}, false, err
	}
	if !set {
		return domain.GuardianInvitation{}, false, domain.ErrGuardianPINMissing
	}
	if err := g.seesSomeone(ctx, guardian); err != nil {
		return domain.GuardianInvitation{}, false, err
	}
	email = strings.ToLower(strings.TrimSpace(email))
	inv, token := domain.NewGuardianInvitation(g.Clock.Now(), scope.Unit, guardian, actor, email)
	link := strings.TrimRight(g.WebOrigin, "/") + "/undangan-wali#token=" + url.QueryEscape(token)
	return g.Store.Invite(ctx, key, inv, email, func() (ClerkInvitation, error) {
		ticket, err := g.Identity.CreateInvitation(ctx, email, link, 7)
		if errors.Is(err, ErrEmailExists) {
			return ClerkInvitation{URL: link}, nil
		}
		if err != nil {
			return ClerkInvitation{}, ErrIdentityUnavailable
		}
		return ticket, nil
	})
}

func (g GuardianAccess) seesSomeone(ctx context.Context, guardian value.ID) error {
	children, err := g.Records.VisibleChildren(ctx, guardian)
	if err != nil {
		return err
	}
	if len(children) == 0 {
		return domain.ErrNoVisibleChild
	}
	return nil
}

func (g GuardianAccess) byToken(ctx context.Context, token string) (domain.GuardianInvitation, error) {
	digest, err := domain.TokenHash(token)
	if err != nil {
		return domain.GuardianInvitation{}, err
	}
	return g.Store.ByToken(ctx, digest)
}

// GuardianPreview is what the holder of the link may see: the school, never the guardian or a child.
type GuardianPreview struct {
	Invitation domain.GuardianInvitation
	UnitName   string
}

// Preview shows what an invitation link offers.
func (g GuardianAccess) Preview(ctx context.Context, token string) (GuardianPreview, error) {
	inv, err := g.byToken(ctx, token)
	if err != nil {
		return GuardianPreview{}, err
	}
	name, err := g.Units.UnitName(ctx, inv.UnitID)
	if err != nil {
		return GuardianPreview{}, fmt.Errorf("name invitation unit: %w", err)
	}
	inv.Status = inv.State(g.Clock.Now())
	return GuardianPreview{Invitation: inv, UnitName: name}, nil
}

// Accept links the signed-in identity to the guardian.
func (g GuardianAccess) Accept(ctx context.Context, token, pin, user string) (Account, value.ID, bool, error) {
	fail := func(err error) (Account, value.ID, bool, error) { return Account{}, value.ID{}, false, err }
	if user == "" {
		return fail(tenancy.ErrForbidden)
	}
	inv, err := g.byToken(ctx, token)
	if err != nil {
		return fail(err)
	}
	foundation, err := g.Records.Foundation(ctx, inv.UnitID)
	if err != nil {
		return fail(err)
	}
	if inv.Status != "accepted" { // the same account may repeat an acceptance whose answer it lost
		if err := g.checkHolder(ctx, inv, foundation, pin, user); err != nil {
			return fail(err)
		}
	}
	a, replay, err := g.Store.Accept(ctx, inv.TokenHash, foundation, user)
	return a, inv.UnitID, replay, err
}

// checkHolder decides whether user is the guardian the open invitation is for. The address comes before the PIN, so
// nobody else can use up the guardian's PIN attempts with a found link.
func (g GuardianAccess) checkHolder(ctx context.Context, inv domain.GuardianInvitation, foundation value.ID, pin, user string) error {
	if err := inv.Open(g.Clock.Now()); err != nil {
		return err
	}
	email, err := g.Identity.PrimaryVerifiedEmail(ctx, user)
	if err != nil && !errors.Is(err, ErrEmailUnverified) {
		return ErrIdentityUnavailable
	}
	if err != nil || !inv.SentTo(email) {
		return domain.ErrEmailMismatch
	}
	scoped := tenancy.With(ctx, tenancy.Scope{Subject: inv.ID.String(), Unit: inv.UnitID, Foundation: foundation, Write: true})
	if err := g.seesSomeone(scoped, inv.GuardianID); err != nil {
		return err
	}
	return g.Records.CheckPIN(scoped, inv.GuardianID, pin)
}
