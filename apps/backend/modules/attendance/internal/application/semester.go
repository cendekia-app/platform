package application

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/attendance/internal/domain"
)

// Placement is a pupil's time in one class.
type Placement struct {
	Student, Class value.ID
	From, To       value.Date
}

// Term is one semester.
type Term struct {
	ID          value.ID
	Year        string
	Number      int32
	First, Last value.Date
	Closed      bool // the school year has ended for good; only SemesterOn says so
}

// Identity names a pupil on a recap. NIS and NISN are empty when the school has not recorded them.
type Identity struct {
	ID              value.ID
	Name, NIS, NISN string
}

// calendarDays loads what each day of a period says, and reports whether any of them had a confirmed calendar.
func (s *Service) calendarDays(ctx context.Context, first, last value.Date) ([]d.SchoolDay, []Placement, bool, error) {
	placed, err := s.School.Placements(ctx, first, last)
	if err != nil {
		return nil, nil, false, err
	}
	calendar, err := s.School.Calendars(ctx, first, last)
	if err != nil {
		return nil, nil, false, err
	}
	var days []d.SchoolDay
	var term Term
	confirmed := false
	for day := first; !day.After(last); day = day.AddDays(1) {
		cal, err := calendar(day)
		if err != nil {
			return nil, nil, false, err
		}
		confirmed = confirmed || cal.Confirmed
		if !cal.Open(day) {
			days = append(days, d.SchoolDay{Date: day, Unconfirmed: !cal.Confirmed})
			continue
		}
		rosters := rostersOn(day, placed)
		if len(rosters) == 0 {
			continue
		}
		if term.ID == (value.ID{}) || day.Before(term.First) || day.After(term.Last) {
			if term, err = s.School.SemesterOn(ctx, day); errors.Is(err, d.ErrNoSemester) {
				continue
			} else if err != nil {
				return nil, nil, false, err
			}
		}
		days = append(days, d.SchoolDay{Date: day, Semester: term.ID, Open: true, Rosters: rosters})
	}
	return days, placed, confirmed, nil
}

// rostersOn is who each class held on a day.
func rostersOn(day value.Date, placed []Placement) map[value.ID][]value.ID {
	rosters := map[value.ID][]value.ID{}
	for _, p := range placed {
		if !day.Before(p.From) && !day.After(p.To) {
			rosters[p.Class] = append(rosters[p.Class], p.Student)
		}
	}
	return rosters
}

type period struct {
	days      []d.SchoolDay
	latest    map[d.ClassDate]*d.Revision
	placed    []Placement
	confirmed bool
}

func (s *Service) period(ctx context.Context, first, last value.Date) (period, error) {
	days, placed, confirmed, err := s.calendarDays(ctx, first, last)
	if err != nil {
		return period{}, err
	}
	var latest map[d.ClassDate]*d.Revision
	err = s.Store.Within(ctx, false, func(tx Session) error {
		var e error
		latest, e = tx.AllBetween(ctx, first, last)
		return e
	})
	return period{days, latest, placed, confirmed}, err
}

func (s *Service) tally(ctx context.Context, first, last value.Date) (map[value.ID]d.Totals, []Placement, bool, error) {
	p, err := s.period(ctx, first, last)
	if err != nil {
		return nil, nil, false, err
	}
	return d.Tally(p.days, p.latest), p.placed, p.confirmed, nil
}

// Absences counts the days away of a class's pupils from first to last, or to today while the period runs. A pupil who
// changed class keeps the days from both.
func (s *Service) Absences(ctx context.Context, class value.ID, first, last value.Date) (map[value.ID]d.AbsenceRecap, error) {
	out := map[value.ID]d.AbsenceRecap{}
	if today := s.Today(); last.After(today) {
		last = today
	}
	if first.After(last) {
		return out, nil
	}
	totals, placed, _, err := s.tally(ctx, first, last)
	if err != nil {
		return nil, err
	}
	for _, p := range placed {
		t, ok := totals[p.Student]
		if p.Class != class || !ok {
			continue
		}
		out[p.Student] = d.AbsenceRecap{
			Sick: int32(t.Sick), Excused: int32(t.Excused), Unexcused: int32(t.Unexcused), Complete: t.Complete(), //nolint:gosec // days of one period
		}
	}
	return out, nil
}

// PupilTotals is one pupil's semester.
type PupilTotals struct {
	Identity
	d.Totals
}

// Recap is the semester of one class.
type Recap struct {
	Term        Term
	Class       Group
	Through     value.Date
	Pupils      []PupilTotals
	Unconfirmed []RecordedDay
	Names       map[value.ID]string
}

type RecordedDay struct {
	Day   value.Date
	Marks []d.Mark
}

func (s *Service) unconfirmed(ctx context.Context, p period, class value.ID) ([]RecordedDay, error) {
	today := s.Today()
	var days []RecordedDay
	var viewer Actor
	for _, day := range p.days {
		if !day.Unconfirmed || !day.Date.Before(today) {
			continue
		}
		r := p.latest[d.ClassDate{Class: class, Day: day.Date}]
		if r == nil || r.Voided {
			continue
		}
		if viewer == (Actor{}) {
			actor, err := s.School.RecapViewer(ctx)
			if err != nil {
				return nil, err
			}
			viewer = actor
		}
		if !viewer.Principal && !viewer.Operator {
			groups, err := s.School.ReportClasses(ctx, viewer, day.Date, today)
			if err != nil {
				return nil, err
			}
			if !slices.ContainsFunc(groups, func(g Group) bool { return g.ID == class }) {
				continue
			}
		}
		days = append(days, RecordedDay{Day: day.Date, Marks: r.Marks})
	}
	return days, nil
}

// RecapClasses lists the classes whose recap of a semester the caller may read, with the semester and its last day so far.
func (s *Service) RecapClasses(ctx context.Context, semester value.ID) (Term, value.Date, []Group, error) {
	var through value.Date
	actor, err := s.School.RecapViewer(ctx)
	if err != nil {
		return Term{}, through, nil, err
	}
	term, err := s.School.Semester(ctx, semester)
	if err != nil {
		return term, through, nil, err
	}
	today := s.Today()
	through = term.Last
	if through.After(today) {
		through = today
	}
	if through.Before(term.First) {
		return term, through, nil, d.ErrNoSemester
	}
	groups, err := s.School.ReportClasses(ctx, actor, through, today)
	return term, through, groups, err
}

// Semester counts the semester of the pupils whose last class in it is this one, and logs the read before answering.
func (s *Service) Semester(ctx context.Context, semester, class value.ID, purpose string) (Recap, error) {
	var out Recap
	var groups []Group
	var err error
	out.Term, out.Through, groups, err = s.RecapClasses(ctx, semester)
	if err != nil {
		return out, err
	}
	i := slices.IndexFunc(groups, func(g Group) bool { return g.ID == class })
	if i < 0 {
		return out, d.ErrDenied
	}
	out.Class = groups[i]
	p, err := s.period(ctx, out.Term.First, out.Through)
	if err != nil {
		return out, err
	}
	totals := d.Tally(p.days, p.latest)
	cohort := endingIn(class, out.Through, p.placed)
	if purpose == "view" {
		out.Unconfirmed, err = s.unconfirmed(ctx, p, class)
		if err != nil {
			return out, err
		}
	}
	ids := cohort
	inClass := make(map[value.ID]bool, len(ids))
	for _, id := range cohort {
		inClass[id] = true
	}
	for _, day := range out.Unconfirmed {
		for _, mark := range day.Marks {
			if _, known := inClass[mark.Student]; !known {
				ids = append(ids, mark.Student)
				inClass[mark.Student] = false
			}
		}
	}
	people, err := s.School.Identities(ctx, ids)
	if err != nil {
		return out, err
	}
	slices.SortFunc(people, func(a, b Identity) int {
		if n := strings.Compare(a.Name, b.Name); n != 0 {
			return n
		}
		return strings.Compare(a.ID.String(), b.ID.String())
	})
	out.Names = make(map[value.ID]string, len(people))
	for _, person := range people {
		out.Names[person.ID] = person.Name
		if inClass[person.ID] {
			out.Pupils = append(out.Pupils, PupilTotals{Identity: person, Totals: totals[person.ID]})
		}
	}
	return out, s.School.RecapRead(ctx, ids, purpose)
}

// endingIn lists the pupils whose last placement up to a day is that class.
func endingIn(class value.ID, through value.Date, placed []Placement) []value.ID {
	latest := map[value.ID]Placement{}
	for _, p := range placed {
		if old, ok := latest[p.Student]; !p.From.After(through) && (!ok || p.From.After(old.From)) {
			latest[p.Student] = p
		}
	}
	var out []value.ID
	for id, p := range latest {
		if p.Class == class {
			out = append(out, id)
		}
	}
	return out
}

// FoundationUnit is a unit a foundation request may read.
type FoundationUnit struct {
	ID   value.ID
	Name string
}

// Foundation reads the units of a foundation one at a time.
type Foundation interface {
	// EachUnit calls fn under a read of that unit alone.
	EachUnit(ctx context.Context, fn func(ctx context.Context, unit FoundationUnit) error) error
	// Keeps reports whether the unit has the module, and whether it keeps the daily register.
	Keeps(ctx context.Context) (entitled, on bool, err error)
}

// Coverage states of a unit's month.
const (
	Released    = "released"
	Suppressed  = "suppressed"
	Waiting     = "pending"
	Unconfirm   = "unconfirmed"
	RegisterOff = "off"
)

// UnitMonth is how much of a month one unit recorded. Totals are set only when released.
type UnitMonth struct {
	FoundationUnit
	Coverage string
	Totals   d.Totals
}

// Month is one month across a foundation.
type Month struct {
	First, Last, ReleasedOn value.Date
	Units                   []UnitMonth
}

// releaseDay is the day of the next month from which a month's figures show.
const releaseDay = 7

// FoundationMonth counts register coverage per unit. No pupil, class or absence category leaves a unit.
func (s *Service) FoundationMonth(ctx context.Context, first value.Date) (Month, error) {
	out := Month{First: first, Last: value.DateFromUTC(first.MidnightUTC().AddDate(0, 1, -1))}
	out.ReleasedOn = out.Last.AddDays(releaseDay)
	today := s.Today()
	if first.After(today) {
		return out, d.ErrClosed
	}
	err := s.Foundation.EachUnit(ctx, func(ctx context.Context, unit FoundationUnit) error {
		entitled, on, err := s.Foundation.Keeps(ctx)
		if err != nil || !entitled {
			return err
		}
		row := UnitMonth{FoundationUnit: unit, Coverage: Waiting}
		switch {
		case !on:
			row.Coverage = RegisterOff
		case !today.Before(out.ReleasedOn):
			totals, _, confirmed, err := s.tally(ctx, first, out.Last)
			if err != nil {
				return err
			}
			sum, shown := d.Coverage(totals)
			switch {
			case !confirmed:
				row.Coverage = Unconfirm
			case !shown:
				row.Coverage = Suppressed
			default:
				row.Coverage, row.Totals = Released, sum
			}
		}
		out.Units = append(out.Units, row)
		return nil
	})
	slices.SortFunc(out.Units, func(a, b UnitMonth) int { return strings.Compare(a.Name, b.Name) })
	return out, err
}
