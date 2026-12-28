package application

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/preschool/internal/domain"
)

// Collectors is what staff see before they hand a child over.
type Collectors struct {
	Allowed   []d.Collector
	Guardians []d.Guardian // all linked, also those who may not collect
	Permits   []d.Permit   // in force or to come
	Today     value.Date
}

// Collectors lists who may take the child home today (FR-002).
func (s *Service) Collectors(ctx context.Context, student value.ID) (Collectors, error) {
	me, _, err := s.child(ctx, student, ReadCollectors)
	if err != nil {
		return Collectors{}, err
	}
	out := Collectors{Today: me.Today}
	if out.Guardians, err = s.School.Guardians(ctx, student, me.Today); err != nil {
		return out, err
	}
	if err := s.Store.Within(ctx, func(tx Session) (err error) {
		out.Permits, err = tx.Permits(ctx, student, me.Today)
		return err
	}); err != nil {
		return out, err
	}
	out.Allowed = d.MayCollect(out.Guardians, out.Permits, me.Today)
	return out, s.School.Seen(ctx, "listCollectors", []value.ID{student})
}

// GivePermit names a collector on the word of a verified guardian (FR-006).
func (s *Service) GivePermit(ctx context.Context, p d.Permit, key string) (d.Permit, bool, error) {
	me, _, err := s.child(ctx, p.Student, GivePermit)
	if err != nil {
		return p, false, err
	}
	guardians, err := s.School.Guardians(ctx, p.Student, me.Today)
	if err != nil {
		return p, false, err
	}
	if !slices.ContainsFunc(guardians, func(g d.Guardian) bool { return g.ID == p.Guardian && g.Verified }) {
		return p, false, &d.FieldError{Field: "body.guardianId", Message: "Pilih wali yang sudah diverifikasi sekolah"}
	}
	return givePermit(ctx, s.Store, p, me.Account, me.At, me.Today, key)
}

// givePermit is the same for staff and guardians; the caller has decided whose word it is.
func givePermit(ctx context.Context, store Store, p d.Permit, by value.ID, at time.Time, today value.Date, key string) (d.Permit, bool, error) {
	p, err := p.Clean(today)
	if err != nil {
		return p, false, err
	}
	p.ID, p.CreatedAt = value.NewID(), at
	replay := false
	err = store.Within(ctx, func(tx Session) error {
		if err := tx.HoldChild(ctx, p.Student); err != nil {
			return err
		}
		if before, err := tx.PermitByKey(ctx, p.Student, key); !errors.Is(err, d.ErrNotFound) {
			if err == nil && !before.SameAs(p) {
				return d.ErrKeyReused
			}
			p, replay = before, true
			return err
		}
		open, err := tx.Permits(ctx, p.Student, today)
		if err != nil {
			return err
		}
		if len(open) >= d.MaxPermits {
			return d.ErrPermitLimit
		}
		if err := tx.AddPermit(ctx, p, by, key); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "preschool.collector.create", Target: "people.student", ID: p.Student, Fields: map[string]any{"firstDay": p.First.String(), "lastDay": p.Last.String(), "via": p.Via}})
	})
	return p, replay, err
}

// WithdrawPermit stops a collector from now on (FR-007).
func (s *Service) WithdrawPermit(ctx context.Context, id value.ID) error {
	var p d.Permit
	if err := s.Store.Within(ctx, func(tx Session) (err error) {
		p, err = tx.Permit(ctx, id)
		return err
	}); err != nil {
		return err
	}
	me, _, err := s.child(ctx, p.Student, WithdrawPermit)
	if err != nil {
		return err
	}
	return withdrawPermit(ctx, s.Store, p.Student, id, me.Account, me.At)
}

func withdrawPermit(ctx context.Context, store Store, student, id, by value.ID, at time.Time) error {
	return store.Within(ctx, func(tx Session) error {
		if err := tx.HoldChild(ctx, student); err != nil {
			return err
		}
		p, err := tx.Permit(ctx, id)
		if err != nil || p.Withdrawn {
			return err
		}
		if err := tx.WithdrawPermit(ctx, id, by, at); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "preschool.collector.withdraw", Target: "people.student", ID: p.Student})
	})
}
