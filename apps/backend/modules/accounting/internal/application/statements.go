package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/accounting/internal/domain"
)

// Statements are those of a period, and of the same period a year earlier when the books were open.
type Statements struct {
	Now    d.Statement
	Before *d.Statement
}

// movements puts what the school recorded beside what finance posted.
func (s *Service) movements(ctx context.Context, tx Journal, c d.Chart, from, to value.Date) ([]d.Movement, error) {
	out, err := tx.Movements(ctx, from, to)
	if err != nil {
		return nil, err
	}
	sums, err := s.Finance.Sums(ctx, from, to)
	if err != nil {
		return nil, err
	}
	for _, sum := range sums {
		a, ok := c.Holder(sum.Kind)
		if !ok {
			return nil, d.ErrUnavailable
		}
		out = append(out, d.Movement{Day: sum.Day, Account: a.ID, Fund: c.General(), Amount: sum.Amount, MovesCash: sum.MovesCash})
	}
	return out, nil
}

// Statements works out the four statements of a period inside one year of the books.
func (s *Service) Statements(ctx context.Context, from, to value.Date) (Statements, error) {
	var out Statements
	err := s.read(ctx, func(tx Budgets, b d.Book, c d.Chart) error {
		start, end, err := b.Period(from, to)
		if err != nil {
			return err
		}
		pastFrom, pastTo, past := b.YearBefore(from, to)
		first := b.YearStart(start)
		if past {
			first = b.YearStart(pastFrom)
		}
		moves, err := s.movements(ctx, tx, c, first, end)
		if err != nil {
			return err
		}
		out.Now = d.Prepare(c, moves, b.YearStart(start), start, end)
		if past {
			before := d.Prepare(c, moves, b.YearStart(pastFrom), pastFrom, pastTo)
			out.Before = &before
		}
		return nil
	})
	return out, err
}

// BudgetView is a plan beside what was recorded so far.
type BudgetView struct {
	d.Budget
	From, To value.Date
	Actual   map[value.ID]value.Rupiah
}

// Budget compares the plan of a year with its entries.
func (s *Service) Budget(ctx context.Context, year int32) (BudgetView, error) {
	var out BudgetView
	err := s.read(ctx, func(tx Budgets, b d.Book, c d.Chart) (err error) {
		if out.Budget, err = tx.Budget(ctx, year); err != nil {
			return err
		}
		out.From, out.To = b.Year(int(year))
		out.Actual = map[value.ID]value.Rupiah{}
		start, end, err := b.Period(out.From, out.To)
		if err != nil {
			return err
		}
		moves, err := s.movements(ctx, tx, c, start, end)
		if err != nil {
			return err
		}
		done := d.Prepare(c, moves, start, start, end)
		for _, a := range c.Accounts {
			if spent := done.Actual(a.ID); a.Line.Kind().Planned() && spent != 0 {
				out.Actual[a.ID] = spent
			}
		}
		return nil
	})
	return out, err
}

// plan moves the budget of a year one step, and shows it again beside the entries.
func (s *Service) plan(ctx context.Context, year, version int32, action string, step func(*d.Budget, d.Chart) error) (BudgetView, error) {
	me, err := s.School.Caller(ctx)
	if err != nil {
		return BudgetView{}, err
	}
	err = s.Store.Budgets(ctx, true, func(tx Budgets) error {
		b, err := tx.Book(ctx, Recording)
		if err != nil {
			return err
		}
		if _, to := b.Year(int(year)); to.Before(b.Since) {
			return d.ErrPeriod
		}
		c, err := tx.Chart(ctx)
		if err != nil {
			return err
		}
		plan, err := tx.Budget(ctx, year)
		if err != nil {
			return err
		}
		if err := atVersion(plan.Version, version); err != nil {
			return err
		}
		if err := step(&plan, c); err != nil {
			return err
		}
		if err := tx.SaveBudget(ctx, plan); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: action, Target: "accounting.budget", ID: me.Account, Fields: map[string]any{"year": year}})
	})
	if err != nil {
		return BudgetView{}, err
	}
	return s.Budget(ctx, year)
}

// SaveBudget replaces the amounts of a draft.
func (s *Service) SaveBudget(ctx context.Context, year, version int32, lines []d.BudgetLine) (BudgetView, error) {
	return s.plan(ctx, year, version, "accounting.budget.update", func(b *d.Budget, c d.Chart) error { return b.Plan(c, lines) })
}

// ApproveBudget fixes the plan.
func (s *Service) ApproveBudget(ctx context.Context, year, version int32) (BudgetView, error) {
	return s.plan(ctx, year, version, "accounting.budget.approve", func(b *d.Budget, _ d.Chart) error { return b.Approve() })
}

// ReopenBudget lets the treasurer change an approved plan.
func (s *Service) ReopenBudget(ctx context.Context, year, version int32) (BudgetView, error) {
	return s.plan(ctx, year, version, "accounting.budget.reopen", func(b *d.Budget, _ d.Chart) error { return b.Reopen() })
}
