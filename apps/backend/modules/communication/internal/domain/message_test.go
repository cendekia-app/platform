package domain

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func officeHours(zone string) Hours {
	offset := map[string]int{"WIB": 7, "WIT": 9}[zone]
	return Hours{Days: []int32{1, 2, 3, 4, 5}, Open: 7 * 60, Close: 16 * 60, Zone: time.FixedZone(zone, offset*3600)}
}

// AC-007 of spec 0037. 2027-01-08 is a Friday.
func TestNextOpening(t *testing.T) {
	t.Parallel()
	closed := officeHours("WIB")
	monday, err := value.ParseDate("2027-01-11")
	if err != nil {
		t.Fatal(err)
	}
	closed.Closed = []value.Date{monday}
	never := officeHours("WIB")
	never.Days = nil
	backwards := officeHours("WIB")
	backwards.Close = backwards.Open
	for name, c := range map[string]struct {
		hours Hours
		at    string
		want  string // empty for no opening
	}{
		"open now":              {officeHours("WIB"), "2027-01-08T10:00:00+07:00", "2027-01-08T10:00:00+07:00"},
		"opening minute counts": {officeHours("WIB"), "2027-01-08T07:00:00+07:00", "2027-01-08T07:00:00+07:00"},
		"before opening":        {officeHours("WIB"), "2027-01-08T05:30:00+07:00", "2027-01-08T07:00:00+07:00"},
		"closing minute waits":  {officeHours("WIB"), "2027-01-08T16:00:00+07:00", "2027-01-11T07:00:00+07:00"},
		"over a closed Monday":  {closed, "2027-01-09T10:00:00+07:00", "2027-01-12T07:00:00+07:00"},
		"in the unit's zone":    {officeHours("WIT"), "2027-01-08T14:30:00+07:00", "2027-01-11T07:00:00+09:00"},
		"no service day":        {never, "2027-01-08T10:00:00+07:00", ""},
		"closes at opening":     {backwards, "2027-01-08T10:00:00+07:00", ""},
	} {
		at, err := time.Parse(time.RFC3339, c.at)
		if err != nil {
			t.Fatal(err)
		}
		got, err := c.hours.Next(at)
		if c.want == "" {
			if !errors.Is(err, ErrNoOpening) {
				t.Errorf("%s: %v, %v", name, got, err)
			}
			continue
		}
		if want, _ := time.Parse(time.RFC3339, c.want); err != nil || !got.Equal(want) {
			t.Errorf("%s: %v, %v; want %s", name, got, err, c.want)
		}
	}
}

func TestCleanMessage(t *testing.T) {
	t.Parallel()
	if got, err := CleanMessage("  Izin bertanya,\nBu\u202e\u0000 "); err != nil || got != "Izin bertanya,\nBu" {
		t.Errorf("cleaned to %q, %v", got, err)
	}
	var field *FieldError
	for _, bad := range []string{" \n ", strings.Repeat("é", longestMessage+1)} {
		if _, err := CleanMessage(bad); !errors.As(err, &field) {
			t.Errorf("%d characters pass", len(bad))
		}
	}
}
