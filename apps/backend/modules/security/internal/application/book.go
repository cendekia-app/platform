package application

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/security/internal/domain"
)

var (
	ErrAccount  = errors.New("staff record required")
	ErrOff      = errors.New("security unavailable to this account")
	ErrStudent  = errors.New("student not cleared")
	ErrConflict = errors.New("different gate command")
	ErrMissing  = errors.New("unknown route")
)

type Stale struct{ Current int32 }

func (e *Stale) Error() string { return "the gate book changed" }

type Caller struct {
	d.Moment
	Account        value.ID
	All, Preschool bool
}
type School interface {
	Caller(context.Context, string) (Caller, error)
	Officers(context.Context, value.Date, bool) ([]d.GateOfficer, error)
	Authority(context.Context, value.Date, value.ID, value.ID) (value.ID, error)
	Pupils(context.Context, []value.ID) (map[value.ID]string, error)
	Seen(context.Context, []value.ID) error
}
type Store interface {
	Book(context.Context, d.Moment) ([]d.Line, error)
	Within(context.Context, func(Session) error) error
}
type Session interface {
	Retry(context.Context, string, []byte) (d.GateSaved, bool, error)
	Current(context.Context, d.Moment, value.ID) ([]d.Line, error)
	Consent(context.Context, value.ID) error
	Record(context.Context, Revision) error
}
type Service struct {
	School School
	Store  Store
}
type Command struct {
	ID          value.ID
	Version     int32
	Key, Action string
	Body        any
}
type Revision struct {
	Line        d.Line
	Caller      Caller
	Key, Action string
	Digest      []byte
}

func (s Service) ReadGateBook(ctx context.Context) (d.GateBook, error) {
	by, err := s.School.Caller(ctx, ReadGateBook)
	if err != nil {
		return d.GateBook{}, err
	}
	out := d.GateBook{Today: by.Day, Now: by.Now, Office: by.All, Preschool: by.Preschool, Rows: []d.GateRow{}, Officers: []d.GateOfficer{}}
	rows, err := s.Store.Book(ctx, by.Moment)
	if err != nil {
		return out, err
	}
	out.OnDuty = by.Working(rows)
	var students, seen []value.ID
	for _, r := range rows {
		if !r.Visible(by.Moment, by.All, out.OnDuty) || by.Preschool && r.Entry.StudentID != nil {
			continue
		}
		seen = append(seen, r.Entry.ID)
		if r.Entry.StudentID != nil {
			students = append(students, *r.Entry.StudentID)
		}
		out.Rows = append(out.Rows, d.GateRow{Record: r.Entry, Name: r.Name})
	}
	if by.All || out.OnDuty {
		out.Officers, err = s.School.Officers(ctx, by.Day, by.All)
		if err != nil {
			return out, err
		}
	}
	if len(students) > 0 {
		pupils, e := s.School.Pupils(ctx, students)
		if e != nil {
			return out, e
		}
		labelPupils(out.Rows, pupils)
	}
	return out, s.School.Seen(ctx, seen)
}

func labelPupils(rows []d.GateRow, pupils map[value.ID]string) {
	for i, row := range rows {
		if id := row.Record.StudentID; id != nil {
			if name := pupils[*id]; name != "" {
				rows[i].Student = &name
			}
		}
	}
}

func (s Service) Write(ctx context.Context, cmd Command) (d.GateSaved, bool, error) {
	var result d.GateSaved
	var replay bool
	by, err := s.School.Caller(ctx, cmd.Action)
	if err != nil {
		return result, false, err
	}
	encoded, err := json.Marshal(struct {
		Command
		Account value.ID
	}{cmd, by.Account})
	if err != nil {
		return result, false, fmt.Errorf("encode gate entry: %w", err)
	}
	digest := sha256.Sum256(encoded)
	err = s.Store.Within(ctx, func(tx Session) error {
		previous, ok, e := tx.Retry(ctx, cmd.Key, digest[:])
		if e != nil {
			return e
		}
		if ok {
			result, replay = previous, true
			return nil
		}
		rows, e := tx.Current(ctx, by.Moment, cmd.ID)
		if e != nil {
			return e
		}
		if !by.All && !by.Working(rows) {
			return d.ErrDuty
		}
		line, e := s.apply(ctx, by, cmd, rows)
		if e != nil {
			return e
		}
		if line.Entry.StudentID != nil && cmd.Action != RevokeEarlyLeave {
			if e = s.verify(ctx, tx, by, &line); e != nil {
				return e
			}
		}
		result = d.GateSaved{ID: line.Entry.ID, Version: line.Entry.Version}
		return tx.Record(ctx, Revision{Line: line, Caller: by, Key: cmd.Key, Action: cmd.Action, Digest: digest[:]})
	})
	return result, replay, err
}

func (s Service) verify(ctx context.Context, tx Session, by Caller, line *d.Line) error {
	id := *line.Entry.StudentID
	auth, err := s.School.Authority(ctx, by.Day, id, *line.Entry.GuardianID)
	if err != nil {
		return err
	}
	if auth == (value.ID{}) || line.Authority != nil && auth != *line.Authority {
		return ErrStudent
	}
	line.Authority = &auth
	return tx.Consent(ctx, id)
}

func (s Service) apply(ctx context.Context, by Caller, c Command, rows []d.Line) (d.Line, error) {
	if by.Preschool && (c.Action == PermitEarlyLeave || c.Action == ConfirmEarlyLeave || c.Action == RevokeEarlyLeave) {
		return d.Line{}, d.ErrLeave
	}
	switch x := c.Body.(type) {
	case d.GateDuty:
		if err := s.officer(ctx, x.Day, x.OfficerID, true); err != nil {
			return d.Line{}, err
		}
		return by.Schedule(x, rows)
	case d.GateVisit:
		if err := s.officer(ctx, by.Day, x.HostID, false); err != nil {
			return d.Line{}, err
		}
		return by.Admit(x)
	case d.GateIncident:
		return by.Incident(x)
	case d.GateLeave:
		return by.Permit(x, rows)
	}
	for _, r := range rows {
		if r.Entry.ID != c.ID {
			continue
		}
		if r.Entry.Version != c.Version {
			return d.Line{}, &Stale{r.Entry.Version}
		}
		return c.close(by.Moment, r)
	}
	return d.Line{}, ErrMissing
}

func (s Service) officer(ctx context.Context, day value.Date, id value.ID, duty bool) error {
	officers, err := s.School.Officers(ctx, day, duty)
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(officers, func(o d.GateOfficer) bool { return o.ID == id && (!duty || o.Eligible) }) {
		return d.ErrInvalid
	}
	return nil
}

func (c Command) close(m d.Moment, r d.Line) (d.Line, error) {
	switch x := c.Body.(type) {
	case d.GateConfirm:
		if !x.Confirmed {
			return d.Line{}, d.ErrInvalid
		}
		if c.Action == CancelGateDuty && r.Entry.Duty != nil || c.Action == RevokeEarlyLeave && r.Entry.StudentID != nil {
			return r.Finish(m, "cancelled")
		}
		if c.Action == SignOutVisitor && r.Entry.HostID != nil {
			return r.Finish(m, "left")
		}
	case d.GateResponse:
		if r.Entry.Incident != nil {
			return r.Resolve(m, x)
		}
	case d.GateCheck:
		if r.Entry.StudentID != nil {
			return r.Collect(m, x)
		}
	}
	return d.Line{}, ErrMissing
}
