package domain

import (
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func on(t *testing.T, s string) value.Date {
	t.Helper()
	d, err := value.ParseDate(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestYearOfTheBooks(t *testing.T) {
	b := Book{FirstMonth: 7}
	from, to := b.Year(2026)
	if from.String() != "2026-07-01" || to.String() != "2027-06-30" {
		t.Errorf("year 2026 runs from %s to %s", from, to)
	}
	for day, want := range map[string]int{"2026-06-30": 2025, "2026-07-01": 2026, "2027-06-30": 2026} {
		if got := b.YearOf(on(t, day)); got != want {
			t.Errorf("%s is in year %d, want %d", day, got, want)
		}
	}
	if from, to = (Book{FirstMonth: 1}).Year(2028); from.String() != "2028-01-01" || to.String() != "2028-12-31" {
		t.Errorf("year 2028 runs from %s to %s", from, to)
	}
}

func TestMonthsCloseInOrder(t *testing.T) {
	b, err := NewBook(1, on(t, "2026-12-01"), on(t, "2027-02-12"))
	if err != nil {
		t.Fatal(err)
	}
	today, unlocked := on(t, "2027-02-12"), on(t, "2026-12-07")
	var field *FieldError
	var open *DayOpenError
	if err := b.Close(on(t, "2027-01-31"), today, nil); !errors.As(err, &field) {
		t.Errorf("January before December: %v", err)
	}
	if err := b.Close(on(t, "2026-12-31"), today, &unlocked); !errors.As(err, &open) || open.Day != unlocked {
		t.Errorf("a day finance may change: %v", err)
	}
	for _, month := range []string{"2026-12-31", "2027-01-31"} {
		if err := b.Close(on(t, month), today, nil); err != nil {
			t.Errorf("close %s: %v", month, err)
		}
	}
	if err := b.Close(on(t, "2027-01-31"), today, nil); !errors.Is(err, ErrMonthClosed) {
		t.Errorf("close twice: %v", err)
	}
	if err := b.Close(on(t, "2027-02-28"), today, nil); !errors.Is(err, ErrMonthNotEnded) {
		t.Errorf("a running month: %v", err)
	}
	if b.Open(on(t, "2027-01-31")) || !b.Open(on(t, "2027-02-01")) {
		t.Error("the closed months are wrong")
	}
	if err := b.Reopen("Nota susulan"); err != nil || b.ClosedThrough.String() != "2026-12-31" {
		t.Errorf("reopen: %v, closed through %v", err, b.ClosedThrough)
	}
	if err := b.Reopen("Nota susulan"); err != nil || b.ClosedThrough != nil {
		t.Errorf("reopen the first month: %v, closed through %v", err, b.ClosedThrough)
	}
	if err := b.Reopen("Nota susulan"); !errors.Is(err, ErrMonthOpen) || b.Version != 5 {
		t.Errorf("nothing closed: %v at version %d", err, b.Version)
	}
}

func TestNewBook(t *testing.T) {
	today := on(t, "2027-02-12")
	for _, tc := range []struct {
		month int32
		since string
	}{{2, "2027-01-01"}, {1, "2027-01-02"}, {1, "2027-03-01"}, {7, "1999-07-01"}} {
		var field *FieldError
		if _, err := NewBook(tc.month, on(t, tc.since), today); !errors.As(err, &field) {
			t.Errorf("%d from %s: %v", tc.month, tc.since, err)
		}
	}
}

func TestPeriod(t *testing.T) {
	b := Book{FirstMonth: 7, Since: on(t, "2026-09-01")}
	from, to, err := b.Period(on(t, "2026-07-01"), on(t, "2027-06-30"))
	if err != nil || from != b.Since || to.String() != "2027-06-30" {
		t.Errorf("the first year = %s to %s, %v", from, to, err)
	}
	for _, bad := range [][2]string{{"2027-06-01", "2027-07-31"}, {"2026-10-02", "2026-10-01"}, {"2026-07-01", "2026-08-31"}} {
		if _, _, err := b.Period(on(t, bad[0]), on(t, bad[1])); !errors.Is(err, ErrPeriod) {
			t.Errorf("%v: %v", bad, err)
		}
	}
}
