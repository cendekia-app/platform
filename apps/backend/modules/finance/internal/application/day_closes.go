package application

import (
	"context"
	"errors"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

// DayCloseCommand is one create, recount or lock request.
type DayCloseCommand struct {
	Action, Key, Note string
	ID                value.ID
	Date              value.Date
	Version           int32
	Counts            []domain.DenominationCount
	Counted           value.Rupiah
	// Streams stays out of the request hash of a unit without fee cash.
	Streams []domain.StreamCount `json:",omitempty"`
}

// DayCloseFilter selects day closes, newest business date first.
type DayCloseFilter struct {
	ID       value.ID
	From, To value.Date
	Before   value.Date
	Status   string
	Limit    int32
	// Actor is the reader; List fills it.
	Actor domain.CashActor
}

// DayCloseStore keeps day closes and their journals in one transaction.
type DayCloseStore interface {
	ChangeDayClose(context.Context, domain.CashActor, DayCloseCommand) (domain.DayClose, bool, error)
	DayCloses(context.Context, DayCloseFilter) ([]domain.DayClose, error)
	BusinessDay(context.Context) (domain.BusinessDay, error)
}

// Denominations reads the unit's finance.cash_denominations setting.
type Denominations interface {
	Denominations(ctx context.Context, on value.Date) ([]domain.Denomination, error)
}

// DayCloses is the treasurer's daily count (spec 0012, FR-019 to FR-024).
type DayCloses struct {
	Audit         audit.Service
	Roles         AccountRoles
	Store         DayCloseStore
	Denominations Denominations
	Clock         value.Clock
}

func (s DayCloses) caller(ctx context.Context, write bool) (domain.CashActor, error) {
	a, err := CashCaller(ctx, s.Roles, write)
	if err != nil {
		return a, err
	}
	if write && !a.Treasurer {
		return a, domain.ErrForbidden
	}
	if !write && !a.Treasurer && !a.Principal && !a.Board {
		return a, domain.ErrForbidden
	}
	return a, nil
}

// Change creates, recounts or locks a day close; only a treasurer may.
func (s DayCloses) Change(ctx context.Context, c DayCloseCommand) (domain.DayClose, bool, error) {
	a, err := s.caller(ctx, true)
	if err != nil {
		return domain.DayClose{}, false, err
	}
	if c.Action != "lock" {
		if s.Denominations == nil {
			return domain.DayClose{}, false, domain.ErrUnavailable
		}
		on := c.Date
		if on.IsZero() {
			on = value.Today(s.Clock)
		}
		allowed, err := s.Denominations.Denominations(ctx, on)
		if errors.Is(err, domain.ErrUnavailable) {
			return domain.DayClose{}, false, err
		}
		if err != nil {
			return domain.DayClose{}, false, err
		}
		if c.Counted, err = domain.CountedTotal(c.Counts, allowed); err != nil {
			return domain.DayClose{}, false, err
		}
	}
	row, replay, err := s.Store.ChangeDayClose(ctx, a, c)
	row.Blind = c.Action == "create" && row.Status == "counted"
	return row, replay, err
}

// List returns day closes the caller may read.
func (s DayCloses) List(ctx context.Context, q DayCloseFilter) ([]domain.DayClose, error) {
	a, err := s.caller(ctx, false)
	if err != nil {
		return nil, err
	}
	q.Actor = a
	rows, err := s.Store.DayCloses(ctx, q)
	for i, d := range rows {
		rows[i].Blind = d.Status == "counted" && a.Treasurer && !slices.Contains(d.Recounters, a.Staff)
	}
	return rows, err
}

// Day returns today's posting position for any savings screen.
func (s DayCloses) Day(ctx context.Context) (domain.BusinessDay, error) {
	if s.Roles == nil {
		return domain.BusinessDay{}, domain.ErrUnavailable
	}
	if _, err := CashCaller(ctx, s.Roles, false); err != nil {
		return domain.BusinessDay{}, err
	}
	return s.Store.BusinessDay(ctx)
}
