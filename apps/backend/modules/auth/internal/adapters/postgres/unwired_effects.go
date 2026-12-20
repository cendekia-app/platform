package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/domain"
)

// UnwiredEffects fails closed for the notify, access, org and account lookups
// the invitation transactions join, until those services are provided. Each
// call fails before the transaction writes anything that outlives it.
type UnwiredEffects struct{}

// Enqueue stands in for notify.Service.Enqueue.
func (UnwiredEffects) Enqueue(context.Context, pgx.Tx, domain.Invitation, string) error {
	return application.ErrUnavailable
}

// GrantFromInvitation stands in for access.Service.GrantFromInvitation.
func (UnwiredEffects) GrantFromInvitation(context.Context, pgx.Tx, value.ID, value.ID, value.ID, []string) error {
	return application.ErrUnavailable
}

// Foundation stands in for the org unit to foundation lookup.
func (UnwiredEffects) Foundation(context.Context, value.ID) (value.ID, error) {
	return value.ID{}, application.ErrUnavailable
}

// HasAccount stands in for the staff-to-account lookup across accounts.
func (UnwiredEffects) HasAccount(context.Context, value.ID) (bool, error) {
	return false, application.ErrUnavailable
}

var _ InvitationEffects = UnwiredEffects{}
