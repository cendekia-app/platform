package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Sweep uses the persisted next_attempt_at as a delayed queue, including after a worker restart.
func (s *Store) Sweep(ctx context.Context) error {
	if s.Sender == nil {
		return nil
	}
	rows, err := s.Pool.Query(ctx, "SELECT * FROM due_units()")
	if err != nil {
		return queryError("Sweep", err)
	}
	units, err := pgx.CollectRows(rows, pgx.RowTo[value.ID])
	if err != nil {
		return queryError("Sweep", err)
	}
	for _, id := range units {
		scoped := tenancy.With(ctx, tenancy.Scope{Subject: event.RelaySubject, Write: true, Unit: id})
		var due []value.ID
		err = s.scoped(scoped, func(tx pgx.Tx) error {
			rows, e := tx.Query(scoped, `SELECT id FROM email_delivery WHERE status IN ('queued','rate_limited')
   AND next_attempt_at<=$1 ORDER BY queued_at,id LIMIT 100`, s.Clock.Now())
			if e != nil {
				return queryError("Sweep", e)
			}
			due, e = pgx.CollectRows(rows, pgx.RowTo[value.ID])
			return queryError("Sweep", e)
		})
		if err != nil {
			return err
		}
		for _, item := range due {
			if err = s.SendDue(scoped, item); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Store) Retain(ctx context.Context) error {
	rows, err := s.Pool.Query(ctx, "SELECT * FROM retention_units()")
	if err != nil {
		return queryError("Retain", err)
	}
	units, err := pgx.CollectRows(rows, pgx.RowTo[value.ID])
	if err != nil {
		return queryError("Retain", err)
	}
	now := s.Clock.Now()
	for _, unit := range units {
		scoped := tenancy.With(ctx, tenancy.Scope{Subject: "job:reconcile", Unit: unit, Write: true})
		err = s.scoped(scoped, func(tx pgx.Tx) error {
			b := &pgx.Batch{}
			b.Queue("DELETE FROM email_suppression WHERE until<=$1", now)
			b.Queue("DELETE FROM notification WHERE created_at<$1", now.Add(-180*24*time.Hour))
			b.Queue("DELETE FROM email_delivery WHERE queued_at<$1", now.Add(-90*24*time.Hour))
			b.Queue("UPDATE email_delivery SET secret_params=NULL WHERE secret_params IS NOT NULL AND queued_at<=$1", now.Add(-7*24*time.Hour))
			b.Queue("UPDATE email_delivery SET address=NULL WHERE address IS NOT NULL AND queued_at<$1", now.Add(-30*24*time.Hour))
			return tx.SendBatch(scoped, b).Close()
		})
		if err != nil {
			return fmt.Errorf("notification retention: %w", err)
		}
	}
	return nil
}
