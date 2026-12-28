package domain

import (
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var (
	ErrDuty    = errors.New("not on duty")
	ErrInvalid = errors.New("incomplete gate entry")
	ErrBusy    = errors.New("overlap")
	ErrClosed  = errors.New("gate entry already closed")
	ErrLeave   = errors.New("use daily care")
	ErrCheck   = errors.New("collector mismatch or same officer")
	validName  = regexp.MustCompile(`^[\p{L}][\p{L}\p{M} .,'’\-]*$`)
)

type Moment struct {
	Day   value.Date
	Now   time.Time
	Staff value.ID
}

func (m Moment) minute() int32 { return int32(m.Now.Hour()*60 + m.Now.Minute()) } //nolint:gosec // 0 to 1439
func (m Moment) End() time.Time {
	return time.Date(m.Now.Year(), m.Now.Month(), m.Now.Day()+1, 0, 0, 0, 0, m.Now.Location())
}

func (m Moment) Working(rows []Line) bool {
	for _, r := range rows {
		x := r.Entry.Duty
		if x != nil && r.Entry.Closed == nil && x.OfficerID == m.Staff && x.Day == m.Day && x.Start <= m.minute() && m.minute() < x.End {
			return true
		}
	}
	return false
}

// Line keeps short-lived names and authority evidence outside the permanent entry.
type Line struct {
	Entry     GateEntry
	Day       value.Date
	Name      *string
	Authority *value.ID
}

func (m Moment) Start() Line {
	return Line{Entry: GateEntry{ID: value.NewID(), Version: 1, Opened: m.Now, OfficerID: m.Staff}, Day: m.Day}
}
func (m Moment) ended(x GateDuty) bool {
	return x.Day.Before(m.Day) || x.Day == m.Day && x.End <= m.minute()
}

func (m Moment) Schedule(x GateDuty, rows []Line) (Line, error) {
	if m.ended(x) || x.Start < 0 || x.Start >= x.End || x.End > 1440 {
		return Line{}, ErrInvalid
	}
	for _, r := range rows {
		y := r.Entry.Duty
		if y != nil && y.OfficerID == x.OfficerID && r.Entry.Closed == nil && x.Day == y.Day && x.Start < y.End && y.Start < x.End {
			return Line{}, ErrBusy
		}
	}
	r := m.Start()
	r.Day = x.Day
	r.Entry.Duty = &x
	return r, nil
}

func (m Moment) Admit(x GateVisit) (Line, error) {
	name := strings.TrimSpace(x.Name)
	if !x.Expected || !validName.MatchString(name) {
		return Line{}, ErrInvalid
	}
	r := m.Start()
	r.Entry.HostID = &x.HostID
	r.Entry.Purpose = &x.Purpose
	r.Name = &name
	return r, nil
}

func (m Moment) Incident(x GateIncident) (Line, error) {
	if strings.TrimSpace(x.Place) == "" || strings.TrimSpace(x.Action) == "" {
		return Line{}, ErrInvalid
	}
	r := m.Start()
	r.Entry.Incident = &x
	return r, nil
}

func (m Moment) Permit(x GateLeave, rows []Line) (Line, error) {
	name := strings.TrimSpace(x.Name)
	if !x.Authorised || !validName.MatchString(name) {
		return Line{}, ErrInvalid
	}
	for _, r := range rows {
		if id := r.Entry.StudentID; id != nil && *id == x.StudentID && r.Day == m.Day && (r.Entry.Outcome == nil || *r.Entry.Outcome != "cancelled") {
			return Line{}, ErrBusy
		}
	}
	r := m.Start()
	r.Entry.StudentID = &x.StudentID
	r.Entry.GuardianID = &x.GuardianID
	r.Name = &name
	return r, nil
}

func (r Line) Collect(m Moment, x GateCheck) (Line, error) {
	if r.Day != m.Day || r.Name == nil {
		return Line{}, ErrClosed
	}
	if !x.Checked || m.Staff == r.Entry.OfficerID || !strings.EqualFold(*r.Name, strings.TrimSpace(x.Name)) {
		return Line{}, ErrCheck
	}
	return r.Finish(m, "left")
}

func (r Line) Finish(m Moment, status string) (Line, error) {
	if r.Entry.Closed != nil || r.Entry.Duty != nil && m.ended(*r.Entry.Duty) || r.Entry.StudentID != nil && r.Day != m.Day {
		return Line{}, ErrClosed
	}
	r.Entry.Version++
	r.Entry.Closed = &m.Now
	r.Entry.ClosedBy = &m.Staff
	r.Entry.Outcome = &status
	r.Name = nil
	return r, nil
}

func (r Line) Resolve(m Moment, x GateResponse) (Line, error) {
	if strings.TrimSpace(x.FollowUp) == "" {
		return Line{}, ErrInvalid
	}
	r.Entry.FollowUp = &x.FollowUp
	return r.Finish(m, "resolved")
}

func (r Line) Visible(m Moment, office, working bool) bool {
	if office {
		return true
	}
	e := r.Entry
	if e.Duty != nil {
		return e.Duty.OfficerID == m.Staff
	}
	return working && e.Closed == nil && (e.StudentID == nil || r.Day == m.Day)
}
