package grading

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/modules/grading/internal/adapters/postgres"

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
	// ReceiveIn records the marks in the caller's tenant transaction together with the source version.
	ReceiveIn(ctx context.Context, tx pgx.Tx, in Incoming) (int, error)
}

type intake struct {
	service *application.Service
	audit   postgres.Trail
}

func (i intake) Receive(ctx context.Context, in Incoming) (int, error) {
	if i.service == nil {
		return 0, domain.ErrUnavailable
	}
	return i.service.Receive(ctx, in)
}

func (i intake) ReceiveIn(ctx context.Context, tx pgx.Tx, in Incoming) (int, error) {
	if i.service == nil || tx == nil {
		return 0, domain.ErrUnavailable
	}
	s := application.Service{School: i.service.School, Store: postgres.Store{Tx: tx, Audit: i.audit}}
	return s.Receive(ctx, in)
}
