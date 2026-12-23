package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

type DifferenceFilter struct {
	Kind, Status  string
	Holder, After value.ID
	Limit         int32
}
type SettlementCommand struct {
	ID        value.ID
	Amount    value.Rupiah
	Key, Note string
	Version   int32
}
type DifferenceStore interface {
	Differences(context.Context, domain.CashActor, DifferenceFilter) ([]domain.CashDifference, error)
	Settle(context.Context, domain.CashActor, SettlementCommand) (domain.Settlement, bool, error)
}
type Differences struct {
	People people.Service
	Roles  AccountRoles
	Store  DifferenceStore
}

func (s Differences) List(ctx context.Context, q DifferenceFilter) ([]domain.CashDifference, error) {
	a, err := CashCaller(ctx, s.Roles, false)
	if err != nil {
		return nil, err
	}
	if !a.Treasurer && !a.Principal && !a.Board && !a.Collector {
		return nil, domain.ErrForbidden
	}
	rows, err := s.Store.Differences(ctx, a, q)
	if err != nil {
		return nil, err
	}
	names := holderNames{people: s.People}
	for i := range rows {
		rows[i].HolderName = names.of(ctx, rows[i].Holder)
	}
	return rows, nil
}
func (s Differences) Settle(ctx context.Context, c SettlementCommand) (domain.Settlement, bool, error) {
	a, err := CashCaller(ctx, s.Roles, true)
	if err != nil {
		return domain.Settlement{}, false, err
	}
	if !a.Treasurer {
		return domain.Settlement{}, false, domain.ErrForbidden
	}
	return s.Store.Settle(ctx, a, c)
}
