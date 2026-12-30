// Package application takes a question from the bank to a mark in the grade book.
package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/academic"
	d "github.com/cendekia-app/platform/apps/backend/modules/exam/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/grading"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

// Permissions the service checks for reach: a principal reads everything, a teacher their own.
const (
	ReadQuestions = "exam.question.read"
	ReadPapers    = "exam.paper.read"
	ReadResults   = "exam.result.read"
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

// School is what exam asks of the modules that own people, classes, subjects and the grade book.
type School interface {
	// Caller is the signed-in person, or roster.ErrOff when the unit does not use exams.
	Caller(ctx context.Context, permission string) (Person, error)
	Teaching(ctx context.Context, f TeachingFilter) ([]Teaching, error)
	Term(ctx context.Context, semester value.ID) (Term, error)
	// Pupils lists a class by name.
	Pupils(ctx context.Context, class value.ID, on value.Date) ([]Pupil, error)
	StaffNames(ctx context.Context, staff []value.ID) (map[value.ID]string, error)
	// OnScreen refuses a unit whose pupils cannot take an exam on screen.
	OnScreen(ctx context.Context) error
	// LockedBrowser refuses a unit that does not use one.
	LockedBrowser(ctx context.Context) error
	// Seen records that the caller read these pupils' answers.
	Seen(ctx context.Context, operation, target string, pupils []value.ID) error
}

// Change is one audited write. It never carries a question, name, answer or mark.
type Change struct {
	Action, Target string
	ID             value.ID
	Fields         map[string]any
}

// QuestionFilter selects questions the caller may read; zero values do not filter. Subjects are those the caller
// teaches: shared questions are read there.
type QuestionFilter struct {
	Reader       Person
	Subjects     []value.ID
	IDs          []value.ID
	Subject      value.ID
	Grade, Kind  string
	Search       string
	Mine         bool
	Archived     bool
	Before       value.ID
	Limit        int
	WithArchived bool // for reading by ID
}

type PaperFilter struct {
	Reader   Person
	Subjects []value.ID
	ID       value.ID
	Before   value.ID
	Limit    int
	Lock     bool
}

// Progress counts the pupils of a sitting with anything recorded.
type Progress struct {
	d.Sitting
	Started int32
}

type Session interface {
	// Send returns how many marks the grade book took.
	Send(ctx context.Context, m Marks) (int, error)
	// Rubrics are kept by grading, in this transaction (0096).
	Rubrics() grading.RubricUses
	Questions(ctx context.Context, f QuestionFilter) ([]d.Question, error)
	// AddQuestions reports false when the key was used before.
	AddQuestions(ctx context.Context, rows []d.Question, key value.Submission) (bool, error)
	QuestionsByKey(ctx context.Context, author value.ID, key value.Submission) ([]d.Question, error)
	SaveQuestion(ctx context.Context, q d.Question) error

	// AddFile keeps the ID the file already has when the author sent the same bytes before.
	AddFile(ctx context.Context, author value.ID, f *d.File) error
	File(ctx context.Context, id value.ID) (d.File, error)
	FileTypes(ctx context.Context, ids []value.ID) (map[value.ID]string, error)

	// Papers come without their items.
	Papers(ctx context.Context, f PaperFilter) ([]d.Paper, error)
	AddPaper(ctx context.Context, p d.Paper, key string) (bool, error)
	PaperByKey(ctx context.Context, author value.ID, key string) (d.Paper, error)
	Items(ctx context.Context, paper value.ID) ([]d.Item, error)
	SavePaper(ctx context.Context, p *d.Paper) error
	// SaveItems replaces the questions of a draft.
	SaveItems(ctx context.Context, p d.Paper) error
	// Freeze copies the questions into the paper, or takes the copies away again.
	Freeze(ctx context.Context, p d.Paper, on bool) error
	RemovePaper(ctx context.Context, id value.ID) error

	Sittings(ctx context.Context, papers []value.ID) ([]Progress, error)
	// Sitting locks the row for a write.
	Sitting(ctx context.Context, id value.ID, lock bool) (d.Sitting, error)
	AddSitting(ctx context.Context, s d.Sitting) (bool, error)
	RemoveSitting(ctx context.Context, id value.ID) error
	SaveSitting(ctx context.Context, s *d.Sitting) error
	Results(ctx context.Context, sitting value.ID) (map[value.ID]d.Result, error)
	SaveResults(ctx context.Context, sitting value.ID, changes []PupilAnswers) error
	// Seats lists who took the exam on screen, with their answers when asked for.
	Seats(ctx context.Context, sitting value.ID, answers bool) (map[value.ID]d.Seat, error)
	// Extend moves the end of a pupil by minutes from the later of now and their end, and opens what was handed in.
	Extend(ctx context.Context, sitting, student value.ID, minutes int32) error
	// Release reports false when the exam of the pupil is not locked.
	Release(ctx context.Context, sitting, student value.ID) (bool, error)
	// Events of one pupil, the newest first.
	Events(ctx context.Context, sitting, student value.ID) ([]d.SeatEvent, error)
	SaveMarks(ctx context.Context, sitting value.ID, marks map[value.ID]int32) error
	Record(ctx context.Context, c Change) error
}

type Store interface {
	Within(ctx context.Context, write bool, fn func(Session) error) error
}

type Service struct {
	School  School
	Store   Store
	Browser d.LockedBrowser
}

// teaches lists the subjects the caller teaches now.
func (s *Service) teaches(ctx context.Context, me Person) ([]value.ID, error) {
	if me.Staff == (value.ID{}) {
		return nil, nil
	}
	rows, err := s.School.Teaching(ctx, TeachingFilter{Staff: me.Staff})
	if err != nil {
		return nil, err
	}
	var out []value.ID
	for _, r := range rows {
		out = append(out, r.Subject)
	}
	return out, nil
}

// reader is the caller with the subjects in which they read what colleagues share.
func (s *Service) reader(ctx context.Context, permission string) (Person, []value.ID, error) {
	me, err := s.School.Caller(ctx, permission)
	if err != nil {
		return me, nil, err
	}
	subjects, err := s.teaches(ctx, me)
	return me, subjects, err
}

func (s *Service) writer(ctx context.Context, permission string) (Person, []value.ID, error) {
	me, subjects, err := s.reader(ctx, permission)
	if err == nil && me.Staff == (value.ID{}) {
		return me, nil, d.ErrNoStaff
	}
	return me, subjects, err
}
