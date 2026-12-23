package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

const (
	eventModuleActivated = "entitlement.module_activated"
	eventModuleLapsed    = "entitlement.module_lapsed"
)

type moduleActivatedPayload struct {
	UnitID       value.ID   `json:"unit_id"`
	FoundationID value.ID   `json:"foundation_id"`
	ActivationID value.ID   `json:"activation_id"`
	Module       string     `json:"module"`
	StartsOn     value.Date `json:"starts_on"`
	EndsOn       value.Date `json:"ends_on"`
}

type moduleLapsedPayload struct {
	UnitID       value.ID   `json:"unit_id"`
	FoundationID value.ID   `json:"foundation_id"`
	ActivationID value.ID   `json:"activation_id"`
	Module       string     `json:"module"`
	EndedOn      value.Date `json:"ended_on"`
}

// NoticesResult counts how many activation and lapse events one job run wrote.
type NoticesResult struct {
	Activated int
	Lapsed    int
}

// RunNotices scans activations in console scope and publishes each start and
// lapse event at most once by committing activated_event_at / lapsed_event_at
// together with the entitlement.outbox row (FR-016, AC-015). A failed
// activation is reported without holding back the others.
func RunNotices(ctx context.Context, pool db.ConsolePool, clock value.Clock) (NoticesResult, error) {
	var res NoticesResult
	if pool.Pool == nil {
		return res, db.ErrNoConsole
	}
	ctx = tenancy.WithConsole(ctx)
	today := value.Today(clock)
	now := clock.Now()

	var toActivate []value.ID
	if err := db.InConsoleTx(ctx, pool.Pool, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT id FROM entitlement.activation
			WHERE starts_on <= $1::date AND activated_event_at IS NULL
			ORDER BY starts_on ASC, id ASC`, today)
		if err != nil {
			return fmt.Errorf("list activations to activate: %w", err)
		}
		toActivate, err = pgx.CollectRows(rows, pgx.RowTo[value.ID])
		if err != nil {
			return fmt.Errorf("collect activations to activate: %w", err)
		}
		return nil
	}); err != nil {
		return res, err
	}
	var failed []error
	for _, id := range toActivate {
		published, err := publishActivated(ctx, pool, id, today, now)
		if err != nil {
			failed = append(failed, fmt.Errorf("activation %s: %w", id, err))
		}
		if published {
			res.Activated++
		}
	}

	var toLapse []value.ID
	if err := db.InConsoleTx(ctx, pool.Pool, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT a.id FROM entitlement.activation a
			WHERE a.ends_on < $1::date AND a.lapsed_event_at IS NULL
			  AND NOT EXISTS (
			      SELECT 1 FROM entitlement.activation b
			      WHERE b.unit_id = a.unit_id AND b.module = a.module
			        AND b.starts_on <= a.ends_on + 1 AND b.ends_on > a.ends_on
			  )
			ORDER BY a.ends_on ASC, a.id ASC`, today)
		if err != nil {
			return fmt.Errorf("list activations to lapse: %w", err)
		}
		toLapse, err = pgx.CollectRows(rows, pgx.RowTo[value.ID])
		if err != nil {
			return fmt.Errorf("collect activations to lapse: %w", err)
		}
		return nil
	}); err != nil {
		return res, err
	}
	for _, id := range toLapse {
		published, err := publishLapsed(ctx, pool, id, today, now)
		if err != nil {
			failed = append(failed, fmt.Errorf("lapse %s: %w", id, err))
		}
		if published {
			res.Lapsed++
		}
	}
	return res, errors.Join(failed...)
}

func publishActivated(ctx context.Context, pool db.ConsolePool, id value.ID, today value.Date, now time.Time) (bool, error) {
	var published bool
	err := db.InConsoleTx(ctx, pool.Pool, func(tx pgx.Tx) error {
		var err error
		published, err = markActivated(ctx, tx, id, today, now)
		return err
	})
	return published && err == nil, err
}

// markActivated publishes a started activation once, inside the caller's transaction.
func markActivated(ctx context.Context, tx pgx.Tx, id value.ID, today value.Date, now time.Time) (bool, error) {
	var p moduleActivatedPayload
	err := tx.QueryRow(ctx, `
		UPDATE entitlement.activation a
		SET activated_event_at = $2
		FROM entitlement.agreement g
		WHERE a.id = $1 AND a.agreement_id = g.id
		  AND a.starts_on <= $3::date AND a.activated_event_at IS NULL
		RETURNING a.unit_id, g.foundation_id, a.id, a.module, a.starts_on, a.ends_on`,
		id, now, today).Scan(&p.UnitID, &p.FoundationID, &p.ActivationID, &p.Module, &p.StartsOn, &p.EndsOn)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("mark activation event: %w", err)
	}
	e, err := event.New(eventModuleActivated, p.UnitID, now, p)
	if err != nil {
		return false, err
	}
	if err := event.Publish(ctx, tx, "entitlement", e); err != nil {
		return false, err
	}
	return true, nil
}

func publishLapsed(ctx context.Context, pool db.ConsolePool, id value.ID, today value.Date, now time.Time) (bool, error) {
	var published bool
	err := db.InConsoleTx(ctx, pool.Pool, func(tx pgx.Tx) error {
		var p moduleLapsedPayload
		err := tx.QueryRow(ctx, `
			UPDATE entitlement.activation a
			SET lapsed_event_at = $2
			FROM entitlement.agreement g
			WHERE a.id = $1 AND a.agreement_id = g.id
			  AND a.ends_on < $3::date AND a.lapsed_event_at IS NULL
			  AND NOT EXISTS (
			      SELECT 1 FROM entitlement.activation b
			      WHERE b.unit_id = a.unit_id AND b.module = a.module
			        AND b.starts_on <= a.ends_on + 1 AND b.ends_on > a.ends_on
			  )
			RETURNING a.unit_id, g.foundation_id, a.id, a.module, a.ends_on`,
			id, now, today).Scan(&p.UnitID, &p.FoundationID, &p.ActivationID, &p.Module, &p.EndedOn)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("mark lapse event: %w", err)
		}
		e, err := event.New(eventModuleLapsed, p.UnitID, now, p)
		if err != nil {
			return err
		}
		if err := event.Publish(ctx, tx, "entitlement", e); err != nil {
			return err
		}
		published = true
		return nil
	})
	return published, err
}
