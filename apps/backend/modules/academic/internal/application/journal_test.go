package application

import (
	"context"
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/academic/internal/domain"
)

// stranger is somebody who may read their own journals and has no staff record.
type stranger struct{ School }

func (stranger) Today() value.Date                                  { return value.Date{} }
func (stranger) Classes(context.Context, value.ID) ([]Class, error) { return nil, nil }
func (stranger) Timetable(context.Context) error                    { return nil }
func (stranger) Reader(context.Context) (bool, value.ID, error)     { return false, value.ID{}, nil }
func (stranger) SchoolDays(context.Context, value.Date, value.Date) ([]value.Date, bool, error) {
	return nil, true, nil
}

func TestJournalNeedsAStaffRecord(t *testing.T) {
	t.Parallel()
	// The store is absent, so reaching it panics.
	_, err := (&Service{School: stranger{}}).Journal(t.Context(), value.NewID(), value.Date{}, value.Date{})
	if !errors.Is(err, d.ErrNotFound) {
		t.Errorf("err = %v, want not found", err)
	}
}

// halfConfirmed is a school that confirmed its calendar on a Thursday and is open on Thursdays only.
type halfConfirmed struct {
	stranger
	thursday value.Date
}

func (h halfConfirmed) SchoolDays(_ context.Context, first, last value.Date) ([]value.Date, bool, error) {
	if last.Before(h.thursday) {
		return nil, false, nil
	}
	if h.thursday.Before(first) {
		return nil, true, nil
	}
	return []value.Date{h.thursday}, true, nil
}

func TestJournalKeepsTheDaysBeforeTheCalendarWasConfirmed(t *testing.T) {
	t.Parallel()
	thursday, err := value.ParseDate("2027-02-11")
	if err != nil {
		t.Fatal(err)
	}
	s := Service{School: halfConfirmed{thursday: thursday}}
	open, known, err := s.openDays(t.Context(), thursday.AddDays(-1), thursday.AddDays(1))
	if err != nil || !known || len(open) != 2 || open[0] != thursday.AddDays(-1) || open[1] != thursday {
		t.Errorf("wednesday to friday: %v, known %v, %v", open, known, err)
	}
	if _, known, err = s.openDays(t.Context(), thursday.AddDays(-3), thursday.AddDays(-1)); known || err != nil {
		t.Errorf("before the calendar: known %v, %v", known, err)
	}
}
