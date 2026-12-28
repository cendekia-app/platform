package application

import (
	"context"
	"errors"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/hr/internal/domain"
)

// The position whose leave the foundation decides (FR-011), as people keeps it.
const principal = "principal"

// Rules reads the school's rules for leave, or those it starts with.
func (s *Service) Rules(ctx context.Context) (d.LeaveRules, error) {
	var out d.LeaveRules
	if _, err := s.School.Caller(ctx, readLeave); err != nil {
		return out, err
	}
	err := s.Store.Leaves(ctx, false, func(tx Leaves) (e error) {
		out, e = tx.Rules(ctx, false)
		return e
	})
	return out, err
}

// SaveRules changes how much annual leave there is. Leave that stands keeps its days.
func (s *Service) SaveRules(ctx context.Context, version int32, r d.LeaveRules) (d.LeaveRules, error) {
	if _, err := s.School.Caller(ctx, writeRules); err != nil {
		return r, err
	}
	err := s.Store.Leaves(ctx, true, func(tx Leaves) error {
		old, err := tx.Rules(ctx, true)
		if err != nil {
			return err
		}
		if err := atVersion(old.Version, version); err != nil {
			return err
		}
		r.Version = version + 1
		if err := tx.SaveRules(ctx, r); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "hr.leave_rule.update", Target: "hr.leave_rule", ID: value.NewID(), Fields: map[string]any{"annualDays": r.AnnualDays, "afterMonths": r.AfterMonths}})
	})
	return r, err
}

// Measured is how many days a leave would take.
type Measured struct {
	Days  int32
	Known bool // counted by a confirmed calendar
}

// Measure counts the open days of a leave before anybody asks for it.
func (s *Service) Measure(ctx context.Context, first, last value.Date) (Measured, error) {
	me, err := s.School.Caller(ctx, readLeave)
	if err != nil {
		return Measured{}, err
	}
	if _, err := (d.Leave{StartsOn: first, EndsOn: last, Reason: "-"}).Clean(me.Today); err != nil {
		return Measured{}, err
	}
	days, known, err := s.School.OpenDays(ctx, first, last)
	return Measured{days, known}, err
}

// LeaveView is a request with the name of who is away. CanDecide and CanWithdraw say what the reader may do with it now.
type LeaveView struct {
	d.Leave
	Name                   string
	CanDecide, CanWithdraw bool
}

// OwnLeave is what somebody sees of their own leave.
type OwnLeave struct {
	Staff     value.ID
	Allowance d.Allowance
	Leaves    []LeaveView
}

// Mine reads the caller's leave of this year and last year, with what is left.
func (s *Service) Mine(ctx context.Context) (OwnLeave, error) {
	me, err := s.School.Caller(ctx, readLeave)
	if err != nil {
		return OwnLeave{}, err
	}
	if me.Staff == (value.ID{}) {
		return OwnLeave{}, d.ErrNoStaff
	}
	out := OwnLeave{Staff: me.Staff}
	err = s.Store.Leaves(ctx, false, func(tx Leaves) error {
		all, allowance, err := balance(ctx, tx, me.Staff, me.Today)
		if err != nil {
			return err
		}
		out.Allowance, out.Leaves = allowance, make([]LeaveView, len(all))
		for i, l := range all {
			out.Leaves[i] = LeaveView{Leave: l, CanWithdraw: mayWithdraw(me, l)}
		}
		return nil
	})
	return out, err
}

// balance reads what one person asked for since the year before a day, and what is left in the year of that day.
func balance(ctx context.Context, tx Leaves, staff value.ID, on value.Date) ([]d.Leave, d.Allowance, error) {
	record, err := employmentOf(ctx, tx, staff)
	if err != nil {
		return nil, d.Allowance{}, err
	}
	rules, err := tx.Rules(ctx, false)
	if err != nil {
		return nil, d.Allowance{}, err
	}
	// The year of the day, and the one before it for the history.
	const twoYears = 2 * 366
	all, err := tx.LeavesOf(ctx, staff, on.AddDays(-twoYears))
	return all, rules.Allowance(record, all, on), err
}

// LeavePage is a page of requests, the latest first.
type LeavePage struct {
	Items []LeaveView
	More  bool
}

// Leaves lists everybody's requests for the office and the principal, and the caller's own for others.
func (s *Service) Leaves(ctx context.Context, f LeaveFilter) (LeavePage, error) {
	me, err := s.School.Caller(ctx, readLeave)
	if err != nil {
		return LeavePage{}, err
	}
	if !me.All {
		if f.Staff = me.Staff; f.Staff == (value.ID{}) {
			return LeavePage{}, d.ErrNoStaff
		}
	}
	decider, err := s.School.Caller(ctx, approveLeave)
	if err != nil {
		return LeavePage{}, err
	}
	var rows []d.Leave
	limit := f.Limit
	f.Limit++
	err = s.Store.Leaves(ctx, false, func(tx Leaves) (e error) {
		rows, e = tx.Leaves(ctx, f)
		return e
	})
	if err != nil {
		return LeavePage{}, err
	}
	out := LeavePage{More: len(rows) > limit}
	rows = rows[:min(len(rows), limit)]
	staff := make([]value.ID, len(rows))
	for i, l := range rows {
		staff[i] = l.Staff
	}
	names, err := s.School.StaffNames(ctx, staff)
	if err != nil {
		return LeavePage{}, err
	}
	heads, err := s.principals(ctx, me)
	if err != nil {
		return LeavePage{}, err
	}
	out.Items = make([]LeaveView, len(rows))
	for i, l := range rows {
		out.Items[i] = LeaveView{Leave: l, Name: names[l.Staff], CanDecide: l.Stands() && mayDecide(decider, l, heads) == nil, CanWithdraw: mayWithdraw(me, l)}
	}
	return out, s.School.Seen(ctx, "listLeaves", "hr.leave", staff)
}

func mayWithdraw(me Person, l d.Leave) bool {
	return l.State == d.Requested && (l.Staff == me.Staff || l.RequestedBy == me.Account)
}

// principals are those who hold the position today.
func (s *Service) principals(ctx context.Context, me Person) ([]value.ID, error) {
	all, err := s.School.Colleagues(ctx, me.Today)
	var out []value.ID
	for _, c := range all {
		if slices.Contains(c.Positions, principal) {
			out = append(out, c.ID)
		}
	}
	return out, err
}

// mayDecide: the principal decides, and for a principal the operator records what the foundation decided. Nobody decides on
// their own leave or on leave they recorded.
func mayDecide(me Person, l d.Leave, principals []value.ID) error {
	switch {
	case l.Staff == me.Staff || l.RequestedBy == me.Account:
		return d.ErrOwnLeave
	case !me.All && !slices.Contains(principals, l.Staff):
		return d.ErrNotYours
	}
	return nil
}

// away is who a request is for: the caller, or somebody the office names.
func (s *Service) away(ctx context.Context, me Person, staff value.ID) (Colleague, error) {
	if staff == (value.ID{}) {
		staff = me.Staff
	}
	switch {
	case staff == (value.ID{}):
		return Colleague{}, d.ErrNoStaff
	case staff != me.Staff && !me.All:
		return Colleague{}, d.ErrNotYours
	}
	return s.colleague(ctx, me, staff)
}

// Ask records a request for leave. Its Staff is zero for the caller; only the office names somebody else.
func (s *Service) Ask(ctx context.Context, key string, l d.Leave) (LeaveView, bool, error) {
	me, err := s.School.Caller(ctx, askLeave)
	if err != nil {
		return LeaveView{}, false, err
	}
	if l, err = l.Clean(me.Today); err != nil {
		return LeaveView{}, false, err
	}
	who, err := s.away(ctx, me, l.Staff)
	if err != nil {
		return LeaveView{}, false, err
	}
	l.Staff = who.ID
	if l.Days, _, err = s.School.OpenDays(ctx, l.StartsOn, l.EndsOn); err != nil {
		return LeaveView{}, false, err
	}
	l.ID, l.State, l.RequestedBy, l.Version = value.NewID(), d.Requested, me.Account, 1
	replay := false
	err = s.Store.Leaves(ctx, true, func(tx Leaves) error {
		if err := tx.Hold(ctx, l.Staff); err != nil {
			return err
		}
		var err error
		if replay, err = replayed(ctx, tx, me, key, &l); err != nil || replay {
			return err
		}
		others, allowance, err := balance(ctx, tx, l.Staff, l.StartsOn)
		if err != nil {
			return err
		}
		if err := l.Fits(others, allowance); err != nil {
			return err
		}
		if err := tx.AddLeave(ctx, l, key); err != nil {
			return err
		}
		return tx.Record(ctx, leaveChange("hr.leave.create", l))
	})
	return LeaveView{Leave: l, Name: who.Name, CanWithdraw: mayWithdraw(me, l)}, replay, err
}

// replayed puts the request that a key made before in place of l.
func replayed(ctx context.Context, tx Leaves, me Person, key string, l *d.Leave) (bool, error) {
	first, err := tx.LeaveOf(ctx, me.Account, key)
	switch {
	case errors.Is(err, d.ErrNotFound):
		return false, nil
	case err != nil:
		return false, err
	case first.Staff != l.Staff || first.Kind != l.Kind || first.StartsOn != l.StartsOn || first.EndsOn != l.EndsOn:
		return false, d.ErrKeyReused
	}
	*l = first
	return true, nil
}

// leaveChange says that and how long somebody is away, never what kind of leave: that can be about health.
func leaveChange(action string, l d.Leave) Change {
	return Change{Action: action, Target: "hr.leave", ID: l.ID, Fields: map[string]any{"status": l.State, "startsOn": l.StartsOn.String(), "endsOn": l.EndsOn.String(), "days": l.Days}}
}

// step moves a request on from the version the caller read.
func (s *Service) step(ctx context.Context, id value.ID, version int32, action string, next func(d.Leave) (d.Leave, error)) (d.Leave, error) {
	var out d.Leave
	err := s.Store.Leaves(ctx, true, func(tx Leaves) error {
		old, err := tx.Leave(ctx, id, true)
		if err != nil {
			return err
		}
		if out, err = next(old); err != nil {
			return err
		}
		if err := atVersion(old.Version, version); err != nil {
			return err
		}
		out.Version = old.Version + 1
		if err := tx.SaveLeave(ctx, out); err != nil {
			return err
		}
		return tx.Record(ctx, leaveChange(action, out))
	})
	return out, err
}

// Decide approves or refuses a request, or takes an approval back.
func (s *Service) Decide(ctx context.Context, id value.ID, version int32, state, note string) (LeaveView, error) {
	me, err := s.School.Caller(ctx, approveLeave)
	if err != nil {
		return LeaveView{}, err
	}
	heads, err := s.principals(ctx, me)
	if err != nil {
		return LeaveView{}, err
	}
	out, err := s.step(ctx, id, version, "hr.leave.decide", func(l d.Leave) (d.Leave, error) {
		if err := mayDecide(me, l, heads); err != nil {
			return l, err
		}
		next, err := l.Decide(state, note, me.Account)
		if err == nil && !me.All && next.Note == "" {
			err = &d.FieldError{Field: "body.note", Message: "Tulis siapa yang memutuskan"}
		}
		return next, err
	})
	if err != nil {
		return LeaveView{}, err
	}
	names, err := s.School.StaffNames(ctx, []value.ID{out.Staff})
	return LeaveView{Leave: out, Name: names[out.Staff], CanDecide: out.Stands()}, err
}

// Withdraw takes back a request before a decision.
func (s *Service) Withdraw(ctx context.Context, id value.ID, version int32) (LeaveView, error) {
	me, err := s.School.Caller(ctx, askLeave)
	if err != nil {
		return LeaveView{}, err
	}
	out, err := s.step(ctx, id, version, "hr.leave.withdraw", func(l d.Leave) (d.Leave, error) {
		if l.Staff != me.Staff && l.RequestedBy != me.Account {
			// Whether somebody else asked for leave is not the caller's to know.
			return l, d.ErrNotFound
		}
		if !mayWithdraw(me, l) {
			return l, d.ErrDecided
		}
		l.State = d.Withdrawn
		return l, nil
	})
	return LeaveView{Leave: out}, err
}
