package application

import (
	"context"
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// ErrUnavailable means a module this one depends on has no implementation yet.
// Every port below fails closed with it, so nothing is created, granted or sent
// until the real provider replaces the port.
var ErrUnavailable = errors.New("auth: dependency not wired")

// UnitNames reads the display name of a unit for the invitation preview.
type UnitNames interface {
	UnitName(context.Context, value.ID) (string, error)
}

// UnwiredPermissions stands in for people (staff lookup) and access (grant
// rights) until their services are provided.
type UnwiredPermissions struct{}

// CheckStaff always fails closed.
func (UnwiredPermissions) CheckStaff(context.Context, value.ID, value.Date) error {
	return ErrUnavailable
}

// CanGrant always fails closed.
func (UnwiredPermissions) CanGrant(context.Context, []string) error { return ErrUnavailable }

// UnwiredUnits stands in for org.Service.Unit.
type UnwiredUnits struct{}

// UnitName always fails closed.
func (UnwiredUnits) UnitName(context.Context, value.ID) (string, error) { return "", ErrUnavailable }

// UnwiredIdentity stands in for the Clerk adapter when none is provided.
type UnwiredIdentity struct{}

func (UnwiredIdentity) CreateInvitation(context.Context, string, string, int) (ClerkInvitation, error) {
	return ClerkInvitation{}, ErrIdentityUnavailable
}
func (UnwiredIdentity) RevokeInvitation(context.Context, string) error { return ErrIdentityUnavailable }
func (UnwiredIdentity) PrimaryVerifiedEmail(context.Context, string) (string, error) {
	return "", ErrIdentityUnavailable
}
func (UnwiredIdentity) BanUser(context.Context, string) error        { return ErrIdentityUnavailable }
func (UnwiredIdentity) UnbanUser(context.Context, string) error      { return ErrIdentityUnavailable }
func (UnwiredIdentity) RevokeSessions(context.Context, string) error { return ErrIdentityUnavailable }
func (UnwiredIdentity) DisableMFA(context.Context, string) error     { return ErrIdentityUnavailable }
func (UnwiredIdentity) HasSecondFactor(context.Context, string) (bool, error) {
	return false, ErrIdentityUnavailable
}
