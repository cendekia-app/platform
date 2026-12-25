package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

type CustodyFilter struct {
	ID, After    value.ID
	Kind, Status string
	Limit        int32
}

type CustodyStore interface {
	Accounts(context.Context, domain.CashActor, CustodyFilter) ([]domain.CustodyAccount, error)
	CreateBank(context.Context, domain.CashActor, domain.BankCommand) (domain.CustodyAccount, bool, error)
	Transfer(context.Context, domain.CashActor, domain.TransferCommand) (domain.CashTransfer, bool, error)
	Transfers(context.Context, domain.CashActor, CashFilter) ([]domain.CashTransfer, error)
}

type Custody struct {
	People people.Service
	Roles  AccountRoles
	Store  CustodyStore
}

func (s Custody) Accounts(ctx context.Context, q CustodyFilter) ([]domain.CustodyAccount, error) {
	a, err := CashCaller(ctx, s.Roles, false)
	if err != nil {
		return nil, err
	}
	if !a.Treasurer && !a.Principal && !a.Collector && !a.Board {
		return nil, domain.ErrForbidden
	}
	rows, err := s.Store.Accounts(ctx, a, q)
	if err != nil {
		return nil, err
	}
	names := holderNames{people: s.People}
	for i := range rows {
		rows[i].HolderName = names.of(ctx, rows[i].Holder)
		rows[i].CanPayWithdrawal = rows[i].PayableForWithdrawal(a)
	}
	return rows, nil
}
func (s Custody) CreateBank(ctx context.Context, c domain.BankCommand) (domain.CustodyAccount, bool, error) {
	a, err := CashCaller(ctx, s.Roles, true)
	if err != nil {
		return domain.CustodyAccount{}, false, err
	}
	if !a.Principal {
		return domain.CustodyAccount{}, false, domain.ErrForbidden
	}
	if !c.Valid() {
		return domain.CustodyAccount{}, false, domain.ErrCashInvalid
	}
	return s.Store.CreateBank(ctx, a, c)
}
func (s Custody) Transfer(ctx context.Context, c domain.TransferCommand) (domain.CashTransfer, bool, error) {
	a, err := CashCaller(ctx, s.Roles, true)
	if err != nil {
		return domain.CashTransfer{}, false, err
	}
	if !a.Treasurer {
		return domain.CashTransfer{}, false, domain.ErrForbidden
	}
	return s.Store.Transfer(ctx, a, c)
}
func (s Custody) Transfers(ctx context.Context, q CashFilter) ([]domain.CashTransfer, error) {
	a, err := CashCaller(ctx, s.Roles, false)
	if err != nil {
		return nil, err
	}
	if !a.Treasurer && !a.Principal && !a.Board {
		return nil, domain.ErrForbidden
	}
	return s.Store.Transfers(ctx, a, q)
}
