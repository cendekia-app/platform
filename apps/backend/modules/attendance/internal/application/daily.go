// Package application coordinates authorised class snapshots and whole-register edits.
package application

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/attendance/internal/domain"
)

type Actor struct {
	ID, Staff value.ID
	Principal bool
	Operator  bool // reads the semester recap of every class, and nothing else here
}
type Group struct {
	ID   value.ID
	Name string
}
type School interface {
	Viewer(ctx context.Context) (Actor, error)
	// RecapViewer is Viewer, and also lets in an operator, who has no part in the registers themselves.
	RecapViewer(ctx context.Context) (Actor, error)
	Classes(ctx context.Context, viewer Actor, on, today value.Date) (value.ID, []Group, error)
	ReportClasses(ctx context.Context, viewer Actor, on, today value.Date) ([]Group, error)
	Pupils(ctx context.Context, group value.ID, on value.Date) ([]value.ID, error)
	Names(ctx context.Context, ids []value.ID) ([]Group, error)
	Calendar(ctx context.Context, on value.Date) (d.Calendar, error)
	// Calendars is Calendar for every day of a period, read at once.
	Calendars(ctx context.Context, first, last value.Date) (func(value.Date) (d.Calendar, error), error)
	TakesLeave(ctx context.Context) (bool, error)
	// LeavesRead logs that the caller read the reasons given for these pupils.
	LeavesRead(ctx context.Context, students []value.ID) error
	// Placements returns who was in which class on which days of a period.
	Placements(ctx context.Context, first, last value.Date) ([]Placement, error)
	// SemesterOn is the semester that covers a day, also in a closed year; ErrNoSemester when none does.
	SemesterOn(ctx context.Context, day value.Date) (Term, error)
	// Semester returns ErrNoSemester for a semester the unit does not have.
	Semester(ctx context.Context, id value.ID) (Term, error)
	Identities(ctx context.Context, students []value.ID) ([]Identity, error)
	// RecapRead logs who read, or downloaded, the recap of these pupils.
	RecapRead(ctx context.Context, students []value.ID, purpose string) error
	ClassName(ctx context.Context, class value.ID) (string, error)
	StaffNames(ctx context.Context, staff []value.ID) (map[value.ID]string, error)
	// CallerStaff is the staff record of the signed-in account, zero without one.
	CallerStaff(ctx context.Context) (value.ID, error)
}
type Command struct {
	Class, Register    value.ID
	Day                value.Date
	Previous           int32
	Basis, Key, Reason string
	Marks              []d.Mark
}
type Entry struct {
	Command
	Actor       Actor
	Revision    d.Revision
	Semester    value.ID
	Fingerprint string
	Late        bool // a principal's first entry after the routine window
}
type Session interface {
	Latest(context.Context, value.ID, value.Date) (*d.Revision, error)
	OnDay(context.Context, value.Date) (map[value.ID]*d.Revision, error)
	Between(ctx context.Context, class value.ID, first, last value.Date) (map[value.Date]*d.Revision, error)
	// LastDay is the last day in the period with a register of any class, or nil.
	LastDay(ctx context.Context, first, last value.Date) (*value.Date, error)
	Replay(context.Context, value.ID, string, string) (*d.Revision, error)
	Append(context.Context, Entry) error
	// AllBetween returns the latest register of every class and day in a period.
	AllBetween(ctx context.Context, first, last value.Date) (map[d.ClassDate]*d.Revision, error)
	// Request locks and returns one request, or nil.
	Request(ctx context.Context, id value.ID) (*d.Request, error)
	RequestByKey(ctx context.Context, maker value.ID, key string) (*d.Request, error)
	// PendingRequest is the request that waits for a register, or nil.
	PendingRequest(ctx context.Context, register value.ID) (*d.Request, error)
	// PendingRegisters are the registers that have a request waiting.
	PendingRegisters(ctx context.Context) (map[value.ID]bool, error)
	Requests(ctx context.Context, f RequestFilter) ([]d.Request, error)
	CreateRequest(ctx context.Context, r d.Request, actor Actor) error
	DecideRequest(ctx context.Context, r d.Request, actor Actor) error
	// Leaves returns the notices about these pupils that end on or after from, newest first, without cancelled ones.
	Leaves(ctx context.Context, students []value.ID, from value.Date) ([]d.Leave, error)
	// LeavesOn returns the newest active notice for each pupil on day.
	LeavesOn(ctx context.Context, students []value.ID, day value.Date) ([]d.Leave, error)
}
type Store interface {
	Within(context.Context, bool, func(Session) error) error
}
type Service struct {
	School     School
	Foundation Foundation
	Store      Store
	Clock      value.Clock
}
type Preview struct {
	Facts    d.Facts
	Names    []Group
	Accepted *d.Revision
	Leaves   map[value.ID]d.Leave // what guardians said about the day, by pupil
	Stale    bool
	Editable bool        // this person may enter or correct the register now
	SetAside *d.Revision // held or voided, shown for review
	Departed []Identity  // marked in the set-aside register, and no longer in the class
	Pending  *RequestView
	Through  value.Date // the last day of the routine window
}

// Day is the state of the school calendar on one date.
type Day string

const (
	SchoolDay   Day = "open"
	NotSchool   Day = "closed"
	Unconfirmed Day = "unconfirmed"
)

// ClassDay is one class and, once submitted, its accepted marks for the day.
type ClassDay struct {
	Group
	Accepted *d.Revision
}

// Overview is what a person may open on one day.
type Overview struct {
	Day     Day
	Classes []ClassDay
}

func (s *Service) Today() value.Date { return value.DayOf(s.Clock.Now()) }

// Classes lists the classes the caller may open on a day and which already have a register.
func (s *Service) Classes(ctx context.Context, on value.Date) (Overview, error) {
	out := Overview{Day: NotSchool}
	actor, err := s.School.Viewer(ctx)
	if err != nil {
		return out, err
	}
	if on.After(s.Today()) {
		return out, d.ErrClosed
	}
	_, groups, err := s.School.Classes(ctx, actor, on, s.Today())
	if err != nil {
		return out, err
	}
	cal, err := s.School.Calendar(ctx, on)
	if err != nil {
		return out, err
	}
	switch {
	case !cal.Confirmed:
		out.Day = Unconfirmed
	case cal.Open(on):
		out.Day = SchoolDay
	}
	var accepted map[value.ID]*d.Revision
	err = s.Store.Within(ctx, false, func(tx Session) error {
		var e error
		accepted, e = tx.OnDay(ctx, on)
		return e
	})
	if err != nil {
		return out, err
	}
	out.Classes = make([]ClassDay, 0, len(groups))
	for _, g := range groups {
		day := ClassDay{Group: g, Accepted: accepted[g.ID]}
		if day.Accepted != nil && day.Accepted.Voided {
			day.Accepted = nil
		}
		out.Classes = append(out.Classes, day)
	}
	return out, nil
}

func (s *Service) facts(ctx context.Context, actor Actor, class value.ID, day, today value.Date) (d.Facts, d.Calendar, error) {
	f := d.Facts{Class: class, Day: day}
	var cal d.Calendar
	if day.IsZero() || day.After(today) {
		return f, cal, d.ErrClosed
	}
	semester, groups, err := s.School.Classes(ctx, actor, day, today)
	if err != nil {
		return f, cal, err
	}
	if !slices.ContainsFunc(groups, func(g Group) bool { return g.ID == class }) {
		return f, cal, d.ErrDenied
	}
	f.Semester = semester
	cal, err = s.School.Calendar(ctx, day)
	if err != nil {
		return f, cal, err
	}
	if !cal.Confirmed {
		return f, cal, d.ErrCalendar
	}
	f.Open = cal.Open(day)
	f.Pupils, err = s.School.Pupils(ctx, class, day)
	if len(f.Pupils) > 200 {
		return f, cal, d.ErrLimit
	}
	return f, cal, err
}

func (s *Service) deadline(ctx context.Context, cal d.Calendar, from value.Date) (value.Date, error) {
	return cal.Deadline(from, func(day value.Date) (d.Calendar, error) {
		return s.School.Calendar(ctx, day)
	})
}

// Preview returns the dated roster and the marks already accepted for it.
func (s *Service) Preview(ctx context.Context, class value.ID, day value.Date) (Preview, error) {
	var p Preview
	actor, err := s.School.Viewer(ctx)
	if err != nil {
		return p, err
	}
	today := s.Today()
	var cal d.Calendar
	p.Facts, cal, err = s.facts(ctx, actor, class, day, today)
	if err != nil {
		return p, err
	}
	p.Names, err = s.School.Names(ctx, p.Facts.Pupils)
	if err != nil {
		return p, err
	}
	if p.Leaves, err = s.leavesOn(ctx, p.Facts.Pupils, day); err != nil {
		return p, err
	}
	if err = s.standing(ctx, actor, &p); err != nil {
		return p, err
	}
	if p.Accepted != nil {
		p.Through = p.Accepted.Deadline
	} else {
		p.Through, err = s.deadline(ctx, cal, day)
	}
	if err != nil {
		return p, err
	}
	p.Departed, err = s.departed(ctx, actor, p)
	inTime := !today.After(p.Through) || p.Accepted == nil && actor.Principal
	p.Editable = p.Facts.Open && p.SetAside == nil && len(p.Facts.Pupils) > 0 && inTime
	return p, err
}

// departed names the pupils a set-aside register marks who are no longer in the class on that day.
func (s *Service) departed(ctx context.Context, actor Actor, p Preview) ([]Identity, error) {
	if !actor.Principal || p.SetAside == nil || p.Pending == nil || p.Pending.Kind != d.Rebase {
		return nil, nil
	}
	var gone []value.ID
	for _, mark := range p.SetAside.Marks {
		if !slices.Contains(p.Facts.Pupils, mark.Student) {
			gone = append(gone, mark.Student)
		}
	}
	return s.School.Identities(ctx, gone)
}

// standing fills in the register of the previewed class and day, and the request waiting on it.
func (s *Service) standing(ctx context.Context, actor Actor, p *Preview) error {
	var pending *d.Request
	err := s.Store.Within(ctx, false, func(tx Session) error {
		r, e := tx.Latest(ctx, p.Facts.Class, p.Facts.Day)
		if e != nil || r == nil {
			return e
		}
		p.Stale = r.Held(p.Facts)
		if p.Stale || r.Voided {
			p.SetAside = r
		} else {
			p.Accepted = r
		}
		pending, e = tx.PendingRequest(ctx, r.ID)
		return e
	})
	if err != nil || pending == nil {
		return err
	}
	views, err := s.views(ctx, actor, []d.Request{*pending})
	if err != nil {
		return err
	}
	p.Pending = &views[0]
	return nil
}

type Receipt struct {
	Revision d.Revision
	Replay   bool
}

// Submit records a whole class at once, or replays the answer an earlier attempt with the same key received.
func (s *Service) Submit(ctx context.Context, c Command) (Receipt, error) {
	var out Receipt
	body, err := json.Marshal(c)
	if err != nil {
		return out, fmt.Errorf("encode attendance request: %w", err)
	}
	sum := sha256.Sum256(body)
	hash := hex.EncodeToString(sum[:])
	err = s.Store.Within(ctx, true, func(tx Session) error {
		actor, e := s.School.Viewer(ctx)
		if e != nil {
			return e
		}
		now := s.Clock.Now()
		today := value.DayOf(now)
		f, cal, e := s.facts(ctx, actor, c.Class, c.Day, today)
		if e != nil {
			return e
		}
		old, e := tx.Replay(ctx, actor.ID, c.Key, hash)
		if e != nil {
			return e
		}
		if old != nil {
			out = Receipt{*old, true}
			return nil
		}
		if c.Basis != f.Basis() {
			return d.ErrChanged
		}
		if e = f.Validate(c.Marks); e != nil {
			return e
		}
		current, e := tx.Latest(ctx, c.Class, c.Day)
		if e != nil {
			return e
		}
		next, late, e := s.advance(ctx, c, current, cal, now, actor.Principal)
		if e != nil {
			return e
		}
		out.Revision = next
		return tx.Append(ctx, Entry{Command: c, Actor: actor, Revision: next, Semester: f.Semester, Fingerprint: hash, Late: late})
	})
	if err != nil {
		return Receipt{}, err
	}
	return out, nil
}

// advance builds the next revision, and reports a principal's first entry made after the routine window.
func (s *Service) advance(ctx context.Context, c Command, current *d.Revision, cal d.Calendar, now time.Time, principal bool) (d.Revision, bool, error) {
	today := value.DayOf(now)
	next := d.Revision{At: now, Marks: c.Marks, Basis: c.Basis, Version: 1}
	if c.Register == (value.ID{}) {
		return s.first(ctx, c, next, current, cal, today, principal)
	}
	if current == nil || current.ID != c.Register {
		return next, false, d.ErrDenied
	}
	if current.Version != c.Previous {
		return next, false, d.ErrVersion
	}
	if current.Voided || current.Basis != c.Basis {
		return next, false, d.ErrChanged
	}
	if today.After(current.Deadline) {
		return next, false, d.ErrWindow
	}
	switch c.Reason {
	case "entry_error", "guardian_confirmation", "reviewed_evidence":
	default:
		return next, false, d.ErrInvalid
	}
	next.ID = current.ID
	next.Version = current.Version + 1
	next.Deadline = current.Deadline
	return next, false, nil
}

func (s *Service) first(ctx context.Context, c Command, next d.Revision, current *d.Revision, cal d.Calendar, today value.Date, principal bool) (d.Revision, bool, error) {
	if current != nil {
		return next, false, d.ErrExists
	}
	routine, err := s.deadline(ctx, cal, c.Day)
	if err != nil {
		return next, false, err
	}
	late := today.After(routine)
	if late && !principal {
		return next, false, d.ErrWindow
	}
	next.ID = value.NewID()
	next.Deadline = routine
	if today != c.Day {
		next.Deadline, err = s.deadline(ctx, cal, today)
	}
	return next, late, err
}

// Month counts expected pupil-days, never treating a missing register as an absence.
func (s *Service) Month(ctx context.Context, class value.ID, first value.Date) (d.Totals, value.Date, error) {
	var totals d.Totals
	today := s.Today()
	last := value.DateFromUTC(first.MidnightUTC().AddDate(0, 1, -1))
	if last.After(today) {
		last = today
	}
	if first.After(last) {
		return totals, last, d.ErrClosed
	}
	actor, err := s.School.Viewer(ctx)
	if err != nil {
		return totals, last, err
	}
	if !actor.Principal {
		return totals, last, d.ErrDenied
	}
	var days []d.Facts
	var confirmed bool
	for day := first; !day.After(last); day = day.AddDays(1) {
		f, _, e := s.facts(ctx, actor, class, day, today)
		switch {
		case errors.Is(e, d.ErrDenied), errors.Is(e, d.ErrNoSemester):
			continue
		case errors.Is(e, d.ErrCalendar):
			// The class is still in scope. Count holds any submitted marks for this day.
		case e != nil:
			return totals, last, e
		default:
			confirmed = true
		}
		days = append(days, f)
	}
	if len(days) == 0 {
		return totals, last, d.ErrDenied
	}
	err = s.Store.Within(ctx, false, func(tx Session) error {
		accepted, e := tx.Between(ctx, class, first, last)
		if e != nil {
			return e
		}
		for _, f := range days {
			totals.Count(f, accepted[f.Day])
		}
		if !confirmed && totals.Held == 0 {
			return d.ErrCalendar
		}
		return nil
	})
	return totals, last, err
}

// LatestDay adds up the registers of the last day that has any. It is nil without one in the period.
func (s *Service) LatestDay(ctx context.Context, first, last value.Date) (*d.DayCount, error) {
	var out *d.DayCount
	err := s.Store.Within(ctx, false, func(tx Session) error {
		day, err := tx.LastDay(ctx, first, last)
		if err != nil || day == nil {
			return err
		}
		registers, err := tx.OnDay(ctx, *day)
		if err != nil {
			return err
		}
		out = new(d.CountDay(*day, registers))
		return nil
	})
	return out, err
}
