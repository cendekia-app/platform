package application

import (
	"context"
	"errors"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/authz"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

type CashFilter struct {
	ID, Cash, After value.ID
	From, To        value.Date
	States          []string
	Limit           int32
}

type HandoverStore interface {
	ChangeHandover(context.Context, domain.CashActor, domain.HandoverCommand) (domain.Handover, bool, error)
	Handovers(context.Context, domain.CashActor, CashFilter) ([]domain.Handover, error)
}

type Handovers struct {
	People people.Service
	Roles  AccountRoles
	Store  HandoverStore
}

func CashCaller(ctx context.Context, roles AccountRoles, write bool) (domain.CashActor, error) {
	var a domain.CashActor
	if roles == nil {
		return a, domain.ErrUnavailable
	}
	scope, ok := tenancy.From(ctx)
	if !ok || scope.Unit == (value.ID{}) || (write && !scope.Write) {
		return a, domain.ErrForbidden
	}
	// Board members read through a unit membership and have no staff record.
	if directory, ok := roles.(access.Service); ok && !scope.Write {
		filter, err := directory.Filter(ctx, "finance.custody.read", value.Date{})
		if err != nil {
			return a, err
		}
		if !filter.All {
			return a, domain.ErrForbidden
		}
		return domain.CashActor{Board: true}, nil
	}
	staff, err := roles.CurrentStaff(ctx)
	if errors.Is(err, authz.ErrForbidden) {
		return a, domain.ErrForbidden
	}
	if err != nil {
		return a, err
	}
	if staff == (value.ID{}) {
		return a, domain.ErrForbidden
	}
	return cashRoles(ctx, roles, staff)
}

func cashRoles(ctx context.Context, roles AccountRoles, staff value.ID) (domain.CashActor, error) {
	held, err := roles.CurrentRoles(ctx)
	if errors.Is(err, access.ErrForbidden) {
		return domain.CashActor{}, domain.ErrForbidden
	}
	if err != nil {
		return domain.CashActor{}, err
	}
	has := func(role string) bool { return slices.Contains(held, role) }
	return domain.CashActor{
		Staff: staff, Teller: has("teller"), Collector: has("teller") || has("homeroom_teacher"),
		Treasurer: has("treasurer"), Principal: has("principal"), Board: has("foundation_board"),
	}, nil
}

func (s Handovers) Change(ctx context.Context, c domain.HandoverCommand) (domain.Handover, domain.CashActor, bool, error) {
	a, err := CashCaller(ctx, s.Roles, true)
	if err != nil {
		return domain.Handover{}, a, false, err
	}
	if !canChange(a, c.Action) {
		return domain.Handover{}, a, false, domain.ErrForbidden
	}
	h, replay, err := s.Store.ChangeHandover(ctx, a, c)
	return h, a, replay, err
}

func (s Handovers) List(ctx context.Context, q CashFilter) ([]domain.Handover, domain.CashActor, error) {
	a, err := CashCaller(ctx, s.Roles, false)
	if err != nil {
		return nil, a, err
	}
	if !a.Treasurer && !a.Board && !a.Principal && !a.Collector {
		return nil, a, domain.ErrForbidden
	}
	rows, err := s.Store.Handovers(ctx, a, q)
	if err != nil {
		return rows, a, err
	}
	names := holderNames{people: s.People}
	for i := range rows {
		rows[i].HolderName = names.of(ctx, &rows[i].Holder)
	}
	return rows, a, nil
}

func canChange(a domain.CashActor, action string) bool {
	switch action {
	case "count", "resolve":
		return a.Treasurer || a.Principal
	case "correct":
		return a.Collector
	case "create", "cancel":
		return a.Collector || a.Treasurer
	default:
		return false
	}
}
