package application

import (
	"context"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/inclusive/internal/domain"
)

// RecordProgress notes how far the pupil is with a goal of the plan in use (FR-007).
func (s *Service) RecordProgress(ctx context.Context, p d.Progress, key string) (d.Progress, bool, error) {
	me, err := s.School.Caller(ctx, WritePlan)
	if err != nil {
		return p, false, err
	}
	p.ID, p.Staff, p.At, p.Note = value.NewID(), &me.Staff, me.At, strings.TrimSpace(p.Note)
	replay := false
	err = s.Store.AsTeacher(ctx, me.Staff, func(tx PlanSession) error {
		plan, err := tx.Plan(ctx, p.Plan)
		if err != nil {
			return err
		}
		if before, err := tx.ProgressByKey(ctx, p.Plan, key); err != nil || before.ID != (value.ID{}) {
			if err == nil && (before.Goal != p.Goal || before.Level != p.Level || before.Note != p.Note) {
				return d.ErrKeyReused
			}
			p, replay = before, true
			return err
		}
		if plan.State != d.Agreed {
			return d.ErrMovedOn
		}
		if !plan.Has(p.Goal) {
			return d.ErrNotFound
		}
		if err := tx.AddProgress(ctx, p, me.Account, key); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "inclusive.progress.create", Target: "inclusive.progress", ID: p.ID})
	})
	return p, replay, err
}

// VoidProgress takes back a wrong note; only its writer may.
func (s *Service) VoidProgress(ctx context.Context, id value.ID, reason string) error {
	me, err := s.School.Caller(ctx, WritePlan)
	if err != nil {
		return err
	}
	return s.Store.AsTeacher(ctx, me.Staff, func(tx PlanSession) error {
		p, err := tx.Progress(ctx, id)
		if err != nil {
			return err
		}
		if p.Staff == nil || *p.Staff != me.Staff {
			return d.ErrNotFound
		}
		if err := tx.VoidProgress(ctx, id, reason, me.Account, me.At); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "inclusive.progress.void", Target: "inclusive.progress", ID: id})
	})
}
