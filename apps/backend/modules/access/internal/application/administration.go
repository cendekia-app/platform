package application

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/domain"
)

type Account struct {
	Staff      *value.ID
	Foundation value.ID
	Status     string
	Kind       string
}
type BoardDirectory interface {
	BoardUnits(context.Context, value.ID) ([]value.ID, error)
}

type Failure string

func (f Failure) Error() string { return string(f) }

var ErrInvalidInvitation = errors.New("invitation-no-longer-valid")

var ErrNoSession = errors.New("missing authenticated account")

const (
	Missing         Failure = "not-found"
	Denied          Failure = "forbidden"
	InvalidRole     Failure = "role-not-grantable"
	SamePerson      Failure = "same-person-refused"
	LastOperator    Failure = "last-operator"
	WrongFoundation Failure = "account-in-other-foundation"
	Exists          Failure = "membership-exists"
	Revoked         Failure = "membership-revoked"
	Stale           Failure = "version-conflict"
	Overlap         Failure = "support-grant-active"
	Ended           Failure = "support-grant-ended"
	Staffed         Failure = "unit-has-staff"
	RetryConflict   Failure = "idempotency-conflict"
	InvalidReason   Failure = "invalid-reason"
)

type Change struct {
	Account value.ID
	Roles   []string
	Version int32
	Revoke  bool
	Key     string
}

type Grant struct {
	Kind, Access, Reason, Key string
	Duration                  time.Duration
}

// AllowRoles checks both the removed and added roles. A caller cannot
// demote a principal by replacing the entire set with a lesser role.
func AllowRoles(actor, roles []string) error {
	for _, key := range roles {
		role, ok := domain.ParseRole(key)
		if !ok || !slices.ContainsFunc(role.GrantableBy(), func(r domain.Role) bool { return slices.Contains(actor, string(r)) }) {
			return InvalidRole
		}
	}
	return nil
}

type Administration interface {
	Membership(context.Context, string, value.ID) (Access, error)
	List(context.Context, string, string, value.ID) ([]domain.Membership, error)
	Change(context.Context, Change) (domain.Membership, bool, error)
	Grants(context.Context) ([]domain.SupportGrant, error)
	Onboarding(context.Context, value.ID) (domain.Onboarding, error)
	CreateGrant(context.Context, value.ID, Grant) (domain.SupportGrant, bool, error)
	RevokeGrant(context.Context, value.ID) (domain.SupportGrant, error)
	Board(context.Context, value.ID) ([]domain.BoardMember, error)
	RevokeBoard(context.Context, value.ID, value.ID) (domain.BoardMember, error)
}
