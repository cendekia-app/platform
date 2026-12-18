package domain

import (
	"fmt"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Jakarta is the units' calendar zone. Indonesia keeps no daylight saving
// time, so a fixed UTC+7 offset is exact and needs no time zone database.
var Jakarta = time.FixedZone("WIB", 7*60*60)

// Day is a calendar date at midnight UTC. It never carries a time of day.
type Day struct{ t time.Time }

// ParseDay reads a wire date; the zero date is missing. location names the
// field in an error.
func ParseDay(d value.Date, location string) (Day, *FieldError) {
	t, err := time.Parse(time.DateOnly, d.String())
	if err != nil {
		return Day{}, &FieldError{Location: location, Message: "Tanggal harus berformat TTTT-BB-HH"}
	}
	return Day{t: t}, nil
}

// DayOf is the calendar date of instant t in Asia/Jakarta.
func DayOf(t time.Time) Day {
	y, m, d := t.In(Jakarta).Date()
	return Day{t: time.Date(y, m, d, 0, 0, 0, 0, time.UTC)}
}

// DayFromTime is the calendar date of t as stored: a database date arrives at
// midnight UTC, and any time of day is dropped.
func DayFromTime(t time.Time) Day {
	y, m, d := t.UTC().Date()
	return Day{t: time.Date(y, m, d, 0, 0, 0, 0, time.UTC)}
}

// Time is the day at midnight UTC.
func (d Day) Time() time.Time { return d.t }

// Value is the day on the wire, or the zero date for a zero Day. A set Day
// always lies within value.Date's range.
func (d Day) Value() value.Date {
	if d.IsZero() {
		return value.Date{}
	}
	v, err := value.ParseDate(d.t.Format(time.DateOnly))
	if err != nil {
		panic(fmt.Sprintf("people: day %s outside the date range: %v", d.t.Format(time.DateOnly), err))
	}
	return v
}

// IsZero reports whether d was never set.
func (d Day) IsZero() bool { return d.t.IsZero() }

// Before reports whether d is earlier than o.
func (d Day) Before(o Day) bool { return d.t.Before(o.t) }

// After reports whether d is later than o.
func (d Day) After(o Day) bool { return d.t.After(o.t) }

// AddYears moves d by n calendar years; 29 February lands on 1 March.
func (d Day) AddYears(n int) Day { return Day{t: d.t.AddDate(n, 0, 0)} }

func (d Day) String() string { return d.t.Format(time.DateOnly) }
