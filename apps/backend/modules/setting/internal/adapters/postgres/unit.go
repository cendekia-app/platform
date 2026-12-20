package postgres

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// tenancyUnit is the unit of the request's scope, the one the row-level security policies use.
func tenancyUnit(ctx context.Context) (value.ID, bool) {
	s, ok := tenancy.From(ctx)
	if !ok || s.Unit == (value.ID{}) {
		return value.ID{}, false
	}
	return s.Unit, true
}
