package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/search/internal/domain"
)

type historySchool struct {
	School
	class      value.ID
	viewer     Viewer
	auditError error
}

func (s historySchool) Viewer(context.Context, string, bool) (Viewer, error) { return s.viewer, nil }
func (s historySchool) ClassOf(context.Context, value.ID, value.Date) (value.ID, error) {
	return s.class, nil
}
func (s historySchool) Sources(context.Context, History) (map[string]bool, error) {
	return map[string]bool{"attendance": true}, nil
}
func (s historySchool) Seen(context.Context, string, []value.ID) error { return s.auditError }

type historyStore struct {
	Store
	opened bool
}

func (s *historyStore) History(_ context.Context, h History) ([]Entry, error) {
	s.opened = true
	return []Entry{{Day: h.Today, Kind: "hadir"}}, nil
}

func TestTimelineFailsClosed(t *testing.T) {
	class := value.NewID()
	auditFailure := errors.New("audit unavailable")
	for _, tc := range []struct {
		name        string
		assigned    value.ID
		audit, want error
	}{
		{"other class", value.NewID(), nil, d.ErrMissing},
		{"audit down", class, auditFailure, auditFailure},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &historyStore{}
			viewer := Viewer{Staff: value.NewID(), Today: value.DayOf(time.Unix(1800000000, 0)), Classes: []value.ID{tc.assigned}}
			svc := Service{School: historySchool{class: class, viewer: viewer, auditError: tc.audit}, Store: store}
			rows, err := svc.Timeline(t.Context(), value.NewID())
			if !errors.Is(err, tc.want) || rows != nil || store.opened != (tc.assigned == class) {
				t.Fatalf("opened %v, returned %d records with %v", store.opened, len(rows), err)
			}
		})
	}
}
