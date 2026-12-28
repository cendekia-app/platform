package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/attendance/internal/domain"
)

// FamilySchool answers what a guardian's read needs from other modules.
type FamilySchool interface {
	// Open refuses while the unit keeps no daily register.
	Open(ctx context.Context) error
	// Seen logs the read, and an unlogged read shows nothing.
	Seen(ctx context.Context, operation string) error
}

// FamilyStore reads the child of a family request.
type FamilyStore interface {
	ChildDays(ctx context.Context) ([]d.ChildDay, error)
	ActiveChildLeaves(ctx context.Context, from, to value.Date) ([]d.Leave, error)
}

// Family shows a guardian the days of their child (0036 FR-011).
type Family struct {
	School FamilySchool
	Store  FamilyStore
	Clock  value.Clock
}

// Days returns the child's marks of the newest semester that has any, newest first, and which of them still need a word
// from this guardian. A student is asked for none (0038 BR-004).
func (f *Family) Days(ctx context.Context) ([]d.ChildDay, []value.Date, error) {
	if err := f.School.Open(ctx); err != nil {
		return nil, nil, err
	}
	days, err := f.Store.ChildDays(ctx)
	if err != nil {
		return nil, nil, err
	}
	if _, own := tenancy.PupilFrom(ctx); own {
		return days, nil, f.School.Seen(ctx, "getChildAttendance")
	}
	today := value.DayOf(f.Clock.Now())
	notices, err := f.Store.ActiveChildLeaves(ctx, today.AddDays(-d.LeaveDaysBack), today)
	if err != nil {
		return nil, nil, err
	}
	unexplained := d.Unexplained(days, notices, today)
	return days, unexplained, f.School.Seen(ctx, "getChildAttendance")
}
