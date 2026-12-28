package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/admission/internal/domain"
)

// everyone is more than a wave can hold, so a decision always reads all of it.
const everyone = 10_000

// Proposal asks for the ready applications of a wave to be decided.
type Proposal struct {
	OfferUntil value.Date
	TieOrder   []value.ID
	TieReason  string
}

func (s *Service) all(ctx context.Context, q Session, intake value.ID) ([]d.Application, error) {
	return q.Applications(ctx, Filter{Intake: intake, Limit: everyone, Today: s.today()})
}

// Selection reads the latest proposal of a wave with the applications it ranks.
func (s *Service) Selection(ctx context.Context, intake value.ID) (d.Selection, d.Intake, []d.Application, error) {
	var out d.Selection
	var i d.Intake
	var ranked []d.Application
	if _, err := s.School.Caller(ctx); err != nil {
		return out, i, nil, err
	}
	err := s.Store.Within(ctx, false, func(q Session) error {
		var err error
		if i, err = one(q.Intakes(ctx, intake, s.today())); err != nil {
			return err
		}
		out, ranked, err = s.selection(ctx, q, i)
		return err
	})
	if err != nil {
		return out, i, nil, err
	}
	return out, i, ranked, s.School.Seen(ctx, "getSelection", applicationKind, ids(ranked))
}

func (s *Service) selection(ctx context.Context, q Session, i d.Intake) (d.Selection, []d.Application, error) {
	found, err := q.Selection(ctx, i.ID)
	if err != nil {
		return d.Selection{}, nil, err
	}
	if found == nil {
		return d.Selection{}, nil, d.ErrNotFound
	}
	all, err := s.all(ctx, q, i.ID)
	if err != nil {
		return d.Selection{}, nil, err
	}
	found.Stale = found.Status == d.SelectionWaiting && found.Fresh(i, all) != nil
	byID := make(map[value.ID]d.Application, len(all))
	for _, a := range all {
		byID[a.ID] = a
	}
	ranked := make([]d.Application, len(found.Rows))
	for n, r := range found.Rows {
		ranked[n] = byID[r.Application]
	}
	return *found, ranked, nil
}

// Propose ranks the ready applications of a wave (FR-005).
func (s *Service) Propose(ctx context.Context, intake value.ID, version int32, p Proposal) (d.Intake, error) {
	return s.change(ctx, intake, version, func(q Session, i *d.Intake, by d.Person) error {
		if err := i.Decidable(s.today()); err != nil {
			return err
		}
		if p.OfferUntil.Before(s.today()) {
			return &d.FieldError{Field: "body.offerUntil", Message: "Batas daftar ulang sudah lewat"}
		}
		all, err := s.all(ctx, q, i.ID)
		if err != nil {
			return err
		}
		// The version goes on from the last proposal of the wave, so an answer to that one never reaches this one.
		version := int32(1)
		last, err := q.Selection(ctx, i.ID)
		if err != nil {
			return err
		}
		if last != nil {
			version = last.Version + 1
		}
		out := d.Selection{ID: value.NewID(), Intake: i.ID, Status: d.SelectionWaiting, OfferUntil: p.OfferUntil, Proposed: by, Version: version, Reserves: i.Counts.Reserve}
		if len(p.TieOrder) > 0 {
			if out.TieReason, err = d.Reason(p.TieReason, "body.tieReason"); err != nil {
				return err
			}
		}
		if out.Rows, err = d.Rank(*i, all, p.TieOrder); err != nil {
			return err
		}
		if err := q.AddSelection(ctx, out); err != nil {
			return err
		}
		return q.Record(ctx, selectionChange("admission.ranking.preview", out))
	})
}

func selectionChange(action string, s d.Selection) Change {
	return Change{Action: action, Target: "admission.selection", ID: s.ID, Fields: map[string]any{
		"status": s.Status, "rows": len(s.Rows), "offerUntil": s.OfferUntil, "tieBroken": s.TieReason != "",
	}}
}

// Decide approves or rejects the waiting proposal (FR-006). version is the version of the proposal.
func (s *Service) Decide(ctx context.Context, intake value.ID, version int32, approve bool, reason string) (d.Intake, error) {
	by, err := s.School.Caller(ctx)
	if err != nil {
		return d.Intake{}, err
	}
	var i d.Intake
	err = s.Store.Within(ctx, true, func(q Session) error {
		if i, err = q.Hold(ctx, intake, s.today()); err != nil {
			return err
		}
		sel, err := q.Selection(ctx, intake)
		if err != nil {
			return err
		}
		switch {
		case sel == nil:
			return d.ErrNotFound
		case sel.Version != version:
			return &d.VersionError{Current: sel.Version}
		}
		if !approve {
			if reason, err = d.Reason(reason, "body.reason"); err != nil {
				return err
			}
		}
		if err := sel.Decide(by, approve, reason); err != nil {
			return err
		}
		if approve {
			if err := s.publish(ctx, q, i, *sel, by); err != nil {
				return err
			}
		}
		if err := q.DecideSelection(ctx, *sel); err != nil {
			return err
		}
		if err := q.SaveIntake(ctx, i); err != nil {
			return err
		}
		if i, err = one(q.Intakes(ctx, intake, s.today())); err != nil {
			return err
		}
		return q.Record(ctx, selectionChange("admission.ranking.publish", *sel))
	})
	return i, err
}

func (s *Service) publish(ctx context.Context, q Session, i d.Intake, sel d.Selection, by d.Person) error {
	all, err := s.all(ctx, q, i.ID)
	if err != nil {
		return err
	}
	if err := sel.Fresh(i, all); err != nil {
		return err
	}
	byID := make(map[value.ID]*d.Application, len(all))
	var place int32
	for n := range all {
		byID[all[n].ID] = &all[n]
		if p := all[n].ReservePlace; p != nil {
			place = max(place, *p)
		}
	}
	for _, r := range sel.Rows {
		a := byID[r.Application]
		var e d.Event
		if r.Result == d.Offered {
			e = a.Offer(by, sel.OfferUntil)
		} else {
			place++
			e = a.Wait(by, place)
		}
		if err := q.Move(ctx, *a, e); err != nil {
			return err
		}
	}
	return nil
}

// OfferNext gives a free seat to the next reserve (FR-009). until replaces the decision's last day when that has passed.
func (s *Service) OfferNext(ctx context.Context, intake value.ID, version int32, until value.Date) (d.Intake, d.Application, error) {
	var next d.Application
	i, err := s.change(ctx, intake, version, func(q Session, i *d.Intake, by d.Person) error {
		if i.Free() == 0 {
			return d.ErrNoFreeSeat
		}
		if until.Before(s.today()) {
			return &d.FieldError{Field: "body.offerUntil", Message: "Batas daftar ulang sudah lewat"}
		}
		all, err := s.all(ctx, q, i.ID)
		if err != nil {
			return err
		}
		found := false
		for _, a := range all {
			if a.Status == d.Reserve && !a.Erased && (!found || *a.ReservePlace < *next.ReservePlace) {
				next, found = a, true
			}
		}
		if !found {
			return d.ErrNoReserve
		}
		return move(ctx, q, "admission.application.review", next, next.Offer(by, until))
	})
	return i, next, err
}

// Outcome is what became of one application in a batch.
type Outcome struct {
	Application value.ID
	Number      int32
	Student     *value.ID
	Refusal     *Refusal
}

// Enrol makes students of accepted applications (FR-010). One that people refuses stays accepted and does not hold up
// the others.
func (s *Service) Enrol(ctx context.Context, intake value.ID, version int32, chosen, confirmed []value.ID) (d.Intake, []Outcome, error) {
	sure := make(map[value.ID]bool, len(confirmed))
	for _, id := range confirmed {
		sure[id] = true
	}
	var out []Outcome
	i, err := s.change(ctx, intake, version, func(q Session, i *d.Intake, by d.Person) error {
		out = make([]Outcome, 0, len(chosen))
		for _, id := range chosen {
			a, err := q.Application(ctx, id)
			if err != nil {
				return err
			}
			if a.Intake != i.ID {
				return d.ErrNotFound
			}
			if a.Status == d.Enrolled { // chosen twice, or done by another desk
				out = append(out, Outcome{Application: id, Number: a.Number, Student: a.Student})
				continue
			}
			if a.Status != d.Accepted || a.Erased {
				return d.ErrState
			}
			student, refusal, err := q.Enrol(ctx, *i, a, sure[id])
			if err != nil {
				return err
			}
			if refusal != nil {
				out = append(out, Outcome{Application: id, Number: a.Number, Refusal: refusal})
				continue
			}
			e, err := a.Enrol(by, student)
			if err != nil {
				return err
			}
			if err := move(ctx, q, "admission.application.convert", a, e); err != nil {
				return err
			}
			out = append(out, Outcome{Application: id, Number: a.Number, Student: &student})
		}
		return nil
	})
	return i, out, err
}
