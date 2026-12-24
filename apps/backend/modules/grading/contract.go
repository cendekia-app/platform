package grading

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/modules/grading/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/grading/internal/domain"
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
