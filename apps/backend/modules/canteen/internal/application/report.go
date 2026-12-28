package application

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/canteen/internal/domain"
)

type (
	// Report is a month with the names of the stalls.
	Report struct {
		Month
		Rows []StallRow
	}
	StallRow struct {
		Name string
		StallMonth
	}
)

// Report sums a month (FR-016).
func (s *Service) Report(ctx context.Context, first value.Date) (Report, error) {
	if _, err := s.School.Caller(ctx, ReadReport); err != nil {
		return Report{}, err
	}
	var out Report
	var stalls []d.Stall
	if err := s.Store.Within(ctx, func(tx Session) (err error) {
		if out.Month, err = tx.Month(ctx, first, value.DateFromUTC(first.MidnightUTC().AddDate(0, 1, -1))); err != nil {
			return err
		}
		stalls, err = tx.Stalls(ctx)
		return err
	}); err != nil {
		return out, err
	}
	for _, x := range stalls {
		if row, ok := out.Stalls[x.ID]; ok && row != (StallMonth{}) {
			out.Rows = append(out.Rows, StallRow{x.Name, row})
		}
	}
	slices.SortFunc(out.Rows, func(a, b StallRow) int { return cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	return out, nil
}
