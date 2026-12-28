package application

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/accounting/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

// UnitBooks are the statement of one unit, or none when it kept no books in the period.
type UnitBooks struct {
	Unit
	ClosedThrough *value.Date
	Statement     *d.Statement
}

// Group is a foundation: every unit and the total without what they paid each other.
type Group struct {
	Total     d.Statement
	Unmatched value.Rupiah
	Units     []UnitBooks
}

// Foundation adds up the statements of every unit the caller may read. The period may cross the book years of a unit, because units
// of one foundation need not start their year in the same month.
func (s *Service) Foundation(ctx context.Context, from, to value.Date) (Group, error) {
	out := Group{Units: []UnitBooks{}}
	if from.After(to) || to.After(from.AddDays(366)) {
		return out, d.ErrPeriod
	}
	names, err := s.Units.OfFoundation(ctx)
	if err != nil {
		return out, err
	}
	var parts []d.Statement
	err = tenancy.EachUnit(ctx, func(ctx context.Context, id value.ID) error {
		if err := s.School.Joined(ctx); err != nil {
			if errors.Is(err, roster.ErrOff) {
				return nil
			}
			return err
		}
		unit := UnitBooks{Unit: names[id]}
		err := s.unitBooks(ctx, &unit, from, to)
		if errors.Is(err, roster.ErrOff) || errors.Is(err, d.ErrBooksMissing) || errors.Is(err, d.ErrPeriod) {
			err = nil
		}
		if unit.Statement != nil {
			parts = append(parts, *unit.Statement)
		}
		out.Units = append(out.Units, unit)
		return err
	})
	if err != nil {
		return out, err
	}
	slices.SortFunc(out.Units, func(a, b UnitBooks) int { return strings.Compare(a.Name, b.Name) })
	out.Total, out.Unmatched = d.Together(parts)
	out.Total.From, out.Total.To = from, to
	return out, nil
}

func (s *Service) unitBooks(ctx context.Context, unit *UnitBooks, from, to value.Date) error {
	return s.read(ctx, func(tx Budgets, b d.Book, c d.Chart) error {
		unit.ClosedThrough = b.ClosedThrough
		if to.Before(b.Since) {
			return d.ErrPeriod
		}
		if from.Before(b.Since) {
			from = b.Since
		}
		moves, err := s.movements(ctx, tx, c, from, to)
		if err != nil {
			return err
		}
		unit.Statement = new(d.Prepare(c, moves, from, from, to))
		return nil
	})
}
