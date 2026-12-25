package domain

import (
	"errors"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var day = value.DayOf(time.Date(2027, 2, 10, 5, 0, 0, 0, time.UTC))

func TestLending(t *testing.T) {
	pupils := StartingRules().Pupils
	for name, c := range map[string]struct {
		s    Standing
		want error
	}{
		"room":  {Standing{Out: 1}, nil},
		"full":  {Standing{Out: 2}, ErrLimit},
		"late":  {Standing{Out: 1, Late: 1}, ErrHasLateBook},
		"above": {Standing{Out: 9}, ErrLimit},
	} {
		if err := pupils.MayBorrow(c.s); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %v", name, err, c.want)
		}
	}
	if due, err := pupils.Due(day, value.Date{}); err != nil || due != day.AddDays(7) {
		t.Errorf("due = %v, %v", due, err)
	}
	for _, wrong := range []value.Date{day.AddDays(-1), day.AddDays(401)} {
		if _, err := pupils.Due(day, wrong); err == nil {
			t.Errorf("due date %v accepted", wrong)
		}
	}
}

func TestRenew(t *testing.T) {
	a := Allowance{Books: 2, Days: 7, Renewals: 1}
	loan := Loan{DueOn: day.AddDays(1)}
	next, err := loan.Renew(a, day)
	if err != nil || next.DueOn != day.AddDays(7) || next.Renewals != 1 {
		t.Fatalf("renewed = %+v, %v", next, err)
	}
	for name, l := range map[string]Loan{
		"twice":  next,
		"late":   {DueOn: day.AddDays(-1)},
		"ended":  {DueOn: day, Outcome: Returned},
		"longer": {DueOn: day.AddDays(120)},
	} {
		if _, err := l.Renew(a, day); !errors.Is(err, ErrNoRenewal) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestCode(t *testing.T) {
	for _, c := range [][2]string{{" b000001 ", "B000001"}, {"12/SMP-3.4", "12/SMP-3.4"}} {
		if got, ok := Code(c[0]); !ok || got != c[1] {
			t.Errorf("%q = %q, %v", c[0], got, ok)
		}
	}
	for _, raw := range []string{"", "A B", "=1+1", "-1", "<b>"} {
		if _, ok := Code(raw); ok {
			t.Errorf("%q accepted", raw)
		}
	}
}
