package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/vocational/internal/domain"
)

// supervise runs fn on a placement the caller follows, and records what fn answers.
func (s *Service) supervise(ctx context.Context, placement value.ID, fn func(tx Session, me Caller, p d.Placement) (Change, error)) error {
	me, err := s.School.Caller(ctx, Supervise)
	if err != nil {
		return err
	}
	return s.Store.Within(ctx, func(tx Session) error {
		p, err := me.reach(ctx, tx, placement)
		if err != nil {
			return err
		}
		c, err := fn(tx, me, p)
		if err != nil {
			return err
		}
		c.Target, c.ID = "vocational.placement", placement
		return tx.Record(ctx, c)
	})
}

// ReadEntries marks journal entries as read, all of them or none (FR-007).
func (s *Service) ReadEntries(ctx context.Context, placement value.ID, entries []d.Entry) error {
	return s.supervise(ctx, placement, func(tx Session, me Caller, _ d.Placement) (Change, error) {
		for _, e := range entries {
			if err := tx.MarkRead(ctx, placement, e.Day, e.Version, me.Account, me.At); err != nil {
				return Change{}, err
			}
		}
		return Change{Action: "vocational.journal.read", Fields: map[string]any{"entries": len(entries)}}, nil
	})
}

// SaveVisit keeps one visit per day; a second one on that day replaces it (FR-008).
func (s *Service) SaveVisit(ctx context.Context, placement value.ID, v d.Visit) error {
	return s.supervise(ctx, placement, func(tx Session, me Caller, p d.Placement) (Change, error) {
		v, err := p.Monitor(v, me.Today)
		if err != nil {
			return Change{}, err
		}
		return Change{Action: "vocational.visit.update", Fields: map[string]any{"day": v.Day.String(), "way": v.Way}}, tx.SaveVisit(ctx, placement, v, me.Account, me.At)
	})
}

// SetAssessment stores what the mentor wrote over version a.Version (FR-009).
func (s *Service) SetAssessment(ctx context.Context, placement value.ID, a d.Assessment) error {
	return s.supervise(ctx, placement, func(tx Session, me Caller, p d.Placement) (Change, error) {
		a, err := p.Assess(a, me.Today)
		if err != nil {
			return Change{}, err
		}
		a.Version++
		return Change{Action: "vocational.assessment.update", Fields: map[string]any{"on": a.On.String()}}, tx.SaveAssessment(ctx, placement, a, me.Account, me.At)
	})
}
