package finance

import (
	"context"
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/setting"
)

type postingWeek struct {
	setting.Service
	on  value.Date
	err error
}

func (s *postingWeek) Policy(_ context.Context, _ string, on value.Date, out any) error {
	s.on = on
	if s.err == nil {
		*out.(*[]int32) = []int32{1, 2, 3, 4, 5}
	}
	return s.err
}

func TestPostingWeek(t *testing.T) {
	s := &postingWeek{err: errors.New("policy unavailable")}
	in := accountInputs{Setting: s, Clock: value.SystemClock{}}
	locked := value.Today(in.Clock).AddDays(-3)
	if _, err := in.schoolWeek(t.Context(), locked); !errors.Is(err, s.err) {
		t.Fatalf("lookup: %v", err)
	}
	s.err = nil
	if week, err := in.schoolWeek(t.Context(), locked); err != nil || s.on != locked || len(week) != 5 {
		t.Fatalf("week on %v: %v %v", s.on, week, err)
	}
}
