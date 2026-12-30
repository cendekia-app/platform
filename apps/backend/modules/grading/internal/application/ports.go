// Package application takes scores to an issued report card.
package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/grading/internal/domain"
)

// Permissions the service checks against a class or a teaching row.
const (
	ReadScores   = "grading.gradebook.read"
	ReturnScores = "grading.gradebook.return"
	ReadReports  = "grading.report_card.read"
	EditReports  = "grading.report_card.update"
)

// Reach is where a permission applies: every class, or the classes the caller leads.
type Reach struct {
	All     bool
	Classes []value.ID
}

type Class struct {
	ID          value.ID
	Name, Grade string
	Homeroom    *value.ID
}

// Term is a semester with the classes of its year. On is the day that decides who is in a class: the last day of the
// semester, or today while it runs.
type Term struct {
	ID, SchoolYear  value.ID
	YearName        string
	Number          int32
	First, Last, On value.Date
	Classes         []Class
}

type Pupil struct {
	ID              value.ID
	Name, NIS, NISN string
}

// Teaching is one subject of a class with its teacher.
type Teaching struct {
	ID, SchoolYear, Class, Staff value.ID
	Subject, Category, Reporting string
	SubjectArabic                string
	// SubjectEnglish, Scale and Grades are empty in a school that reports on the national scale only.
	SubjectEnglish, Scale string
	Grades                []d.Grade
}

// Narrative reports a subject in words only.
const Narrative = "narrative"

type TeachingFilter struct{ ID, Year, Class, Staff value.ID }

type Absences struct {
	Sick, Excused, Unexcused int32
	Complete                 bool
}

// Letterhead is what a card shows about the school.
// Letterhead is the school as its documents name it. PrincipalID is a staff number with its kind.
type Letterhead struct{ Name, Number, Address, Place, Level, Principal, PrincipalID string }

// School is what grading asks of the modules that own people, classes and subjects.
type School interface {
	// Caller is the signed-in person, or ErrOff when the unit does not use report cards yet.
	Caller(ctx context.Context) (d.Person, error)
	Reach(ctx context.Context, permission string, on value.Date) (Reach, error)
	Term(ctx context.Context, semester value.ID) (Term, error)
	// Teaching lists active rows by class and then in report order.
	Teaching(ctx context.Context, f TeachingFilter) ([]Teaching, error)
	// Pupils lists a class by name.
	Pupils(ctx context.Context, class value.ID, on value.Date) ([]Pupil, error)
	StaffNames(ctx context.Context, staff []value.ID) (map[value.ID]string, error)
	// StaffNumber is the number that prints under a signature, empty for somebody without one.
	StaffNumber(ctx context.Context, staff value.ID, on value.Date) (string, error)
	Absences(ctx context.Context, class value.ID, first, last value.Date) (map[value.ID]Absences, error)
	Letterhead(ctx context.Context, on value.Date) (Letterhead, error)
	// MayRead is ErrNotFound for a pupil whose reports the caller may not read.
	MayRead(ctx context.Context, student value.ID) error
	// Seen records that the caller read these pupils' results.
	Seen(ctx context.Context, operation string, pupils []value.ID) error
}

// Change is one audited write. It never carries a name, score or text.
type Change struct {
	Action, Target string
	ID             value.ID
	Fields         map[string]any
}

// Results are the marks and descriptions of one subject, by pupil.
type Results struct {
	Marks map[value.ID]map[value.ID]d.Mark
	Texts map[value.ID]string
}

type Session interface {
	// Hold locks the reports of a class for the rest of the transaction. Every write takes it first.
	Hold(ctx context.Context, class, semester value.ID) error
	// Books maps the teaching rows somebody has written to their book, with the plan.
	Books(ctx context.Context, semester value.ID, teaching []value.ID) (map[value.ID]d.Book, error)
	// SaveBook adds the book or saves its state, and raises the version.
	SaveBook(ctx context.Context, b *d.Book, by d.Person) error
	SavePlan(ctx context.Context, b d.Book) error
	Results(ctx context.Context, book value.ID) (Results, error)
	SaveMarks(ctx context.Context, book value.ID, marks []d.Mark, texts map[value.ID]string) error

	// Reports maps classes to their report; a class nobody has written yet is left out.
	Reports(ctx context.Context, semester value.ID) (map[value.ID]d.Report, error)
	SaveReport(ctx context.Context, r *d.Report, by d.Person) error
	Entries(ctx context.Context, report value.ID) (map[value.ID]d.Entry, error)
	SaveEntries(ctx context.Context, report value.ID, entries []d.Entry) error

	// Cards lists the latest revision of each pupil of a class in a semester.
	Cards(ctx context.Context, class, semester value.ID) (map[value.ID]d.Card, error)
	// PupilCards lists the latest revision of each semester, newest first.
	PupilCards(ctx context.Context, student value.ID) ([]d.Card, error)
	// Revisions lists every card of a pupil in one semester, newest first.
	Revisions(ctx context.Context, student, semester value.ID) ([]d.Card, error)
	// IssuedCards is PupilCards for many pupils.
	IssuedCards(ctx context.Context, students []value.ID) ([]d.Card, error)
	// LatestRevision is 0 for a pupil without a card that semester, also from another class.
	LatestRevision(ctx context.Context, student, semester value.ID) (int32, error)
	Issue(ctx context.Context, cards []d.Card, by d.Person) error
	Record(ctx context.Context, c Change) error

	// Rubrics lists the unit's, newest first. Rubric locks the row for a write.
	Rubrics(ctx context.Context, before value.ID, limit int) ([]d.Rubric, error)
	Rubric(ctx context.Context, id value.ID) (d.Rubric, error)
	// AddRubric reports false with the ID of the first rubric when the key was used before for the same, and
	// ErrKeyReused when it was used for something else.
	AddRubric(ctx context.Context, r d.Rubric, key string) (value.ID, bool, error)
	SaveRubric(ctx context.Context, r *d.Rubric) error
	Uses() RubricUses
}

// RubricUses is what is kept about rubrics on grade book columns, and what a family reads of any.
type RubricUses interface {
	Put(ctx context.Context, work d.Work, rubric value.ID, most int32, scored bool) error
	On(ctx context.Context, kind string, works []value.ID) ([]d.RubricUse, error)
	Keep(ctx context.Context, work d.Work, levels map[value.ID][]int32) error
	Publish(ctx context.Context, kind string, work value.ID, p d.Publication) error
	// Forget removes the copies on works that no longer exist.
	Forget(ctx context.Context, kind string, works []value.ID) error
	// Child lists what was published about the child of a family request, newest work first: these works, or a page of
	// every work of the kind.
	Child(ctx context.Context, kind string, works []value.ID) ([]d.ChildResult, error)
	ChildPage(ctx context.Context, kind string, before value.ID, limit int) ([]d.ChildResult, error)
}

type Store interface {
	Within(ctx context.Context, write bool, fn func(Session) error) error
}

type Service struct {
	School School
	Store  Store
}
