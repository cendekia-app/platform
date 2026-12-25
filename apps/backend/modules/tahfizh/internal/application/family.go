package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/tahfizh/internal/domain"
)

// FamilySchool answers what a request of a guardian or a pupil needs from other modules.
type FamilySchool interface {
	// Open refuses a unit without the flag and returns the day.
	Open(ctx context.Context) (value.Date, error)
	Seen(ctx context.Context, operation string) error
}

// FamilyStore reads through the family's own database role, for the child of the request.
type FamilyStore interface {
	// Child returns the records in force, newest first.
	Child(ctx context.Context) ([]d.Deposit, []d.Exam, *Goal, error)
}

// Family serves guardians and pupils.
type Family struct {
	School FamilySchool
	Store  FamilyStore
}

// ChildProgress is a child's memorisation as the family sees it.
type ChildProgress struct {
	d.Progress
	Goal     *Goal
	Deposits []d.Deposit
	Exams    []d.Exam
	Today    value.Date
}

// Progress shows how far one's own child is (FR-009).
func (f *Family) Progress(ctx context.Context) (ChildProgress, error) {
	today, err := f.School.Open(ctx)
	if err != nil {
		return ChildProgress{}, err
	}
	out := ChildProgress{Today: today}
	if out.Deposits, out.Exams, out.Goal, err = f.Store.Child(ctx); err != nil {
		return out, err
	}
	out.Progress = d.Sum(out.Deposits)
	out.Deposits = out.Deposits[:min(len(out.Deposits), depositsShown)]
	return out, f.School.Seen(ctx, "getChildTahfizh")
}
