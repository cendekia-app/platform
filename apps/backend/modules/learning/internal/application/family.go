package application

import (
	"context"
	"slices"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/grading"
	d "github.com/cendekia-app/platform/apps/backend/modules/learning/internal/domain"
)

// daysShown is how long a family sees an assignment after it was due.
const daysShown = 90

// Task is an assignment as a family sees it.
type Task struct {
	d.Assignment
	Subject string
	Work    d.Work
	Answer  *d.Answer
	// Rubric is the level reached per criterion, once there is a score.
	Rubric []grading.Judged
	// Open means the pupil may hand in, or hand in again.
	Open bool
}

// FamilySchool answers what a family's request needs from other modules.
type FamilySchool interface {
	// Open refuses a unit that does not show assignments to families. It returns the time.
	Open(ctx context.Context) (time.Time, error)
	Subjects(ctx context.Context, teaching []value.ID) (map[value.ID]string, error)
	Seen(ctx context.Context, operation string) error
}

// FamilySession works under the family's own database role, for the child of the request.
type FamilySession interface {
	// Tasks lists what was given to the class of the child until today and was due since a day, the next one first.
	Tasks(ctx context.Context, since, today value.Date) ([]Task, error)
	// HandIn returns ErrClosed once the teacher recorded something, or when the work is not handed in on screen.
	HandIn(ctx context.Context, assignment value.ID, a d.Answer) error
	Record(ctx context.Context, c Change) error
	// Rubrics reads what was published about the child.
	Rubrics() grading.RubricUses
}

type FamilyStore interface {
	WithinFamily(ctx context.Context, fn func(FamilySession) error) error
}

// Family serves guardians and pupils.
type Family struct {
	School FamilySchool
	Store  FamilyStore
}

// Tasks lists the assignments of the child.
func (f *Family) Tasks(ctx context.Context) ([]Task, error) {
	now, err := f.School.Open(ctx)
	if err != nil {
		return nil, err
	}
	var out []Task
	if err := f.Store.WithinFamily(ctx, func(tx FamilySession) (e error) {
		if out, e = tasks(ctx, tx, now); e != nil {
			return e
		}
		return judged(ctx, tx, out)
	}); err != nil {
		return nil, err
	}
	if err := f.name(ctx, out); err != nil {
		return nil, err
	}
	return out, f.School.Seen(ctx, "listChildAssignments")
}

func tasks(ctx context.Context, tx FamilySession, now time.Time) ([]Task, error) {
	out, err := tx.Tasks(ctx, value.DayOf(now.AddDate(0, 0, -daysShown)), value.DayOf(now))
	for i := range out {
		t := &out[i]
		t.Open = t.OnScreen && t.Work.State == ""
		t.Work = t.Standing(t.Work, t.Answer)
	}
	return out, err
}

// judged adds the rubric levels to the tasks that have a score.
func judged(ctx context.Context, tx FamilySession, rows []Task) error {
	works := make([]value.ID, 0, len(rows))
	for _, t := range rows {
		works = append(works, t.ID)
	}
	published, err := tx.Rubrics().Child(ctx, grading.OnAssignment, works)
	for _, p := range published {
		if i := slices.IndexFunc(rows, func(t Task) bool { return t.ID == p.Work && t.Work.Score != nil }); i >= 0 {
			rows[i].Rubric = p.Result.Criteria
		}
	}
	return err
}

func (f *Family) name(ctx context.Context, rows []Task) error {
	teaching := make([]value.ID, len(rows))
	for i, t := range rows {
		teaching[i] = t.Teaching
	}
	names, err := f.School.Subjects(ctx, teaching)
	for i, t := range rows {
		rows[i].Subject = names[t.Teaching]
	}
	return err
}

// HandIn keeps the last text of the signed-in pupil.
func (f *Family) HandIn(ctx context.Context, assignment value.ID, text string) (Task, error) {
	now, err := f.School.Open(ctx)
	if err != nil {
		return Task{}, err
	}
	answer, err := d.NewAnswer(text, now)
	if err != nil {
		return Task{}, err
	}
	var row []Task
	err = f.Store.WithinFamily(ctx, func(tx FamilySession) error {
		given, err := tasks(ctx, tx, now)
		if err != nil {
			return err
		}
		i := slices.IndexFunc(given, func(t Task) bool { return t.ID == assignment })
		if i < 0 {
			return d.ErrNotFound
		}
		if !given[i].Open {
			return d.ErrClosed
		}
		if err := tx.HandIn(ctx, assignment, answer); err != nil {
			return err
		}
		given[i].Answer = &answer
		given[i].Work = given[i].Standing(d.Work{}, &answer)
		row = given[i : i+1]
		return tx.Record(ctx, Change{Action: "learning.assignment.hand_in", Target: "learning.assignment", ID: assignment})
	})
	if err != nil {
		return Task{}, err
	}
	return row[0], f.name(ctx, row)
}
