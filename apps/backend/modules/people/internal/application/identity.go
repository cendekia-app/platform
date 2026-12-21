package application

import (
	"context"
	"errors"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/domain"
)

var (
	ErrUnavailable = errors.New("people: provider unavailable")
	ErrAudit       = errors.New("people: audit unavailable")
)

// Intake accompanies operator writes. Trusted imports supply already verified fields.
type Intake struct {
	By     value.ID
	Checks map[string]domain.IssuerCheck
}

type Identifiers struct{ NISN, NIK, Origin *string }

type Reviewer interface {
	Review(context.Context, value.ID, Intake, Identifiers, value.Date) (Identifiers, error)
}

func review(ctx context.Context, w StudentWriter, id value.ID, input Intake, fields Identifiers, today value.Date) (Identifiers, error) {
	r, ok := w.(Reviewer)
	if !ok {
		return Identifiers{}, ErrUnavailable
	}
	return r.Review(ctx, id, input, fields, today)
}

func checkedEdit(ctx context.Context, w StudentWriter, s domain.Student, p domain.StudentPatch, version int32, intake *Intake, today value.Date) (domain.StudentPatch, error) {
	if intake == nil {
		return p, nil
	}
	probe := s
	if _, err := probe.Edit(p, version, today); err != nil {
		return p, err
	}
	var fields Identifiers
	if p.NISN != nil {
		fields.NISN = &probe.NISN
	}
	if p.NIK != nil {
		fields.NIK = &probe.NIK
	}
	verified, err := review(ctx, w, s.ID, *intake, fields, today)
	if err != nil {
		return p, err
	}
	p.NISN, p.NIK = verified.NISN, verified.NIK
	return p, nil
}

type HistoryEntry struct {
	ID value.ID
	domain.StatusEntry
	Destination, Reverses *value.ID
	School                string
	CreatedAt             time.Time
}

type Directory interface {
	History(context.Context, value.ID) ([]HistoryEntry, error)
	Reveal(context.Context, value.ID) (string, error)
	SearchStatus(context.Context, string, string, string, int32) ([]domain.Student, string, error)
}
