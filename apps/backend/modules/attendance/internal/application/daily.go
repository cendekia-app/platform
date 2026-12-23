// Package application coordinates authorised class snapshots and whole-register edits.
package application

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/attendance/internal/domain"
)

type Actor struct {
	ID, Staff value.ID
	Principal bool
}
type Group struct {
	ID   value.ID
	Name string
}
type School interface {
	Viewer(ctx context.Context) (Actor, error)
	Classes(ctx context.Context, viewer Actor, on, today value.Date) (value.ID, []Group, error)
	Pupils(ctx context.Context, group value.ID, on value.Date) ([]value.ID, error)
	Names(ctx context.Context, ids []value.ID) ([]Group, error)
	Calendar(ctx context.Context, on value.Date) (d.Calendar, error)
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
}
type Session interface {
	Latest(context.Context, value.ID, value.Date) (*d.Revision, error)
	Replay(context.Context, value.ID, string, string) (*d.Revision, error)
	Append(context.Context, Entry) error
}
type Store interface {
	Within(context.Context, bool, func(Session) error) error
}
type Service struct {
	School School
	Store  Store
	Clock  value.Clock
}
type Preview struct {
	Facts    d.Facts
	Names    []Group
	Accepted *d.Revision
	Stale    bool
}

func (s *Service) Today() value.Date { return value.DayOf(s.Clock.Now()) }

func (s *Service) Classes(ctx context.Context, on value.Date) ([]Group, error) {
	actor, err := s.School.Viewer(ctx)
	if err != nil {
		return nil, err
	}
	_, groups, err := s.School.Classes(ctx, actor, on, s.Today())
	return groups, err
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
	f.Open = cal.Open(day)
	f.Pupils, err = s.School.Pupils(ctx, class, day)
	if len(f.Pupils) > 200 {
		return f, cal, d.ErrInvalid
	}
	return f, cal, err
}

func (s *Service) Preview(ctx context.Context, class value.ID, day value.Date) (Preview, error) {
	var p Preview
	actor, err := s.School.Viewer(ctx)
	if err != nil {
		return p, err
	}
	p.Facts, _, err = s.facts(ctx, actor, class, day, s.Today())
	if err != nil {
		return p, err
	}
	p.Names, err = s.School.Names(ctx, p.Facts.Pupils)
	if err != nil {
		return p, err
	}
	err = s.Store.Within(ctx, false, func(tx Session) error {
		r, e := tx.Latest(ctx, class, day)
		if e != nil {
			return e
		}
		if r != nil && r.Basis != p.Facts.Basis() {
			p.Stale = true
		} else {
			p.Accepted = r
		}
		return nil
	})
	return p, err
}

type Receipt struct {
	Revision d.Revision
	Replay   bool
}

func (s *Service) Submit(ctx context.Context, c Command) (Receipt, error) {
	var out Receipt
	body, err := json.Marshal(c)
	if err != nil {
		return out, err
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
		if c.Basis != f.Basis() {
			return d.ErrChanged
		}
		if e = f.Validate(c.Marks); e != nil {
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
		current, e := tx.Latest(ctx, c.Class, c.Day)
		if e != nil {
			return e
		}
		next, e := advance(c, current, cal, now)
		if e != nil {
			return e
		}
		out.Revision = next
		return tx.Append(ctx, Entry{c, actor, next, f.Semester, hash})
	})
	if err != nil {
		return Receipt{}, err
	}
	return out, nil
}

func advance(c Command, current *d.Revision, cal d.Calendar, now time.Time) (d.Revision, error) {
	today := value.DayOf(now)
	next := d.Revision{At: now, Marks: c.Marks, Basis: c.Basis, Version: 1}
	if current == nil {
		if c.Register != (value.ID{}) || c.Previous != 0 || c.Reason != "" {
			return next, d.ErrChanged
		}
		next.ID = value.NewID()
		deadline, err := cal.Deadline(today)
		next.Deadline = deadline
		return next, err
	}
	if current.ID != c.Register || current.Version != c.Previous || current.Basis != c.Basis {
		return next, d.ErrChanged
	}
	if today.After(current.Deadline) {
		return next, d.ErrClosed
	}
	switch c.Reason {
	case "entry_error", "guardian_confirmation", "reviewed_evidence":
	default:
		return next, d.ErrInvalid
	}
	next.ID = current.ID
	next.Version = current.Version + 1
	next.Deadline = current.Deadline
	return next, nil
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
	found := false
	err = s.Store.Within(ctx, false, func(tx Session) error {
		for day := first; !day.After(last); day = day.AddDays(1) {
			f, _, e := s.facts(ctx, actor, class, day, today)
			if errors.Is(e, d.ErrDenied) || errors.Is(e, d.ErrClosed) {
				continue
			}
			if e != nil {
				return e
			}
			found = true
			r, e := tx.Latest(ctx, class, day)
			if e != nil {
				return e
			}
			totals.Count(f, r)
		}
		if !found {
			return d.ErrDenied
		}
		return nil
	})
	return totals, last, err
}
