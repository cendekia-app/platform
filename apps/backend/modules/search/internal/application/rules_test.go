package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/search/internal/domain"
)

type testSchool struct {
	School
	enrolled []value.ID
}

func (s testSchool) Viewer(context.Context, string, bool) (Viewer, error) {
	return Viewer{Homeroom: true, Staff: value.NewID()}, nil
}
func (s testSchool) Enrolled(context.Context, value.ID, value.Date) ([]value.ID, error) {
	return s.enrolled, nil
}

type testTasks struct {
	Store
	task d.Task
	done bool
}

func (s *testTasks) Task(context.Context, value.ID, []value.ID) (d.Task, error) { return s.task, nil }
func (s *testTasks) Finish(context.Context, value.ID, value.ID, time.Time) error {
	s.done = true
	return nil
}

func TestRecheckPupilOnCompletion(t *testing.T) {
	pupil := value.NewID()
	for _, tc := range []struct {
		name string
		ids  []value.ID
		want error
	}{
		{"current", []value.ID{pupil}, nil},
		{"transferred", []value.ID{value.NewID()}, d.ErrMissing},
		{"empty class", nil, d.ErrMissing},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &testTasks{task: d.Task{Student: pupil}}
			svc := Service{School: testSchool{enrolled: tc.ids}, Store: store, Clock: value.FixedClock{}}
			if err := svc.Finish(t.Context(), value.NewID()); !errors.Is(err, tc.want) || store.done != (tc.want == nil) {
				t.Fatalf("completion %v, error %v", store.done, err)
			}
		})
	}
}
