package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestPeriods(t *testing.T) {
	day := func(n int) value.Date { return value.DayOf(time.Date(2027, 1, n, 0, 0, 0, 0, time.UTC)) }
	rows := []Activation{{Module: "finance", Start: day(5), End: day(7)}, {Module: "finance", Start: day(2), End: day(3)}, {Module: "core", Start: day(1), End: day(10)}}
	for _, tc := range []struct {
		n     int
		state string
		start int
	}{{1, "not_active", 2}, {2, "active", 2}, {3, "active", 2}, {4, "read_only", 5}, {5, "active", 5}, {8, "read_only", 5}} {
		state, a := Select(rows, "finance", day(tc.n))
		if state != tc.state || a == nil || a.Start != day(tc.start) {
			t.Errorf("day %d: got %s %+v, want %s starting %d", tc.n, state, a, tc.state, tc.start)
		}
	}
	if state, a := Select(rows, "exam", day(2)); state != "not_active" || a != nil {
		t.Fatalf("absent module: %s %+v", state, a)
	}
}

type source struct {
	calls int
	rows  []Activation
	err   error
}

func (s *source) Load(context.Context) ([]Activation, error) { s.calls++; return s.rows, s.err }

func TestExpiry(t *testing.T) {
	clock := &value.FixedClock{T: time.Date(2027, 6, 30, 16, 59, 59, 0, time.UTC)}
	day := value.DayOf(clock.Now())
	ctx := tenancy.With(t.Context(), tenancy.Scope{Unit: value.NewID()})
	s := &source{}
	s.rows = []Activation{{Module: "finance", Start: day, End: day}}
	c := *clock
	a := New(s, &c)
	check := func(want string) {
		t.Helper()
		state, err := a.Today(ctx, "finance")
		if err != nil || state != want {
			t.Fatalf("got %s %v want %s", state, err, want)
		}
	}
	check("active")
	c.T = c.T.Add(time.Second)
	check("read_only")
	s.rows = nil
	c.T = c.T.Add(58 * time.Second)
	check("read_only")
	if s.calls != 1 {
		t.Fatal(s.calls)
	}
	c.T = c.T.Add(time.Second)
	check("not_active")
	if s.calls != 2 {
		t.Fatal(s.calls)
	}
	c.T = c.T.Add(time.Minute)
	s.err = errors.New("offline")
	if _, err := a.Today(ctx, "finance"); err == nil {
		t.Fatal("served stale state")
	}
}

func TestConsoleChangeReachesBothInstances(t *testing.T) {
	clock := &value.FixedClock{T: time.Date(2027, 4, 10, 0, 0, 0, 0, time.UTC)}
	today := value.DayOf(clock.Now())
	ctx := tenancy.With(t.Context(), tenancy.Scope{Unit: value.NewID(), Write: true})
	db := &source{rows: []Activation{{Module: "finance", Start: today.AddDays(-30), End: today.AddDays(30)}}}
	instances := []*Access{New(db, clock), New(db, clock)}
	check := func(want string, calls int) {
		t.Helper()
		for _, a := range instances {
			got, err := a.Today(ctx, "finance")
			if err != nil || got != want {
				t.Fatalf("state %s want %s: %v", got, want, err)
			}
		}
		if db.calls != calls {
			t.Fatalf("queries %d want %d", db.calls, calls)
		}
	}
	check("active", 2)
	db.rows = []Activation{{Module: "finance", Start: today.AddDays(-30), End: today.AddDays(-1)}}
	clock.T = clock.T.Add(59 * time.Second)
	check("active", 2)
	clock.T = clock.T.Add(time.Second)
	check("read_only", 4)
}
