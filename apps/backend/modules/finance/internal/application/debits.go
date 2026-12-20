package application

import (
	"context"
	"errors"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

type DebitStore interface {
	Purpose(context.Context, domain.CashActor, domain.PurposeChange) (domain.DeductionPurpose, bool, error)
	Purposes(context.Context, domain.CashActor, []string, int32, string) (domain.DeductionPurposePage, error)
}
type Debits struct {
	Store DebitStore
	Roles access.Service
	Clock value.Clock
}

func (d Debits) Caller(ctx context.Context, permission string, write bool) (domain.CashActor, error) {
	if d.Store == nil || d.Roles == nil {
		return domain.CashActor{}, domain.ErrUnavailable
	}
	a, err := CashCaller(ctx, d.Roles, write)
	if err != nil {
		return a, err
	}
	err = d.Roles.Can(ctx, "finance."+permission, access.Target{HolderStaff: &a.Staff})
	if errors.Is(err, access.ErrForbidden) || errors.Is(err, access.ErrNotFound) {
		return a, domain.ErrForbidden
	}
	return a, err
}
