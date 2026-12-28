package application

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/meals/internal/domain"
)

func (s Service) Write(ctx context.Context, cmd Command) (d.MealSaved, bool, error) {
	var result d.MealSaved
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
		return result, false, fmt.Errorf("encode meal change: %w", err)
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
		var p d.MealService
		if cmd.Action != PlanMeal {
			p, e = tx.Current(ctx, cmd.ID)
			if e != nil {
				return e
			}
			if p.Duty != by.Staff {
				return ErrRestricted
			}
			if cmd.Version != p.Version {
				return &Stale{Current: p.Version}
			}
		}
		if e = s.apply(ctx, by, cmd, &p); e != nil {
			return e
		}
		p.Version++
		result = d.MealSaved{ID: p.ID, Version: p.Version}
		return tx.Record(ctx, Revision{Meal: p, Caller: by, Action: cmd.Action, Key: cmd.Key, Digest: digest[:]})
	})
	return result, replay, err
}

func (s Service) apply(ctx context.Context, by Caller, cmd Command, p *d.MealService) error {
	switch body := cmd.Body.(type) {
	case d.MealPlan:
		names, err := s.School.Classes(ctx, body.Day, body.Classes)
		if err != nil {
			return err
		}
		return p.Schedule(by.Day, by.Staff, body, names)
	case d.MealCancellation:
		return p.Cancel(body)
	case d.MealReceipt:
		return p.Receive(by.Day, body)
	case d.MealHandoff:
		return p.Handoff(by.Day, body)
	case d.MealReturn:
		return p.Finish(body)
	}
	return d.ErrInvalid
}
