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
	ChildPaper(ctx context.Context, id value.ID) (Paper, error)
	// Child returns the records in force, newest first.
	Child(ctx context.Context) (Records, *d.Goal, error)
}

// Family serves guardians and pupils.
type Family struct {
	School FamilySchool
	Store  FamilyStore
}

// Progress shows how far one's own child is (FR-009).
func (f *Family) Progress(ctx context.Context) (Learned, error) {
	today, err := f.School.Open(ctx)
	if err != nil {
		return Learned{}, err
	}
	records, goal, err := f.Store.Child(ctx)
	if err != nil {
		return Learned{}, err
	}
	return records.sum(goal, today), f.School.Seen(ctx, "getChildTahfizh")
}
