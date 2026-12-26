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
