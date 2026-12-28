package attendance

import (
	"context"
	"fmt"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/flag"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/attendance/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/attendance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/attendance/internal/domain"
)

// CardReader decodes a machine callback at the application boundary.
type CardReader = application.CardReader

// AbsenceRecap counts one pupil's days away in a period. Complete means every school day so far has a mark for them.
type AbsenceRecap = domain.AbsenceRecap

// Absences gives report cards the days away of the pupils of a class (0022 FR-013). The caller has already checked who
// is asking. A unit that does not keep the daily register gets an empty map.
type Absences interface {
	ClassAbsences(ctx context.Context, class value.ID, first, last value.Date) (map[value.ID]AbsenceRecap, error)
}

// SchoolDays tells other modules which days the unit is open (0035). Each day follows the school week, the holidays and
// the confirmation in force on that day. Known is false when no day of the period has a confirmed calendar.
type SchoolDays interface {
	SchoolDays(ctx context.Context, first, last value.Date) (open []value.Date, known bool, err error)
}

// RegisterDay counts the marks of one school day over every class with a register.
type RegisterDay = domain.DayCount

// LatestDays tells how many pupils came on the last day with a register, or nil without one in the days given (0054).
type LatestDays interface {
	LatestDay(ctx context.Context, first, last value.Date) (*RegisterDay, error)
}

type schoolDays struct{ sources }

func (s schoolDays) SchoolDays(ctx context.Context, first, last value.Date) ([]value.Date, bool, error) {
	if s.Settings == nil {
		return nil, false, nil
	}
	var out []value.Date
	known := false
	// shortcut: reads the policies once per day, read their changes over the period when a caller asks for a year.
	for day := first; !day.After(last); day = day.AddDays(1) {
		cal, err := s.Calendar(ctx, day)
		if err != nil {
			return nil, false, fmt.Errorf("read school calendar: %w", err)
		}
		known = known || cal.Confirmed
		// Beside confirmed days, a day before the confirmation follows the school week in force on it.
		cal.Confirmed = true
		if cal.Open(day) {
			out = append(out, day)
		}
	}
	if !known {
		return nil, false, nil
	}
	return out, true, nil
}

func (a absences) LatestDay(ctx context.Context, first, last value.Date) (*RegisterDay, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || a.service == nil || a.flags == nil {
		return nil, nil //nolint:nilnil // No attendance here is an answer, not a failure.
	}
	on, err := a.flags.Enabled(ctx, dailyRegister, scope.Unit, false)
	if err != nil {
		return nil, fmt.Errorf("read attendance flag: %w", err)
	}
	if !on {
		return nil, nil //nolint:nilnil // No attendance here is an answer, not a failure.
	}
	day, err := a.service.LatestDay(ctx, first, last)
	if err != nil {
		return nil, fmt.Errorf("count the last register day: %w", err)
	}
	return day, nil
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
	on, err := a.flags.Enabled(ctx, dailyRegister, scope.Unit, false)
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

// DailyMark is an accepted attendance fact, without the reason for a correction.
type DailyMark = domain.DailyMark

// DailyMarks returns corrected marks in day order. The caller checks the pupil,
// register permission and class assignment. Only a school preview reads all classes.
func DailyMarks(ctx context.Context, tx db.TenantTx, first, last value.Date, class, student *value.ID) ([]DailyMark, error) {
	return postgres.DailyMarks(ctx, tx, first, last, class, student)
}
