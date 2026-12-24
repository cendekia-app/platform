package grading

import (
	"context"
	"fmt"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/academic"
	"github.com/cendekia-app/platform/apps/backend/modules/grading/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/grading/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

// What Intake refuses.
var (
	ErrOff          = domain.ErrOff
	ErrNotFound     = domain.ErrNotFound
	ErrLocked       = domain.ErrLocked
	ErrReportLocked = domain.ErrReportLocked
	ErrNoScores     = domain.ErrNoScores
	ErrBookFull     = domain.ErrBookFull
	ErrUnavailable  = domain.ErrUnavailable
)

// Kinds of assessment.
const (
	Topic    = domain.Topic
	Semester = domain.Semester
)

type (
	// Incoming is one assessment that another module marked.
	Incoming = application.Incoming
	// FieldError names a field of Incoming a person has to change.
	FieldError = domain.FieldError
)

// Intake lets exam (0040) and learning (0041) put marks in the grade book of the signed-in teacher.
type Intake interface {
	// Receive returns how many pupils got a score. Sending the same source again updates its assessment.
	Receive(ctx context.Context, in Incoming) (int, error)
}

type intake struct{ service *application.Service }

func (i intake) Receive(ctx context.Context, in Incoming) (int, error) {
	if i.service == nil {
		return 0, domain.ErrUnavailable
	}
	return i.service.Receive(ctx, in)
}

// Taught is one subject of a class with its teacher.
type Taught struct{ ID, SchoolYear, Class, Subject, Staff value.ID }

// Classroom is the Desk of a module whose work ends in the grade book: exam (0040) and learning (0041).
type Classroom struct {
	roster.Desk
	Teachers academic.Teaching `optional:"true"`
	Books    Intake            `optional:"true"`
}

// Open asks for subjects and scores besides the module's own flags.
func (c Classroom) Open(ctx context.Context, flags ...string) error {
	if err := c.Desk.Open(ctx, append([]string{academic.ReportsFlag}, flags...)...); err != nil {
		return err
	}
	if c.Teachers == nil || c.Books == nil {
		return ErrUnavailable
	}
	return nil
}

// Teaching lists who teaches what.
func (c Classroom) Teaching(ctx context.Context, f academic.TeachingFilter) ([]Taught, error) {
	rows, err := c.Teachers.Teaching(ctx, f)
	if err != nil {
		return nil, fmt.Errorf("read teaching: %w", err)
	}
	out := make([]Taught, len(rows))
	for i, r := range rows {
		out[i] = Taught{ID: r.ID, SchoolYear: r.SchoolYear, Class: r.Class, Subject: r.Subject.ID, Staff: r.Staff}
	}
	return out, nil
}

// Send puts one assessment in the grade book and returns how many marks it took.
func (c Classroom) Send(ctx context.Context, marks Incoming) (int, error) {
	taken, err := c.Books.Receive(ctx, marks)
	if err != nil {
		return 0, fmt.Errorf("send marks: %w", err)
	}
	return taken, nil
}
