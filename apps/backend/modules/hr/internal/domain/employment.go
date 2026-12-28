package domain

import (
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Employment is on what terms somebody works at the school. Version zero means that nobody filled it in.
type Employment struct {
	Staff     value.ID
	Status    string     // permanent | contract | honorary | civil_servant
	JoinedOn  value.Date // zero when unknown
	Education string     // empty when unknown
	Certified bool       // holds an educator certificate
	Version   int32
}

// Kinds of paper somebody works under.
const (
	Agreement = "contract" // a fixed-term contract, which always ends
	Decree    = "decree"   // an appointment by the foundation, which may run on
)

// Paper is a contract or a decree.
type Paper struct {
	ID, Staff        value.ID
	Kind             string
	Number, Duty     string
	StartsOn, EndsOn value.Date // EndsOn is zero for a decree that runs on
	EndedOn          value.Date // zero unless it ended early
	EndReason        string
	Version          int32
}

// The longest a fixed-term contract may last, with its extensions (PP 35/2021, articles 6 and 8).
const longestYears = 5

// yearsOn is the same day some years later.
func yearsOn(d value.Date, years int) value.Date { return monthsOn(d, 12*years) }

// monthsOn is the same day some months later. A day that month lacks becomes the first of the next month.
func monthsOn(d value.Date, months int) value.Date {
	return value.DateFromUTC(d.MidnightUTC().AddDate(0, months, 0))
}

// daysFrom counts both days.
func daysFrom(first, last value.Date) int {
	return int(last.MidnightUTC().Sub(first.MidnightUTC())/(24*time.Hour)) + 1
}

// Clean trims the texts and checks the days of a paper.
func (p Paper) Clean() (Paper, error) {
	p.Number, p.Duty = strings.TrimSpace(p.Number), strings.TrimSpace(p.Duty)
	switch {
	case p.Kind == Agreement && p.EndsOn.IsZero():
		return p, &FieldError{"body.endsOn", "Isi hari terakhir kontrak"}
	case !p.EndsOn.IsZero() && p.EndsOn.Before(p.StartsOn):
		return p, &FieldError{"body.endsOn", "Hari terakhir harus setelah hari pertama"}
	case p.Kind == Agreement && !p.EndsOn.Before(yearsOn(p.StartsOn, longestYears)):
		return p, ErrTooLong
	}
	return p, nil
}

// LastDay is the last day the paper covers, zero when it runs on.
func (p Paper) LastDay() value.Date {
	if !p.EndedOn.IsZero() {
		return p.EndedOn
	}
	return p.EndsOn
}

// covers tells whether a paper is in force on a day.
func (p Paper) covers(day value.Date) bool {
	last := p.LastDay()
	return !day.Before(p.StartsOn) && (last.IsZero() || !day.After(last))
}

// Fits refuses a contract on days that another contract of the same person covers. A decree may stand beside a contract.
func (p Paper) Fits(others []Paper) error {
	for _, o := range others {
		if o.ID == p.ID || o.Kind != p.Kind {
			continue
		}
		if o.covers(p.StartsOn) || p.covers(o.StartsOn) {
			return ErrPaperOverlap
		}
	}
	return nil
}

// End closes a paper before its last day.
func (p Paper) End(on value.Date, reason string) (Paper, error) {
	reason = strings.TrimSpace(reason)
	switch {
	case !p.EndedOn.IsZero():
		return p, ErrPaperEnded
	case on.Before(p.StartsOn) || (!p.EndsOn.IsZero() && on.After(p.EndsOn)):
		return p, &FieldError{"body.endedOn", "Pilih hari selama kontrak berlaku"}
	case reason == "":
		return p, &FieldError{"body.reason", "Isi alasannya"}
	}
	p.EndedOn, p.EndReason = on, reason
	return p, nil
}

// OverLimit tells that the contracts of one person add up to more than the law allows for one of them.
func OverLimit(papers []Paper) bool {
	days, first := 0, value.Date{}
	for _, p := range papers {
		if p.Kind != Agreement {
			continue
		}
		days += daysFrom(p.StartsOn, p.LastDay())
		if first.IsZero() || p.StartsOn.Before(first) {
			first = p.StartsOn
		}
	}
	return days > 0 && days >= daysFrom(first, yearsOn(first, longestYears))
}

// What the office should look at.
const (
	EndsSoon = "ends-soon" // the paper in force ends within the notice and nothing follows
	Lapsed   = "lapsed"    // the last paper ended and nothing followed
)

const noticeDays = 60

// Standing is the paper in force on a day, with what the office should look at. Of two in force the later one counts.
func Standing(papers []Paper, today value.Date) (Paper, string) {
	var now Paper
	followed := false
	for _, p := range papers {
		if p.StartsOn.After(today) {
			followed = true
		}
		if p.covers(today) && (now.Version == 0 || later(p, now)) {
			now = p
		}
	}
	switch {
	case followed || len(papers) == 0:
		return now, ""
	case now.Version == 0:
		return now, Lapsed
	case !now.LastDay().IsZero() && now.LastDay().Before(today.AddDays(noticeDays+1)):
		return now, EndsSoon
	}
	return now, ""
}

// later tells whether p covers more of the future than q.
func later(p, q Paper) bool {
	a, b := p.LastDay(), q.LastDay()
	return !b.IsZero() && (a.IsZero() || a.After(b))
}
