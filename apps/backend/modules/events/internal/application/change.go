package application

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/events/internal/domain"
)

func (s Service) Write(ctx context.Context, cmd Command) (d.ProgrammeSaved, bool, error) {
	var result d.ProgrammeSaved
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
		return result, false, fmt.Errorf("encode event change: %w", err)
	}
	digest := sha256.Sum256(encoded)
	err = s.Store.Within(ctx, true, func(tx Session) error {
		previous, ok, e := tx.Retry(ctx, cmd.Key, digest[:], by.Now)
		if e != nil {
			return e
		}
		if ok {
			result, replay = previous, true
			return nil
		}
		var p d.Programme
		if cmd.Action != PlanProgramme {
			p, e = visible(ctx, tx, by, cmd.ID)
			if e != nil {
				return e
			}
			if cmd.Version != p.Head.Version {
				return &Stale{Current: p.Head.Version}
			}
		}
		if e = s.apply(ctx, tx, by, cmd, &p); e != nil {
			return e
		}
		p.Head.Version++
		result = d.ProgrammeSaved{ID: p.Head.ID, Version: p.Head.Version}
		return tx.Record(ctx, Revision{Plan: p, Caller: by, Action: cmd.Action, Key: cmd.Key, Digest: digest[:]})
	})
	return result, replay, err
}

func (s Service) apply(ctx context.Context, tx Session, by Caller, cmd Command, p *d.Programme) error {
	switch body := cmd.Body.(type) {
	case d.ProgrammeDraft:
		slot, err := tx.Slot(ctx, body.CalendarID)
		if err != nil {
			return err
		}
		staff, err := s.School.Committee(ctx, by.Day)
		if err != nil {
			return err
		}
		eligible := make(map[value.ID]bool, len(staff))
		for _, o := range staff {
			eligible[o.ID] = true
		}
		return p.Draft(by.Actor, slot, body, eligible)
	case d.ProgrammeReason:
		return p.Cancel(body.Reason)
	case d.TaskProgress:
		return p.Task(by.Actor, body)
	case d.SeatChange:
		return p.Withdraw(body.SeatID)
	case d.ProgrammeReport:
		return p.Close(by.Day, body)
	}
	slot, err := tx.Slot(ctx, p.Plan.CalendarID)
	if err != nil {
		return err
	}
	if slot.Version != p.Plan.CalendarVersion {
		return d.ErrCalendar
	}
	return s.register(ctx, tx, by, cmd, p)
}

func (s Service) register(ctx context.Context, tx Session, by Caller, cmd Command, p *d.Programme) error {
	switch body := cmd.Body.(type) {
	case d.ProgrammeCheck:
		return p.Approve(by.Actor, body.Confirmed)
	case d.SeatRequest:
		var auth value.ID
		if body.StudentID != nil && body.GuardianID != nil {
			var err error
			auth, err = s.check(ctx, tx, by, *body.StudentID, *body.GuardianID)
			if err != nil {
				return err
			}
		}
		seat, err := d.NewReservation(body, auth)
		if err != nil {
			return err
		}
		return p.Book(by.Day, seat)
	case d.SeatMark:
		r, err := p.Mark(by.Day, body)
		if err != nil || !body.Present || r.Seat.StudentID == nil {
			return err
		}
		auth, err := s.check(ctx, tx, by, *r.Seat.StudentID, r.Guardian)
		if err != nil {
			return err
		}
		if auth != r.Authority {
			return ErrStudent
		}
		return nil
	}
	return d.ErrInvalid
}

func (s Service) check(ctx context.Context, tx Session, by Caller, student, guardian value.ID) (value.ID, error) {
	auth, err := s.School.Authority(ctx, by.Day, student, guardian)
	if err != nil {
		return value.ID{}, err
	}
	if auth == (value.ID{}) {
		return value.ID{}, ErrStudent
	}
	return auth, tx.Consent(ctx, student)
}
