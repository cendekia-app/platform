package roster

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/adapters/postgres"
)

func (s *service) LockDailyRoster(ctx context.Context, tx pgx.Tx) error {
	return postgres.LockDailyRoster(ctx, tx)
}

func (s *service) DailyGroups(ctx context.Context, year, staff value.ID, day, today value.Date) ([]DailyGroup, error) {
	state, err := s.groups.Store.Read(ctx)
	if err != nil {
		return nil, err
	}
	out := []DailyGroup{}
	for _, g := range state.Groups {
		if g.Archived || g.SchoolYearID != year {
			continue
		}
		if staff != (value.ID{}) {
			past, ok := g.Homeroom(day)
			current, active := g.Homeroom(today)
			if !ok || !active || *past.StaffID != staff || *current.StaffID != staff {
				continue
			}
		}
		out = append(out, DailyGroup{g.ID, g.Name})
	}
	return out, nil
}
