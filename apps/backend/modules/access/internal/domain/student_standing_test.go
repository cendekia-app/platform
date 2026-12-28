package domain

import (
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestStandingOf(t *testing.T) {
	day := func(s string) value.Date {
		if s == "" {
			return value.Date{}
		}
		d, err := value.ParseDate(s)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	for _, tc := range []struct {
		name, born, today string
		active, consented bool
		want              StudentStanding
	}{
		{"child with consent", "2016-05-12", "2027-01-11", true, true, StudentReady},
		{"child without consent", "2016-05-12", "2027-01-11", true, false, ConsentMissing},
		{"day before 18", "2009-01-12", "2027-01-11", true, false, ConsentMissing},
		{"18th birthday", "2009-01-11", "2027-01-11", true, false, StudentReady},
		{"leap day, 28 February", "2008-02-29", "2026-02-28", true, false, ConsentMissing},
		{"leap day, 1 March", "2008-02-29", "2026-03-01", true, false, StudentReady},
		{"unknown date", "", "2027-01-11", true, false, ConsentMissing},
		{"left with consent", "2016-05-12", "2027-01-11", false, true, StudentLeft},
	} {
		if got := StandingOf(tc.active, tc.consented, day(tc.born), day(tc.today)); got != tc.want {
			t.Errorf("%s: %s, want %s", tc.name, got, tc.want)
		}
	}
}
