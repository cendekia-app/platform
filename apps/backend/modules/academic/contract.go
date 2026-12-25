package academic

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/academic/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/academic/internal/domain"
)

// ReportsFlag switches subjects, scores and report cards on for a unit (0033).
const ReportsFlag = "grading.report_cards"

// TimetableFlag switches lesson hours, timetables and teaching journals on for a unit that uses subjects (0035).
const TimetableFlag = "academic.timetable"

// ErrOff means the unit does not use academics yet.
var ErrOff = domain.ErrOff

// How a subject appears in a report.
const (
	Score     = domain.Score
	Narrative = domain.Narrative
)

type (
	// TeachingRow is one subject of a class with its teacher.
	TeachingRow = domain.Teaching
	// Grade is one step of a subject's foreign scale.
	Grade = domain.Grade
	// TeachingFilter selects active rows; zero values do not filter.
	TeachingFilter = application.Filter
)

// Teaching tells grading who teaches what in the caller's unit, by class and then in report order.
type Teaching interface {
	Teaching(ctx context.Context, f TeachingFilter) ([]TeachingRow, error)
}

type teaching struct{ service *application.Service }

func (t teaching) Teaching(ctx context.Context, f TeachingFilter) ([]TeachingRow, error) {
	if t.service == nil {
		return nil, domain.ErrUnavailable
	}
	var out []TeachingRow
	err := t.service.Store.Within(ctx, false, func(tx application.Session) (e error) {
		out, e = tx.Teaching(ctx, f)
		return e
	})
	return out, err
}

// LessonsTaught gives payroll what the teaching journal says about pay per lesson (0046).
type LessonsTaught interface {
	// LessonsTaught adds up the lesson hours each teacher recorded as taught between two days, both included.
	LessonsTaught(ctx context.Context, first, last value.Date) (map[value.ID]int32, error)
}

func (t teaching) LessonsTaught(ctx context.Context, first, last value.Date) (map[value.ID]int32, error) {
	if t.service == nil {
		return nil, domain.ErrUnavailable
	}
	var out map[value.ID]int32
	err := t.service.Store.Within(ctx, false, func(tx application.Session) (e error) {
		out, e = tx.LessonsTaught(ctx, first, last)
		return e
	})
	return out, err
}
