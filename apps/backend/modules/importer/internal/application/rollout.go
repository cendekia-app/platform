package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

const ReportsFlag = "importer.reports"

type Rollout func(context.Context, value.ID) bool

func (r Rollout) Enabled(ctx context.Context) bool {
	scope, ok := tenancy.From(ctx)
	return ok && scope.Unit != (value.ID{}) && r != nil && r(ctx, scope.Unit)
}
