package application

import (
	"context"
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/authz"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
)

// CounterStaff returns the caller's staff ID when they hold finance.handover.count
// in the current writable unit, so reads apply the blind-count rule to them.
func CounterStaff(ctx context.Context, checker access.Service, roles AccountRoles) (value.ID, error) {
	scope, ok := tenancy.From(ctx)
	if checker == nil || roles == nil || !ok || !scope.Write {
		return value.ID{}, nil
	}
	err := checker.Can(ctx, "finance.handover.count", access.Target{})
	var staff value.ID
	if err == nil {
		staff, err = roles.CurrentStaff(ctx)
	}
	if errors.Is(err, access.ErrForbidden) || errors.Is(err, authz.ErrForbidden) {
		return value.ID{}, nil
	}
	return staff, err
}
