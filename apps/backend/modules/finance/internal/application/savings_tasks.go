package application

import (
	"context"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

type SavingsTask struct {
	Kind           string
	Target, Holder *value.ID
	On             value.Date
	Amount         *value.Rupiah
	Since          time.Time
}

type TaskFilter struct {
	Limit      int32
	After      time.Time
	ID         value.ID
	Treasurers []value.ID
}

type TaskStore interface {
	Tasks(context.Context, domain.CashActor, TaskFilter) ([]SavingsTask, error)
}

type SavingsTasks struct {
	Roles AccountRoles
	Store TaskStore
}

func (s SavingsTasks) List(ctx context.Context, q TaskFilter) ([]SavingsTask, error) {
	a, err := CashCaller(ctx, s.Roles, false)
	if err != nil {
		return nil, err
	}
	if !a.Treasurer && !a.Principal {
		return nil, domain.ErrForbidden
	}
	if !a.Treasurer {
		q.Treasurers, err = s.Roles.MembersWithRole(ctx, "treasurer")
		if err != nil {
			return nil, err
		}
	}
	return s.Store.Tasks(ctx, a, q)
}
