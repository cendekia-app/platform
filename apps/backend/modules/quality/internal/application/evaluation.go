package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/quality/internal/domain"
)

// EvaluationYears are the years a school judged, the newest first, and how many items a year has.
type EvaluationYears struct {
	Years []EvaluationSummary
	Items int32
	Today value.Date
}

// EvaluationView is one year with the items of the school's level.
type EvaluationView struct {
	d.Evaluation
	Items        []d.Item
	Improvements []d.Improvement
}

func (s *Service) Evaluations(ctx context.Context) (EvaluationYears, error) {
	var out EvaluationYears
	me, err := s.School.Caller(ctx)
	if err != nil {
		return out, err
	}
	out.Today, out.Items = me.Today, int32(len(d.Items(me.Kind.Family))) //nolint:gosec // The items of the decree.
	err = s.Store.Evaluations(ctx, false, func(tx Evaluations) (err error) {
		out.Years, err = tx.Years(ctx)
		return err
	})
	return out, err
}

func (s *Service) Evaluation(ctx context.Context, year int32) (EvaluationView, error) {
	var out EvaluationView
	me, err := s.School.Caller(ctx)
	if err != nil {
		return out, err
	}
	err = s.Store.Evaluations(ctx, false, func(tx Evaluations) error {
		out.Items = d.Items(me.Kind.Family)
		if out.Evaluation, err = tx.Evaluation(ctx, year, false); err != nil {
			return err
		}
		out.Improvements, err = tx.Improvements(ctx, year)
		return err
	})
	return out, err
}

// judging runs fn on the held evaluation of a year that a school may still write about.
func (s *Service) judging(ctx context.Context, year int32, fn func(Person, Evaluations, []d.Item, *d.Evaluation) error) (d.Evaluation, error) {
	var e d.Evaluation
	me, err := s.School.Caller(ctx)
	if err != nil {
		return e, err
	}
	if !d.Near(year, me.Today) {
		return e, d.ErrNotFound
	}
	err = s.Store.Evaluations(ctx, true, func(tx Evaluations) (err error) {
		if e, err = tx.Evaluation(ctx, year, true); err != nil {
			return err
		}
		return fn(me, tx, d.Items(me.Kind.Family), &e)
	})
	return e, err
}

// Judge saves the level and evidence of one item.
func (s *Service) Judge(ctx context.Context, year int32, j d.Judgement) (d.Judgement, error) {
	_, err := s.judging(ctx, year, func(me Person, tx Evaluations, items []d.Item, e *d.Evaluation) (err error) {
		if j, err = e.Judge(items, j); err != nil {
			return err
		}
		if err := tx.SaveJudgement(ctx, year, j); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "quality.evaluation.update", Target: "quality.evaluation", ID: me.Unit, Fields: map[string]any{"year": year, "item": j.Number}})
	})
	return j, err
}

func (s *Service) Finish(ctx context.Context, year, version int32) (EvaluationView, error) {
	return s.turn(ctx, year, version, "quality.evaluation.finish", func(me Person, items []d.Item, e *d.Evaluation) error {
		return e.Finish(items, me.Today)
	})
}

func (s *Service) Reopen(ctx context.Context, year, version int32) (EvaluationView, error) {
	return s.turn(ctx, year, version, "quality.evaluation.reopen", func(_ Person, _ []d.Item, e *d.Evaluation) error { return e.Reopen() })
}

func (s *Service) turn(ctx context.Context, year, version int32, action string, step func(Person, []d.Item, *d.Evaluation) error) (EvaluationView, error) {
	_, err := s.judging(ctx, year, func(me Person, tx Evaluations, items []d.Item, e *d.Evaluation) error {
		if err := atVersion(e.Version, version); err != nil {
			return err
		}
		if err := step(me, items, e); err != nil {
			return err
		}
		if err := tx.SaveEvaluation(ctx, *e); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: action, Target: "quality.evaluation", ID: me.Unit, Fields: map[string]any{"year": year}})
	})
	if err != nil {
		return EvaluationView{}, err
	}
	return s.Evaluation(ctx, year)
}

// AddImprovement writes down what the school will do about an item.
func (s *Service) AddImprovement(ctx context.Context, key string, year int32, t d.ImprovementText) (d.Improvement, bool, error) {
	var out d.Improvement
	replay := false
	_, err := s.judging(ctx, year, func(me Person, tx Evaluations, items []d.Item, _ *d.Evaluation) error {
		clean, err := t.Clean(items, me.Today)
		if err != nil {
			return err
		}
		out = d.Improvement{ID: value.NewID(), ImprovementText: clean, Year: year, Version: 1}
		id, added, err := tx.AddImprovement(ctx, out, key)
		if err != nil {
			return err
		}
		if !added {
			replay = true
			first, err := tx.Improvement(ctx, id)
			if err == nil && first.Version == 1 && !first.Same(out) {
				err = d.ErrKeyReused
			}
			out = first
			return err
		}
		return tx.Record(ctx, Change{Action: "quality.improvement.create", Target: "quality.improvement", ID: id, Fields: map[string]any{"year": year, "item": clean.Item}})
	})
	return out, replay, err
}

// SaveImprovement changes an improvement or marks it done.
func (s *Service) SaveImprovement(ctx context.Context, id value.ID, version int32, t d.ImprovementText) (d.Improvement, error) {
	var out d.Improvement
	me, err := s.School.Caller(ctx)
	if err != nil {
		return out, err
	}
	err = s.Store.Evaluations(ctx, true, func(tx Evaluations) (err error) {
		if out, err = tx.Improvement(ctx, id); err != nil {
			return err
		}
		if err := atVersion(out.Version, version); err != nil {
			return err
		}
		if out.ImprovementText, err = t.Clean(d.Items(me.Kind.Family), me.Today); err != nil {
			return err
		}
		out.Version++
		if err := tx.SaveImprovement(ctx, out); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "quality.improvement.update", Target: "quality.improvement", ID: id, Fields: map[string]any{"done": out.DoneOn != nil, "cancelled": out.Cancelled}})
	})
	return out, err
}
