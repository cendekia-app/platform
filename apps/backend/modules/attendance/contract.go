package attendance

import (
	"context"
	"fmt"

	"github.com/cendekia-app/platform/apps/backend/kernel/flag"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/attendance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/attendance/internal/domain"
)

// AbsenceRecap counts one pupil's days away in a period. Complete means every school day so far has a mark for them.
type AbsenceRecap = domain.AbsenceRecap

// Absences gives report cards the days away of the pupils of a class (0022 FR-013). The caller has already checked who
// is asking. A unit that does not keep the daily register gets an empty map.
type Absences interface {
	ClassAbsences(ctx context.Context, class value.ID, first, last value.Date) (map[value.ID]AbsenceRecap, error)
}

type absences struct {
	service *application.Service
	flags   *flag.Store
}

func (a absences) ClassAbsences(ctx context.Context, class value.ID, first, last value.Date) (map[value.ID]AbsenceRecap, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || a.service == nil || a.flags == nil {
		return map[value.ID]AbsenceRecap{}, nil
	}
	on, err := a.flags.Enabled(ctx, "attendance.daily_register", scope.Unit, false)
	if err != nil {
		return nil, fmt.Errorf("read attendance flag: %w", err)
	}
	if !on {
		return map[value.ID]AbsenceRecap{}, nil
	}
	out, err := a.service.Absences(ctx, class, first, last)
	if err != nil {
		return nil, fmt.Errorf("count absences: %w", err)
	}
	return out, nil
}
