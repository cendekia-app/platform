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

// InvitationStore owns the transactions. Create reserves the staff record
// before issuing a ticket and enqueues its link before committing. Accept
// locks the invitation and rechecks status and expiry inside the transaction.
type InvitationStore interface {
	Create(ctx context.Context, key string, inv domain.Invitation, issue func() (ClerkInvitation, error)) (domain.Invitation, bool, error)
	ByToken(ctx context.Context, digest [32]byte) (domain.Invitation, error)
	Accept(ctx context.Context, key string, digest [32]byte, user, verifiedEmail string) (Account, value.ID, bool, error)
}

// InvitePermissions checks the staff assignment and the caller's grant rights.
type InvitePermissions interface {
	CheckStaff(context.Context, value.ID, value.Date) error
	CanGrant(context.Context, []string) error
}

// StaffNames looks up a signed-in staff member's display name for getMyAccount.
type StaffNames interface {
	PersonName(ctx context.Context, account, staff, foundation value.ID, on value.Date) string
}

// StaffInvitations coordinates provider calls with the invitation store.
type StaffInvitations struct {
	Lifecycle   Lifecycle
	Store       InvitationStore
	Permissions InvitePermissions
	Identity    IdentityProvider
	Units       UnitNames
	Names       StaffNames
	Clock       value.Clock
	WebOrigin   string
}

// PersonName returns the caller's staff display name, or empty when unavailable.
func (s *StaffInvitations) PersonName(ctx context.Context, account, staff, foundation value.ID) string {
	if s == nil || s.Names == nil || s.Clock == nil {
		return ""
	}
	return s.Names.PersonName(ctx, account, staff, foundation, value.Today(s.Clock))
}

// Create issues a private redirect only after checking local permission.
func (s StaffInvitations) Create(ctx context.Context, key string, staff value.ID, email string, roles []string) (domain.Invitation, bool, error) {
	scope, ok := tenancy.From(ctx)
	actor, err := value.ParseID(scope.Subject)
	if !ok || !scope.Write || err != nil || scope.Unit == (value.ID{}) {
		return domain.Invitation{}, false, tenancy.ErrForbidden
	}
	if err := s.Permissions.CanGrant(ctx, roles); err != nil {
		return domain.Invitation{}, false, fmt.Errorf("grant invitation roles: %w", err)
	}
	if err := s.Permissions.CheckStaff(ctx, staff, value.Today(s.Clock)); err != nil {
		return domain.Invitation{}, false, fmt.Errorf("check invited staff: %w", err)
	}
	inv, token := domain.NewInvitation(s.Clock.Now(), scope.Unit, staff, actor, strings.TrimSpace(email), roles)
	link := InvitationLink(s.WebOrigin, token)
	var issued string
	result, replay, err := s.Store.Create(ctx, key, inv, func() (ClerkInvitation, error) {
		ticket, err := s.Identity.CreateInvitation(ctx, inv.Email, link, 7)
		if errors.Is(err, ErrEmailExists) {
			return ClerkInvitation{URL: link}, nil
		}
		if err != nil {
			return ClerkInvitation{}, ErrIdentityUnavailable
		}
		issued = ticket.ID
		return ticket, nil
	})
	if err != nil {
		if issued != "" {
			if e := s.Identity.RevokeInvitation(context.WithoutCancel(ctx), issued); e != nil {
				return domain.Invitation{}, false, errors.Join(err, ErrIdentityUnavailable)
			}
		}
		return domain.Invitation{}, false, fmt.Errorf("create invitation: %w", err)
	}
	return result, replay, nil
}

// Inspect never sends the original token to the store.
func (s StaffInvitations) Inspect(ctx context.Context, token string) (domain.Invitation, error) {
	digest, err := domain.TokenHash(token)
	if err != nil {
		return domain.Invitation{}, err
	}
	i, err := s.Store.ByToken(ctx, digest)
	if err != nil {
		return domain.Invitation{}, fmt.Errorf("inspect invitation: %w", err)
	}
	if i.Status == "pending" && !s.Clock.Now().Before(i.ExpiresAt) {
		i.Status = "expired"
	}
	return i, nil
}

// Preview is what the holder of an invitation link may see: the unit name and
// the invitation's public fields, never the staff record or the full email.
type Preview struct {
	Invitation domain.Invitation
	UnitName   string
}

// Preview inspects the invitation and names its unit.
func (s StaffInvitations) Preview(ctx context.Context, token string) (Preview, error) {
	inv, err := s.Inspect(ctx, token)
	if err != nil {
		return Preview{}, err
	}
	name, err := s.Units.UnitName(ctx, inv.UnitID)
	if err != nil {
		return Preview{}, fmt.Errorf("name invitation unit: %w", err)
	}
	return Preview{Invitation: inv, UnitName: name}, nil
}

// Accept uses the verified session identity only. The store resolves its
// account again under lock, including for concurrent acceptance retries.
func (s StaffInvitations) Accept(ctx context.Context, key, token, user string) (Account, value.ID, bool, error) {
	if user == "" {
		return Account{}, value.ID{}, false, tenancy.ErrForbidden
	}
	inv, err := s.Inspect(ctx, token)
	if err != nil {
		return Account{}, value.ID{}, false, err
	}
	var email string
	switch inv.Status {
	case "pending":
		email, err = s.Identity.PrimaryVerifiedEmail(ctx, user)
		if errors.Is(err, ErrEmailUnverified) {
			return Account{}, value.ID{}, false, domain.ErrEmailMismatch
		}
		if err != nil {
			return Account{}, value.ID{}, false, ErrIdentityUnavailable
		}
		if _, err := inv.CheckAcceptance(s.Clock.Now(), nil, email); err != nil {
			return Account{}, value.ID{}, false, err
		}
	case "accepted":
	// The original account may retry without depending on Clerk availability.
	case "expired":
		return Account{}, value.ID{}, false, domain.ErrInvitationExpired
	case "revoked":
		return Account{}, value.ID{}, false, domain.ErrInvitationRevoked
	default:
		return Account{}, value.ID{}, false, domain.ErrInvitationNotFound
	}
	return s.Store.Accept(ctx, key, inv.TokenHash, user, email)
}

// InvitationLink keeps the invitation token out of HTTP requests and referrer URLs.
func InvitationLink(origin, token string) string {
	return strings.TrimRight(origin, "/") + "/undangan#token=" + url.QueryEscape(token)
}
