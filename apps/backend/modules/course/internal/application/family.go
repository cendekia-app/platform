package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/course/internal/domain"
)

type (
	// ChildCourse is one group a learner is or was in, with their own sessions, scores and certificate.
	ChildCourse struct {
		Learner     d.Learner
		Cohort      d.Cohort
		Programme   d.Programme
		Sessions    []d.Session
		Marks       map[value.ID]string // the learner's own, by session
		Scores      map[value.ID]int32
		Certificate *d.Certificate
		Progress    d.Progress
	}
	ChildCourses struct {
		Items []ChildCourse
		Today value.Date
	}
)

// FamilySchool answers what a family's request needs from other modules.
type FamilySchool interface {
	// Open refuses a unit without the flag.
	Open(ctx context.Context) (value.Date, error)
	Seen(ctx context.Context, operation string) error
}

// FamilyStore reads through the family's own database role, for the child of the request.
type FamilyStore interface {
	ChildCourses(ctx context.Context) ([]ChildCourse, error)
}

// Family serves guardians, and learners with an account of their own (FR-014).
type Family struct {
	School FamilySchool
	Store  FamilyStore
}

func (f *Family) Courses(ctx context.Context) (ChildCourses, error) {
	today, err := f.School.Open(ctx)
	if err != nil {
		return ChildCourses{}, err
	}
	out := ChildCourses{Today: today}
	if out.Items, err = f.Store.ChildCourses(ctx); err != nil {
		return out, err
	}
	for i, c := range out.Items {
		marks := d.Marks{}
		for session, status := range c.Marks {
			marks[session] = map[value.ID]string{c.Learner.ID: status}
		}
		out.Items[i].Progress = c.Programme.Follow(c.Learner, c.Sessions, marks)
	}
	return out, f.School.Seen(ctx, "listChildCourses")
}
