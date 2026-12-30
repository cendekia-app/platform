package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/grading/internal/domain"
)

// FamilySchool answers what a guardian's read needs from other modules.
type FamilySchool interface {
	// Open refuses while the unit issues no report cards here, and names the child of the request.
	Open(ctx context.Context) (child value.ID, err error)
	// Seen logs the read, and an unlogged read shows nothing.
	Seen(ctx context.Context, operation string, pupils []value.ID) error
}

// Family shows a guardian what was issued to their child (0036 FR-011).
type Family struct {
	School FamilySchool
	Store  Store
}

// Cards lists the child's issued report cards, newest semester first.
func (f *Family) Cards(ctx context.Context) ([]d.Card, error) {
	child, err := f.School.Open(ctx)
	if err != nil {
		return nil, err
	}
	var out []d.Card
	if err := f.Store.Within(ctx, false, func(tx Session) (err error) {
		out, err = tx.PupilCards(ctx, child)
		return err
	}); err != nil {
		return nil, err
	}
	return out, f.School.Seen(ctx, "listChildReportCards", []value.ID{child})
}

// Rubrics lists a page of the levels of the child's grade book columns, published with the report cards, and whether
// more follow.
func (f *Family) Rubrics(ctx context.Context, before value.ID, limit int) ([]d.ChildResult, bool, error) {
	child, err := f.School.Open(ctx)
	if err != nil {
		return nil, false, err
	}
	var out []d.ChildResult
	if err := f.Store.Within(ctx, false, func(tx Session) (err error) {
		out, err = tx.Uses().ChildPage(ctx, d.OnAssessment, before, limit+1)
		return err
	}); err != nil {
		return nil, false, err
	}
	more := len(out) > limit
	if more {
		out = out[:limit]
	}
	return out, more, f.School.Seen(ctx, "listChildRubricResults", []value.ID{child})
}
