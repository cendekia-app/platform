// Package application takes a lesson plan to its days and an assignment to a mark in the grade book.
package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/academic"
	"github.com/cendekia-app/platform/apps/backend/modules/grading"
	d "github.com/cendekia-app/platform/apps/backend/modules/learning/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

// Permissions the service checks for reach: a principal reads everything, a teacher their own.
const (
	ReadPlans       = "learning.plan.read"
	ReadAssignments = "learning.assignment.read"
)

type (
	// Person is the signed-in caller.
	Person = roster.Caller
	// Teaching is one subject of a class with its teacher.
	Teaching       = grading.Taught
	TeachingFilter = academic.TeachingFilter
	Term           = roster.Term
	Pupil          = roster.Pupil
	// Marks go to the grade book as one assessment, named by what they come from.
	Marks = grading.Incoming
)

// School is what learning asks of the modules that own people, classes, subjects and the grade book.
type School interface {
	// Caller is the signed-in person, or roster.ErrOff when the unit does not use lesson plans and assignments.
	Caller(ctx context.Context, permission string) (Person, error)
	Teaching(ctx context.Context, f TeachingFilter) ([]Teaching, error)
	Term(ctx context.Context, semester value.ID) (Term, error)
	// Pupils lists a class by name.
	Pupils(ctx context.Context, class value.ID, on value.Date) ([]Pupil, error)
	StaffNames(ctx context.Context, staff []value.ID) (map[value.ID]string, error)
	// OnScreen refuses a unit whose pupils cannot hand in on screen.
	OnScreen(ctx context.Context) error
	// Seen records that the caller read these pupils' work.
	Seen(ctx context.Context, operation, target string, pupils []value.ID) error
}

// Change is one audited write. It never carries a text, name or score.
type Change struct {
	Action, Target string
	ID             value.ID
	Fields         map[string]any
}

// PlanFilter selects plans the caller may read; zero values do not filter. Subjects are those the caller teaches:
// shared plans are read there.
type PlanFilter struct {
	Reader      Person
	Subjects    []value.ID
	ID, Subject value.ID
	Search      string
	Mine        bool
	Archived    bool
	Before      value.ID
	Limit       int
}

// Meeting is a day on which a class is taught one subject.
type Meeting struct {
	Teaching value.ID
	On       value.Date
}

// Planned is a meeting with the plan it follows.
type Planned struct {
	Meeting
	Plan     value.ID
	Title    string
	Complete bool
}

type AssignmentFilter struct {
	All      bool
	Teaching []value.ID // the caller's own
	Semester value.ID
	Before   value.ID
	Limit    int
}

// Progress counts what is recorded of an assignment.
type Progress struct {
	d.Assignment
	HandedIn, Missing, Unscored int32
}

type Session interface {
	// Send puts the marks in the grade book in this transaction and returns how many it took.
	Send(ctx context.Context, m Marks) (int, error)
	// Rubrics are kept by grading, in this transaction (0096).
	Rubrics() grading.RubricUses
	Plans(ctx context.Context, f PlanFilter) ([]d.Plan, error)
	// AddPlan reports false when the key was used before.
	AddPlan(ctx context.Context, p d.Plan, key string) (bool, error)
	PlanByKey(ctx context.Context, author value.ID, key string) (d.Plan, error)
	SavePlan(ctx context.Context, p d.Plan) error
	Schedule(ctx context.Context, first, last value.Date, teaching []value.ID, all bool) ([]Planned, error)
	// SetPlan puts a plan on the meetings, or takes any plan off them when the plan is zero.
	SetPlan(ctx context.Context, plan value.ID, meetings []Meeting) error

	Assignments(ctx context.Context, f AssignmentFilter) ([]Progress, error)
	// Assignment locks the row for a write.
	Assignment(ctx context.Context, id value.ID, lock bool) (d.Assignment, error)
	AddAssignments(ctx context.Context, rows []d.Assignment, key string) (int, error)
	AssignmentsByKey(ctx context.Context, teaching []value.ID, key string) ([]Progress, error)
	SaveAssignment(ctx context.Context, a *d.Assignment) error
	RemoveAssignment(ctx context.Context, id value.ID) error
	Work(ctx context.Context, assignment value.ID) (map[value.ID]d.Work, error)
	// Answers lists what pupils handed in on screen.
	Answers(ctx context.Context, assignment value.ID) (map[value.ID]d.Answer, error)
	// SaveWork replaces the records of these pupils; an empty state removes one.
	SaveWork(ctx context.Context, assignment value.ID, rows []d.Work) error
	Record(ctx context.Context, c Change) error
}

type Store interface {
	Within(ctx context.Context, write bool, fn func(Session) error) error
}

type Service struct {
	School School
	Store  Store
}

// reader is the caller with everything they teach.
func (s *Service) reader(ctx context.Context, permission string) (Person, []Teaching, error) {
	me, err := s.School.Caller(ctx, permission)
	if err != nil || me.Staff == (value.ID{}) {
		return me, nil, err
	}
	rows, err := s.School.Teaching(ctx, TeachingFilter{Staff: me.Staff})
	return me, rows, err
}

func (s *Service) writer(ctx context.Context, permission string) (Person, []Teaching, error) {
	me, rows, err := s.reader(ctx, permission)
	if err == nil && me.Staff == (value.ID{}) {
		return me, nil, d.ErrNoStaff
	}
	return me, rows, err
}

func pick(rows []Teaching, of func(Teaching) value.ID) []value.ID {
	out := make([]value.ID, len(rows))
	for i, r := range rows {
		out[i] = of(r)
	}
	return out
}

func subject(t Teaching) value.ID    { return t.Subject }
func teachingID(t Teaching) value.ID { return t.ID }
