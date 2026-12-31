package application

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/attendance/internal/domain"
)

// RequestView is a request as one person sees it.
type RequestView struct {
	d.Request
	ClassName, MakerName string
	Mine                 bool
	YearClosed           bool // only a rejection is left
}

// RequestFilter narrows the list of requests. Zero values narrow nothing; a nil Classes means every class.
type RequestFilter struct {
	Status        string
	Maker, Cursor value.ID
	Classes       []value.ID
	Limit         int32
}

// Proposal is what a person asks to change.
type Proposal struct {
	Register, Class          value.ID
	Day                      value.Date
	Base                     int32
	Basis, Kind, Reason, Key string
	Marks                    []d.Mark
}

// Verdict is a principal's answer to a request.
type Verdict struct {
	Request          value.ID
	Version          int32
	Decision, Reason string
	Key              string
}

// Answer is a request after a write, and whether the write was a retry.
type Answer struct {
	RequestView
	Replay bool
}

func fingerprint(v any) (string, error) {
	body, err := json.Marshal(v)
	if err != nil {
		return "", fmt.Errorf("encode attendance request: %w", err)
	}
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:]), nil
}

func (s *Service) views(ctx context.Context, actor Actor, rows []d.Request) ([]RequestView, error) {
	var staff []value.ID
	for _, r := range rows {
		if r.MakerStaff != (value.ID{}) {
			staff = append(staff, r.MakerStaff)
		}
	}
	names, err := s.School.StaffNames(ctx, staff)
	if err != nil {
		return nil, err
	}
	caller, err := s.School.CallerStaff(ctx)
	if err != nil {
		return nil, err
	}
	classes, closed := map[value.ID]string{}, map[value.ID]bool{}
	out := make([]RequestView, len(rows))
	for i, r := range rows {
		name, ok := classes[r.Class]
		if !ok {
			if name, err = s.School.ClassName(ctx, r.Class); err != nil {
				return nil, err
			}
			classes[r.Class] = name
		}
		over, ok := closed[r.Semester]
		if !ok {
			if over, err = s.yearClosed(ctx, r.Day); err != nil {
				return nil, err
			}
			closed[r.Semester] = over
		}
		out[i] = RequestView{Request: r, ClassName: name, MakerName: names[r.MakerStaff], Mine: madeBy(r, actor, caller), YearClosed: over}
	}
	return out, nil
}

func (s *Service) yearClosed(ctx context.Context, day value.Date) (bool, error) {
	term, err := s.School.SemesterOn(ctx, day)
	if errors.Is(err, d.ErrNoSemester) {
		return false, nil
	}
	return term.Closed, err
}

// Propose records a late correction, or the replacement or voiding of a held register. Nothing changes until a
// principal other than the maker approves it.
func (s *Service) Propose(ctx context.Context, p Proposal) (Answer, error) {
	var out Answer
	hash, err := fingerprint(p)
	if err != nil {
		return out, err
	}
	var actor Actor
	var row d.Request
	err = s.Store.Within(ctx, true, func(tx Session) error {
		var e error
		actor, e = s.School.Viewer(ctx)
		if e != nil {
			return e
		}
		now := s.Clock.Now()
		today := value.DayOf(now)
		f, _, e := s.facts(ctx, actor, p.Class, p.Day, today)
		if e != nil {
			return e
		}
		old, e := tx.RequestByKey(ctx, actor.ID, p.Key)
		if e != nil {
			return e
		}
		if old != nil {
			if old.Fingerprint != hash {
				return d.ErrReused
			}
			// The first answer: the request as it was created.
			row, out.Replay = *old, true
			row.Status, row.Version = d.Pending, 1
			return nil
		}
		if e = changeable(ctx, tx, p, f, today); e != nil {
			return e
		}
		staff, e := s.School.CallerStaff(ctx)
		if e != nil {
			return e
		}
		row = d.Request{
			ID: value.NewID(), Register: p.Register, Class: p.Class, Semester: f.Semester, Day: p.Day, Base: p.Base, Version: 1,
			Kind: p.Kind, Reason: p.Reason, Basis: p.Basis, Status: d.Pending, Marks: p.Marks, Maker: actor.ID, MakerStaff: staff,
			Key: p.Key, Fingerprint: hash, At: now,
		}
		return tx.CreateRequest(ctx, row, actor)
	})
	if err != nil {
		return Answer{}, err
	}
	views, err := s.views(ctx, actor, []d.Request{row})
	if err != nil {
		return Answer{}, err
	}
	out.RequestView = views[0]
	return out, nil
}

// changeable checks that the register is still the one the maker saw, nothing waits on it, and the request fits it.
func changeable(ctx context.Context, tx Session, p Proposal, f d.Facts, today value.Date) error {
	current, err := tx.Latest(ctx, p.Class, p.Day)
	if err != nil {
		return err
	}
	if current == nil || current.ID != p.Register {
		return d.ErrDenied
	}
	if current.Version != p.Base {
		return d.StaleError{Current: current.Version}
	}
	if p.Basis != f.Basis() {
		return d.ErrChanged
	}
	waiting, err := tx.PendingRequest(ctx, p.Register)
	if err != nil {
		return err
	}
	if waiting != nil {
		return d.ErrPending
	}
	return propose(p, f, *current, today)
}

// propose checks that the kind of request fits the state of the register.
func propose(p Proposal, f d.Facts, current d.Revision, today value.Date) error {
	aside := current.Voided || current.Held(f)
	switch p.Kind {
	case d.Amend:
		if aside {
			return d.ErrChanged
		}
		if !today.After(current.Deadline) {
			return d.ErrWindowOpen
		}
	case d.Rebase:
		if !aside {
			return d.ErrNotHeld
		}
	case d.Void:
		if !current.Held(f) {
			return d.ErrNotHeld
		}
		if len(p.Marks) != 0 {
			return d.ErrInvalid
		}
		return nil
	default:
		return d.ErrInvalid
	}
	return f.Validate(p.Marks)
}

// Decide applies an approved request as a new revision, or rejects it. A request whose register or class changed
// meanwhile turns stale and applies nothing.
func (s *Service) Decide(ctx context.Context, v Verdict) (Answer, error) {
	var out Answer
	hash, err := fingerprint(v)
	if err != nil {
		return out, err
	}
	var actor Actor
	var row d.Request
	err = s.Store.Within(ctx, true, func(tx Session) error {
		var e error
		actor, e = s.School.Viewer(ctx)
		if e != nil {
			return e
		}
		if !actor.Principal {
			return d.ErrDenied
		}
		found, e := tx.Request(ctx, v.Request)
		if e != nil {
			return e
		}
		if found == nil {
			return d.ErrNoRequest
		}
		row = *found
		staff, e := s.School.CallerStaff(ctx)
		if e != nil {
			return e
		}
		if out.Replay, e = answered(row, actor, staff, v, hash); e != nil || out.Replay {
			return e
		}
		now := s.Clock.Now()
		row.Status, row.Version = d.Rejected, row.Version+1
		row.DecidedBy, row.DecidedAt, row.DecisionReason, row.DecideKey, row.DecideFingerprint = actor.ID, now, v.Reason, v.Key, hash
		if v.Decision == "approve" {
			if e = s.apply(ctx, tx, actor, &row, value.DayOf(now)); e != nil {
				return e
			}
		}
		return tx.DecideRequest(ctx, row, actor)
	})
	if err != nil {
		return Answer{}, err
	}
	views, err := s.views(ctx, actor, []d.Request{row})
	if err != nil {
		return Answer{}, err
	}
	out.RequestView = views[0]
	return out, nil
}

// madeBy says whether the caller's person made the request: two accounts of one staff record count as one.
func madeBy(r d.Request, actor Actor, staff value.ID) bool {
	return r.Maker == actor.ID || staff != (value.ID{}) && r.MakerStaff == staff
}

// answered reports a retry of the decision already taken, and refuses anyone or anything that may not decide.
func answered(row d.Request, actor Actor, staff value.ID, v Verdict, hash string) (bool, error) {
	switch {
	case row.DecidedBy == actor.ID && row.DecideKey == v.Key:
		if row.DecideFingerprint != hash {
			return false, d.ErrReused
		}
		return true, nil
	case madeBy(row, actor, staff):
		return false, d.ErrMakerChecker
	case row.Status != d.Pending:
		return false, d.ErrDecided
	case row.Version != v.Version:
		return false, d.StaleError{Current: row.Version}
	}
	return false, nil
}

// apply appends the approved revision and keeps the earlier ones.
func (s *Service) apply(ctx context.Context, tx Session, actor Actor, row *d.Request, today value.Date) error {
	f, _, err := s.facts(ctx, actor, row.Class, row.Day, today)
	if err != nil {
		return err
	}
	current, err := tx.Latest(ctx, row.Class, row.Day)
	if err != nil {
		return err
	}
	if current == nil || current.ID != row.Register || current.Version != row.Base || f.Basis() != row.Basis {
		row.Status = d.Stale
		return nil
	}
	row.Status = d.Approved
	next := *current
	next.Version++
	next.At, next.Basis, next.Voided = row.DecidedAt, row.Basis, row.Kind == d.Void
	if !next.Voided {
		next.Marks = row.Marks
	}
	return tx.Append(ctx, Entry{
		Command: Command{Class: row.Class, Day: row.Day, Key: "request:" + row.ID.String(), Reason: row.Reason},
		Actor:   actor, Revision: next, Semester: f.Semester, Fingerprint: row.DecideFingerprint,
	})
}

// Requests lists correction requests, newest first. A homeroom teacher sees their own of the classes they lead.
func (s *Service) Requests(ctx context.Context, f RequestFilter, class value.ID) ([]RequestView, string, error) {
	actor, err := s.School.Viewer(ctx)
	if err != nil {
		return nil, "", err
	}
	if class != (value.ID{}) {
		f.Classes = []value.ID{class}
	}
	if !actor.Principal {
		today := s.Today()
		_, groups, e := s.School.Classes(ctx, actor, today, today)
		if errors.Is(e, d.ErrNoSemester) {
			return nil, "", nil
		}
		if e != nil {
			return nil, "", e
		}
		own := make([]value.ID, len(groups))
		for i, g := range groups {
			own[i] = g.ID
		}
		if class != (value.ID{}) && !slices.Contains(own, class) {
			return nil, "", d.ErrDenied
		}
		if class == (value.ID{}) {
			f.Classes = own
		}
		f.Maker = actor.ID
	}
	limit := int(f.Limit)
	f.Limit++
	var rows []d.Request
	err = s.Store.Within(ctx, false, func(tx Session) error {
		var e error
		rows, e = tx.Requests(ctx, f)
		return e
	})
	if err != nil {
		return nil, "", err
	}
	next := ""
	if len(rows) > limit {
		rows = rows[:limit]
		next = rows[limit-1].ID.String()
	}
	views, err := s.views(ctx, actor, rows)
	return views, next, err
}

// HeldDay is a class day whose register was set aside.
type HeldDay struct {
	Register        value.ID
	Class           Group
	Day             value.Date
	Voided, Pending bool
}

// HeldDays are the class days to review of one semester, newest first.
type HeldDays struct {
	Days       []HeldDay
	More       bool // more wait than are listed
	YearClosed bool // nothing can be opened or changed any more
}

// MostHeld is how many held days one list carries.
const MostHeld = 500

// Held lists the class days of a semester whose register is held or voided, newest first.
func (s *Service) Held(ctx context.Context, semester value.ID) (HeldDays, error) {
	actor, err := s.School.Viewer(ctx)
	if err != nil {
		return HeldDays{}, err
	}
	term, err := s.School.Semester(ctx, semester)
	if err != nil {
		return HeldDays{}, err
	}
	today := s.Today()
	through := term.Last
	if through.After(today) {
		through = today
	}
	if through.Before(term.First) {
		return HeldDays{}, nil
	}
	groups, err := s.School.ReportClasses(ctx, actor, through, today)
	if err != nil {
		return HeldDays{}, err
	}
	placed, err := s.School.Placements(ctx, term.First, through)
	if err != nil {
		return HeldDays{}, err
	}
	var latest map[d.ClassDate]*d.Revision
	var pending map[value.ID]bool
	err = s.Store.Within(ctx, false, func(tx Session) error {
		var e error
		if latest, e = tx.AllBetween(ctx, term.First, through); e != nil {
			return e
		}
		pending, e = tx.PendingRegisters(ctx)
		return e
	})
	if err != nil {
		return HeldDays{}, err
	}
	calendar, err := s.School.Calendars(ctx, term.First, through)
	if err != nil {
		return HeldDays{}, err
	}
	var out []HeldDay
	for key, r := range latest {
		i := slices.IndexFunc(groups, func(g Group) bool { return g.ID == key.Class })
		if i < 0 {
			continue
		}
		if !r.Voided {
			cal, err := calendar(key.Day)
			if err != nil {
				return HeldDays{}, err
			}
			if !r.Held(classDay(term.ID, key, cal.Open(key.Day), placed)) {
				continue
			}
		}
		out = append(out, HeldDay{Register: r.ID, Class: groups[i], Day: key.Day, Voided: r.Voided, Pending: pending[r.ID]})
	}
	closed, err := s.yearClosed(ctx, through)
	out, more := newestHeld(out)
	return HeldDays{Days: out, More: more, YearClosed: closed}, err
}

// newestHeld orders the days newest first and keeps at most MostHeld, saying whether more wait.
func newestHeld(days []HeldDay) ([]HeldDay, bool) {
	slices.SortFunc(days, func(a, b HeldDay) int {
		return cmp.Or(strings.Compare(b.Day.String(), a.Day.String()), strings.Compare(a.Class.Name, b.Class.Name))
	})
	if len(days) > MostHeld {
		return days[:MostHeld], true
	}
	return days, false
}

// classDay is what a class day looks like now: whether school is open and who the class holds.
func classDay(semester value.ID, key d.ClassDate, open bool, placed []Placement) d.Facts {
	f := d.Facts{Class: key.Class, Semester: semester, Day: key.Day, Open: open}
	for _, p := range placed {
		if p.Class == key.Class && !key.Day.Before(p.From) && !key.Day.After(p.To) {
			f.Pupils = append(f.Pupils, p.Student)
		}
	}
	return f
}
