package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/academic/internal/domain"
)

// ChildLesson is one lesson of a child's week.
type ChildLesson struct {
	Weekday, Number, From, To int32
	Subject                   string
	// Group is empty for a lesson of the whole class.
	Group, Room, Change string
}

// FamilySchool answers what a family's request needs from other modules.
type FamilySchool interface {
	Today() value.Date
	// Timetable refuses a unit without timetables.
	Timetable(ctx context.Context) error
	Seen(ctx context.Context, operation string) error
}

// FamilySession works under the family's own database role, for the child of the request.
type FamilySession interface {
	// ChildWeek lists the lessons of the child's class that are for the whole class or the child's own group.
	ChildWeek(ctx context.Context, monday value.Date) ([]ChildLesson, error)
}

type FamilyStore interface {
	WithinFamily(ctx context.Context, fn func(FamilySession) error) error
}

// Family serves guardians and pupils.
type Family struct {
	School FamilySchool
	Store  FamilyStore
}

// Week lists the lessons of the child, Monday's first hour first.
func (f *Family) Week(ctx context.Context) ([]ChildLesson, error) {
	if err := f.School.Timetable(ctx); err != nil {
		return nil, err
	}
	var out []ChildLesson
	if err := f.Store.WithinFamily(ctx, func(tx FamilySession) (e error) {
		today := f.School.Today()
		out, e = tx.ChildWeek(ctx, today.AddDays(1-int(d.Weekday(today))))
		return e
	}); err != nil {
		return nil, err
	}
	return out, f.School.Seen(ctx, "getChildTimetable")
}
