package application

import (
	"context"
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/quality/internal/domain"
)

// GrantList are the grants of the school, the newest first.
type GrantList struct {
	Items []GrantSummary
	Kind  d.Kind
	Today value.Date
}

// GrantView is a plan with everything that was recorded, the oldest day first.
type GrantView struct {
	d.Grant
	Book  d.Book
	Kind  d.Kind
	Today value.Date
}

func (s *Service) Grants(ctx context.Context) (GrantList, error) {
	var out GrantList
	me, err := s.School.Caller(ctx)
	if err != nil {
		return out, err
	}
	out.Kind, out.Today = me.Kind, me.Today
	err = s.Store.Grants(ctx, false, func(tx Grants) (err error) {
		out.Items, err = tx.Grants(ctx)
		return err
	})
	return out, err
}

func (s *Service) Grant(ctx context.Context, id value.ID) (GrantView, error) {
	return s.granted(ctx, id, false, func(Person, Grants, *GrantView) error { return nil })
}

// granted runs fn on a grant with its book and answers what fn left.
func (s *Service) granted(ctx context.Context, id value.ID, write bool, fn func(Person, Grants, *GrantView) error) (GrantView, error) {
	var out GrantView
	me, err := s.School.Caller(ctx)
	if err != nil {
		return out, err
	}
	err = s.Store.Grants(ctx, write, func(tx Grants) error {
		g, err := tx.Grant(ctx, id, write)
		if err != nil {
			return err
		}
		book, err := tx.Book(ctx, id)
		if err != nil {
			return err
		}
		out = GrantView{Grant: g, Book: book, Kind: me.Kind, Today: me.Today}
		return fn(me, tx, &out)
	})
	return out, err
}

// AddGrant starts the plan of a year and programme.
func (s *Service) AddGrant(ctx context.Context, key string, t d.GrantText) (GrantView, bool, error) {
	me, err := s.School.Caller(ctx)
	if err != nil {
		return GrantView{}, false, err
	}
	if t, err = t.Clean(me.Today); err != nil {
		return GrantView{}, false, err
	}
	g := d.Grant{ID: value.NewID(), GrantText: t, Version: 1}
	replay := false
	err = s.Store.Grants(ctx, true, func(tx Grants) error {
		id, added, err := tx.AddGrant(ctx, g, key)
		if err != nil {
			return err
		}
		if added {
			return tx.Record(ctx, Change{Action: "quality.grant.create", Target: "quality.grant", ID: id, Fields: map[string]any{"year": t.Year, "programme": string(t.Programme)}})
		}
		replay = true
		first, err := tx.Grant(ctx, id, false)
		if err == nil && first.Version == 1 && first.GrantText != t {
			err = d.ErrKeyReused
		}
		g.ID = id
		return err
	})
	if err != nil {
		return GrantView{}, false, err
	}
	out, err := s.Grant(ctx, g.ID)
	return out, replay, err
}

// change writes one step of a plan at the version the caller read.
func (s *Service) change(ctx context.Context, id value.ID, version int32, action string, step func(Person, *GrantView) error, save func(Grants, d.Grant) error) (GrantView, error) {
	return s.granted(ctx, id, true, func(me Person, tx Grants, v *GrantView) error {
		if err := atVersion(v.Version, version); err != nil {
			return err
		}
		if err := step(me, v); err != nil {
			return err
		}
		if err := save(tx, v.Grant); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: action, Target: "quality.grant", ID: id, Fields: map[string]any{"year": v.Year, "programme": string(v.Programme)}})
	})
}

func (s *Service) saveGrant(ctx context.Context) func(Grants, d.Grant) error {
	return func(tx Grants, g d.Grant) error { return tx.SaveGrant(ctx, g) }
}

// SaveGrant changes the amounts of a draft.
func (s *Service) SaveGrant(ctx context.Context, id value.ID, version int32, t d.GrantText) (GrantView, error) {
	return s.change(ctx, id, version, "quality.grant.update", func(_ Person, v *GrantView) error {
		return v.Change(t, v.Book)
	}, s.saveGrant(ctx))
}

// PlanGrant replaces the items of a draft.
func (s *Service) PlanGrant(ctx context.Context, id value.ID, version int32, items []d.GrantItem) (GrantView, error) {
	return s.change(ctx, id, version, "quality.grant.plan", func(me Person, v *GrantView) error {
		return v.Plan(me.Kind, items, v.Book)
	}, func(tx Grants, g d.Grant) error {
		if err := tx.SaveGrant(ctx, g); err != nil {
			return err
		}
		return tx.SaveItems(ctx, g)
	})
}

// ApproveGrant fixes the plan that the school and its committee agreed on.
func (s *Service) ApproveGrant(ctx context.Context, id value.ID, version int32, metOn value.Date, reason string) (GrantView, error) {
	return s.change(ctx, id, version, "quality.grant.approve", func(me Person, v *GrantView) error {
		return v.Approve(me.Kind, metOn, reason, me.Today)
	}, s.saveGrant(ctx))
}

func (s *Service) ReopenGrant(ctx context.Context, id value.ID, version int32) (GrantView, error) {
	return s.change(ctx, id, version, "quality.grant.reopen", func(_ Person, v *GrantView) error { return v.Reopen() }, s.saveGrant(ctx))
}

// ReportSent notes when a report went to the government. No day takes the note back.
func (s *Service) ReportSent(ctx context.Context, id value.ID, version int32, stage d.Stage, on *value.Date) (GrantView, error) {
	return s.change(ctx, id, version, "quality.grant.report", func(me Person, v *GrantView) error {
		return v.Sent(me.Kind, stage, on, me.Today)
	}, s.saveGrant(ctx))
}

// AddRecord records money that came in or was spent.
func (s *Service) AddRecord(ctx context.Context, grant value.ID, key string, t d.RecordText) (GrantView, bool, error) {
	return s.record(ctx, grant, key, "quality.grant_record.create", func(first d.Record) bool { return first.Same(t) },
		func(me Person, v *GrantView) (d.Record, error) {
			clean, err := t.Check(v.Grant, v.Book, me.Today)
			return d.Record{ID: value.NewID(), RecordText: clean}, err
		})
}

// ReverseRecord cancels a record with its mirror.
func (s *Service) ReverseRecord(ctx context.Context, grant, id value.ID, key, reason string) (GrantView, bool, error) {
	return s.record(ctx, grant, key, "quality.grant_record.reverse", func(first d.Record) bool { return first.Reverses != nil && *first.Reverses == id },
		func(_ Person, v *GrantView) (d.Record, error) {
			r, known := v.Book.Find(id)
			if !known {
				return r, d.ErrNotFound
			}
			return r.Mirror(v.Grant, v.Book, reason)
		})
}

// record adds a line to the cash book while nobody else does. The same key answers what it recorded first.
func (s *Service) record(ctx context.Context, grant value.ID, key, action string, same func(d.Record) bool, draw func(Person, *GrantView) (d.Record, error)) (GrantView, bool, error) {
	replay := false
	out, err := s.granted(ctx, grant, true, func(me Person, tx Grants, v *GrantView) error {
		first, err := tx.Earlier(ctx, grant, me.Account, key)
		if err == nil {
			if !same(first) {
				return d.ErrKeyReused
			}
			replay = true
			return nil
		}
		if !errors.Is(err, d.ErrNotFound) {
			return err
		}
		r, err := draw(me, v)
		if err != nil {
			return err
		}
		r.By = me.Account
		if err := tx.AddRecord(ctx, grant, r, key); err != nil {
			return err
		}
		if v.Book, err = tx.Book(ctx, grant); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: action, Target: "quality.grant", ID: grant, Fields: map[string]any{"record": r.ID.String(), "day": r.Day.String()}})
	})
	return out, replay, err
}
