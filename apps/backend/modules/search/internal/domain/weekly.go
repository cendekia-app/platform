// Package domain defines weekly attendance thresholds and follow-up work.
package domain

import (
	"errors"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var (
	ErrDenied  = errors.New("search: staff access denied")
	ErrMissing = errors.New("search: record unavailable")
	ErrChanged = errors.New("search: rule version changed")
	ErrInvalid = errors.New("search: invalid threshold")
)

type Rule struct {
	Kind          string
	Days, Version int32
	Enabled       bool
	Changed       time.Time
}

func (r Rule) Valid() bool {
	return (r.Kind == "alpa" || r.Kind == "late") && r.Days >= 1 && r.Days <= 7 && r.Version >= 0
}

type Mark struct {
	Class, Student value.ID
	Day            value.Date
	Status         string
	Late           bool
}

func (m Mark) matches(kind string) bool {
	if kind == "late" {
		return m.Status == "hadir" && m.Late
	}
	return m.Status == "alpa"
}

type Task struct {
	ID, Class, Student value.ID
	Week, Day          value.Date
	Kind               string
	Days, Observed     int32
	Done               bool
	Name, ClassName    string
}

func Monday(day value.Date) value.Date {
	return day.AddDays(-((int(day.Weekday()) + 6) % 7))
}

// Crossings counts distinct days in a class. Marks arrive in date order,
// including days before the preview window in its first week. The first
// class that reaches the threshold wins even if a pupil later transfers.
func (r Rule) Crossings(marks []Mark, first value.Date) []Task {
	if !r.Valid() {
		return nil
	}
	type week struct {
		student value.ID
		monday  value.Date
	}
	type group struct {
		week
		class value.ID
	}
	type tally struct {
		last value.Date
		days int32
	}
	counts := map[group]tally{}
	fired := map[week]bool{}
	out := []Task{}
	for _, m := range marks {
		if !m.matches(r.Kind) {
			continue
		}
		w := week{m.Student, Monday(m.Day)}
		k := group{w, m.Class}
		c := counts[k]
		if c.last == m.Day {
			continue
		}
		c.days++
		c.last = m.Day
		counts[k] = c
		if c.days != r.Days || fired[w] {
			continue
		}
		fired[w] = true
		if !m.Day.Before(first) {
			out = append(out, Task{Class: m.Class, Student: m.Student, Week: w.monday, Day: m.Day, Kind: r.Kind, Days: r.Days})
		}
	}
	for i, t := range out {
		out[i].Observed = counts[group{week{t.Student, t.Week}, t.Class}].days
	}
	return out
}
