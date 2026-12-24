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

// PersonStore keeps the invitations and links of guardians or of students. Accept decides everything again under the
// invitation's lock.
type PersonStore interface {
	Invite(ctx context.Context, key string, inv domain.PersonInvitation, email string, issue func() (ClerkInvitation, error)) (domain.PersonInvitation, bool, error)
	ByToken(ctx context.Context, digest [32]byte) (domain.PersonInvitation, error)
	Accept(ctx context.Context, digest [32]byte, foundation value.ID, user string) (Account, bool, error)
	Status(ctx context.Context, person value.ID) (*domain.PersonLink, *domain.PersonInvitation, error)
	RevokeInvitation(ctx context.Context, id value.ID) (domain.PersonInvitation, error)
	RevokeLink(ctx context.Context, id value.ID) (domain.PersonLink, error)
}

// Admission decides who may be invited and proves who accepts. Both work in the unit scope.
type Admission interface {
	// Ready refuses a person the school may not invite now.
	Ready(ctx context.Context, person value.ID) error
	// Prove checks what only the invited person should know.
	Prove(ctx context.Context, inv domain.PersonInvitation, proof string) error
}

// PersonAccess links a guardian (0036) or a student (0038) to a sign-in: an emailed link, the address it was sent to
// and one proof.
type PersonAccess struct {
	Store       PersonStore
	Admission   Admission
	Identity    IdentityProvider
	Units       UnitNames
	Foundations interface {
		Foundation(ctx context.Context, unit value.ID) (value.ID, error)
	}
	Clock value.Clock
	// Page is the full address of the page the link opens.
	Page string
}

func (a PersonAccess) latest(ctx context.Context, person value.ID) (*domain.PersonLink, *domain.PersonInvitation, error) {
	link, inv, err := a.Store.Status(ctx, person)
	if inv != nil {
		inv.Status = inv.State(a.Clock.Now())
	}
	return link, inv, err
}

// Invite emails the person a single-use link and replaces an earlier open one.
func (a PersonAccess) Invite(ctx context.Context, key string, person value.ID, email string) (domain.PersonInvitation, bool, error) {
	scope, ok := tenancy.From(ctx)
	actor, err := value.ParseID(scope.Subject)
	if !ok || !scope.Write || err != nil || scope.Unit == (value.ID{}) || scope.SupportGrantID != (value.ID{}) {
		return domain.PersonInvitation{}, false, tenancy.ErrForbidden
	}
	if err := a.Admission.Ready(ctx, person); err != nil {
		return domain.PersonInvitation{}, false, err
	}
	email = strings.ToLower(strings.TrimSpace(email))
	inv, token := domain.NewPersonInvitation(a.Clock.Now(), scope.Unit, person, actor, email)
	link := a.Page + "#token=" + url.QueryEscape(token)
	return a.Store.Invite(ctx, key, inv, email, func() (ClerkInvitation, error) {
		ticket, err := a.Identity.CreateInvitation(ctx, email, link, 7)
		if errors.Is(err, ErrEmailExists) {
			return ClerkInvitation{URL: link}, nil
		}
		if err != nil {
			return ClerkInvitation{}, ErrIdentityUnavailable
		}
		return ticket, nil
	})
}

func (a PersonAccess) byToken(ctx context.Context, token string) (domain.PersonInvitation, error) {
	digest, err := domain.TokenHash(token)
	if err != nil {
		return domain.PersonInvitation{}, err
	}
	return a.Store.ByToken(ctx, digest)
}

// PersonPreview is what the holder of the link may see: the school, never the person or a child.
type PersonPreview struct {
	Invitation domain.PersonInvitation
	UnitName   string
}

// Preview shows what an invitation link offers.
func (a PersonAccess) Preview(ctx context.Context, token string) (PersonPreview, error) {
	inv, err := a.byToken(ctx, token)
	if err != nil {
		return PersonPreview{}, err
	}
	name, err := a.Units.UnitName(ctx, inv.UnitID)
	if err != nil {
		return PersonPreview{}, fmt.Errorf("name invitation unit: %w", err)
	}
	inv.Status = inv.State(a.Clock.Now())
	return PersonPreview{Invitation: inv, UnitName: name}, nil
}

// Accept links the signed-in identity to the invited person.
func (a PersonAccess) Accept(ctx context.Context, token, proof, user string) (Account, value.ID, bool, error) {
	fail := func(err error) (Account, value.ID, bool, error) { return Account{}, value.ID{}, false, err }
	if user == "" {
		return fail(tenancy.ErrForbidden)
	}
	inv, err := a.byToken(ctx, token)
	if err != nil {
		return fail(err)
	}
	foundation, err := a.Foundations.Foundation(ctx, inv.UnitID)
	if err != nil {
		return fail(err)
	}
	if inv.Status != "accepted" { // the same account may repeat an acceptance whose answer it lost
		if err := a.checkHolder(ctx, inv, foundation, proof, user); err != nil {
			return fail(err)
		}
	}
	account, replay, err := a.Store.Accept(ctx, inv.TokenHash, foundation, user)
	return account, inv.UnitID, replay, err
}

// checkHolder decides whether user is the person the open invitation is for. The address comes before the proof, so
// nobody else can use up the person's attempts with a found link.
func (a PersonAccess) checkHolder(ctx context.Context, inv domain.PersonInvitation, foundation value.ID, proof, user string) error {
	if err := inv.Open(a.Clock.Now()); err != nil {
		return err
	}
	email, err := a.Identity.PrimaryVerifiedEmail(ctx, user)
	if err != nil && !errors.Is(err, ErrEmailUnverified) {
		return ErrIdentityUnavailable
	}
	if err != nil || !inv.SentTo(email) {
		return domain.ErrEmailMismatch
	}
	scoped := tenancy.With(ctx, tenancy.Scope{Subject: inv.ID.String(), Unit: inv.UnitID, Foundation: foundation, Write: true})
	if err := a.Admission.Ready(scoped, inv.PersonID); err != nil {
		return err
	}
	return a.Admission.Prove(scoped, inv, proof)
}
