package application

import (
	"context"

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
}

// Family shows a guardian the days of their child (0036 FR-011).
type Family struct {
	School FamilySchool
	Store  FamilyStore
}

// Days returns the child's marks of the newest semester that has any, newest first.
func (f *Family) Days(ctx context.Context) ([]d.ChildDay, error) {
	if err := f.School.Open(ctx); err != nil {
		return nil, err
	}
	days, err := f.Store.ChildDays(ctx)
	if err != nil {
		return nil, err
	}
	return days, f.School.Seen(ctx, "getChildAttendance")
}
