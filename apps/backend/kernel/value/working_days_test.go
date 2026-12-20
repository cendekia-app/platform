package value

import (
	"testing"
	"time"
)

func TestSupportCalendar(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		fri, tue      string
		minutes, days int32
	}{
		{"2026-05-29", "2026-06-02", 60, 1},
		{"2027-03-05", "2027-03-09", 30, 1},
		{"2027-05-14", "2027-05-18", 30, 1},
		{"2027-02-12", "2027-02-16", 540, 2},
	} {
		a, err := ParseDate(tc.fri)
		if err != nil {
			t.Fatal(err)
		}
		b, err := ParseDate(tc.tue)
		if err != nil {
			t.Fatal(err)
		}
		if n := WorkingDaysBetween(a, b); n != tc.days {
			t.Errorf("%s: %d days", a, n)
		}
		from := a.MidnightUTC().Add(8*time.Hour + 30*time.Minute)
		until := b.MidnightUTC().Add(90 * time.Minute)
		if n := WorkingMinutesBetween(from, until, 8*time.Hour, 16*time.Hour); n != tc.minutes {
			t.Errorf("%s: %d minutes", a, n)
		}
	}
	d := DayOf(time.Date(2028, 1, 1, 0, 0, 0, 0, time.UTC))
	if WorkingDaysBetween(d, d.AddDays(1)) != -1 {
		t.Fatal("missing calendar accepted")
	}
}
