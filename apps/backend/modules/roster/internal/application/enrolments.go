package application

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"
)

var ErrAudit = errors.New("roster: audit unavailable")

type EnrolmentChange struct {
	ID, Student, Semester, Group value.ID
	From                         value.Date
	Key, Note                    string
	Version                      int32
}

type EnrolmentRow struct {
	domain.Enrolment
	Info people.StudentInfo
}

type EnrolmentQuery struct {
	Semester, Group value.ID
	On              value.Date
	Status, Search  string
	All             bool
	Allowed         []value.ID
}

type EnrolmentStore interface {
	Change(context.Context, EnrolmentChange, func(value.ID) (people.StudentInfo, error)) (EnrolmentRow, error)
	List(context.Context, EnrolmentQuery) ([]domain.Enrolment, error)
	History(context.Context, value.ID) ([]domain.Placement, error)
}

type Enrolments struct {
	Store  EnrolmentStore
	People people.Service
}

func (e *Enrolments) student(ctx context.Context, id value.ID) (people.StudentInfo, error) {
	if e.People == nil {
		return people.StudentInfo{}, ErrUnavailable
	}
	info, err := e.People.Student(ctx, id)
	if errors.Is(err, people.ErrNotFound) {
		return info, domain.ErrNotFound
	}
	return info, err
}

func (e *Enrolments) Change(ctx context.Context, c EnrolmentChange) (EnrolmentRow, error) {
	if c.Note != "" && len([]rune(strings.TrimSpace(c.Note))) < 3 {
		return EnrolmentRow{}, &domain.FieldError{Location: "body.note", Message: "Tuliskan alasan pembatalan"}
	}
	return e.Store.Change(ctx, c, func(id value.ID) (people.StudentInfo, error) { return e.student(ctx, id) })
}

func nameKey(s string) string { return strings.ToLower(strings.Join(strings.Fields(s), " ")) }

// List restricts the roster before asking people for any children's records.
func (e *Enrolments) List(ctx context.Context, q EnrolmentQuery) ([]EnrolmentRow, error) {
	if e.People == nil {
		return nil, ErrUnavailable
	}
	records, err := e.Store.List(ctx, q)
	if err != nil {
		return nil, err
	}
	result := make([]EnrolmentRow, 0, len(records))
	term := nameKey(q.Search)
	for batch := range slices.Chunk(records, 500) {
		ids := make([]value.ID, len(batch))
		for i, r := range batch {
			ids[i] = r.Student
		}
		students, err := e.People.StudentsByIDs(ctx, ids)
		if err != nil {
			return nil, err
		}
		byID := make(map[value.ID]people.StudentInfo, len(students))
		for _, student := range students {
			byID[student.ID] = student
		}
		for _, r := range batch {
			student, ok := byID[r.Student]
			if ok && strings.Contains(nameKey(student.FullName), term) {
				result = append(result, EnrolmentRow{r, student})
			}
		}
	}
	slices.SortFunc(result, func(a, b EnrolmentRow) int {
		if n := strings.Compare(nameKey(a.Info.FullName), nameKey(b.Info.FullName)); n != 0 {
			return n
		}
		return strings.Compare(a.ID.String(), b.ID.String())
	})
	return result, nil
}

// History reads placements only. It never loads the student record, so viewing a class history is not a read of
// children's personal data; the caller's access to the student was checked before.
func (e *Enrolments) History(ctx context.Context, id value.ID) ([]domain.Placement, error) {
	return e.Store.History(ctx, id)
}
