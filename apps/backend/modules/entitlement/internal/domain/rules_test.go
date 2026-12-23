package domain

import (
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func mustDate(t *testing.T, s string) value.Date {
	t.Helper()
	d, err := value.ParseDate(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestCheckDateEdit(t *testing.T) {
	t.Parallel()
	today := mustDate(t, "2027-01-10")
	pastStart := mustDate(t, "2026-12-15")
	futureStart := mustDate(t, "2027-01-20")
	curEnd := mustDate(t, "2027-06-30")

	for _, tc := range []struct {
		name      string
		curS      value.Date
		curE      value.Date
		nextS     value.Date
		nextE     value.Date
		wantError error
	}{
		{"change started start date", pastStart, curEnd, mustDate(t, "2026-12-20"), curEnd, ErrStartDatePassed},
		{"change today start date", today, curEnd, futureStart, curEnd, ErrStartDatePassed},
		{"end before yesterday", pastStart, curEnd, pastStart, mustDate(t, "2027-01-08"), ErrEndDateInPast},
		{"end yesterday allowed", pastStart, curEnd, pastStart, mustDate(t, "2027-01-09"), nil},
		{"extend end allowed", pastStart, curEnd, pastStart, mustDate(t, "2027-12-14"), nil},
		{"move future start allowed", futureStart, curEnd, mustDate(t, "2027-01-25"), curEnd, nil},
		{"end before start rejected", futureStart, curEnd, futureStart, mustDate(t, "2027-01-19"), ErrInvalidDateRange},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := CheckDateEdit(tc.curS, tc.curE, tc.nextS, tc.nextE, today)
			if !errors.Is(err, tc.wantError) {
				t.Fatalf("got %v, want %v", err, tc.wantError)
			}
		})
	}
}

func TestCoversRange(t *testing.T) {
	t.Parallel()
	d := func(s string) value.Date { return mustDate(t, s) }
	for _, tc := range []struct {
		name  string
		spans []DateRange
		start string
		end   string
		want  bool
	}{
		{"empty", nil, "2027-01-04", "2027-01-10", false},
		{"starts too late", []DateRange{{d("2027-01-11"), d("2027-06-30")}}, "2027-01-04", "2027-06-30", false},
		{"exact single span", []DateRange{{d("2027-01-04"), d("2027-06-30")}}, "2027-01-04", "2027-06-30", true},
		{"contiguous split spans", []DateRange{{d("2027-01-11"), d("2027-06-30")}, {d("2027-01-04"), d("2027-01-10")}}, "2027-01-04", "2027-06-30", true},
		{"one day gap fails", []DateRange{{d("2027-01-04"), d("2027-01-09")}, {d("2027-01-11"), d("2027-06-30")}}, "2027-01-04", "2027-06-30", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := CoversRange(tc.spans, d(tc.start), d(tc.end)); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestActivationState(t *testing.T) {
	t.Parallel()
	s, e := mustDate(t, "2027-01-04"), mustDate(t, "2027-06-30")
	if got := ActivationState(s, e, mustDate(t, "2027-01-03")); got != "not_active" {
		t.Fatalf("before start: %s", got)
	}
	if got := ActivationState(s, e, s); got != "active" {
		t.Fatalf("on start: %s", got)
	}
	if got := ActivationState(s, e, e); got != "active" {
		t.Fatalf("on end: %s", got)
	}
	if got := ActivationState(s, e, mustDate(t, "2027-07-01")); got != "read_only" {
		t.Fatalf("after end: %s", got)
	}
}
