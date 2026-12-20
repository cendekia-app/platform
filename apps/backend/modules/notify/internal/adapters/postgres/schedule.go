package postgres

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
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
	rows, err := s.Pool.Query(ctx, "SELECT * FROM due_units() ORDER BY 1")
	if err != nil {
		return queryError("Sweep", err)
	}
	units, err := pgx.CollectRows(rows, pgx.RowTo[value.ID])
	if err != nil {
		return queryError("Sweep", err)
	}
	var failures []error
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
			slog.ErrorContext(ctx, "list due deliveries", "unit", id, "error_class", event.ErrorClass(err))
			failures = append(failures, err)
			continue
		}
		for _, item := range due {
			if err = s.SendDue(scoped, item); err != nil {
				slog.ErrorContext(ctx, "send due delivery", "unit", id, "error_class", event.ErrorClass(err))
				failures = append(failures, err)
			}
		}
	}
	return errors.Join(failures...)
}

func (s *Store) Retain(ctx context.Context) error {
	rows, err := s.Pool.Query(ctx, "SELECT * FROM retention_units() ORDER BY 1")
	if err != nil {
		return queryError("Retain", err)
	}
	units, err := pgx.CollectRows(rows, pgx.RowTo[value.ID])
	if err != nil {
		return queryError("Retain", err)
	}
	now := s.Clock.Now()
	var failures []error
	for _, unit := range units {
		scoped := tenancy.With(ctx, tenancy.Scope{Subject: "job:reconcile", Unit: unit, Write: true})
		err = s.scoped(scoped, func(tx pgx.Tx) error {
			b := &pgx.Batch{}
			b.Queue("DELETE FROM email_suppression WHERE until<=$1", now)
			b.Queue("DELETE FROM inbox WHERE processed_at<$1", now.Add(-180*24*time.Hour))
			b.Queue("DELETE FROM outbox WHERE published_at<$1", now.Add(-180*24*time.Hour))
			b.Queue("DELETE FROM notification WHERE created_at<$1", now.Add(-180*24*time.Hour))
			b.Queue("DELETE FROM email_delivery WHERE queued_at<$1", now.Add(-90*24*time.Hour))
			b.Queue("UPDATE email_delivery SET secret_params=NULL WHERE secret_params IS NOT NULL AND queued_at<=$1", now.Add(-7*24*time.Hour))
			b.Queue("UPDATE email_delivery SET address=NULL WHERE address IS NOT NULL AND queued_at<$1", now.Add(-30*24*time.Hour))
			return tx.SendBatch(scoped, b).Close()
		})
		if err != nil {
			slog.ErrorContext(ctx, "notification retention", "unit", unit, "error_class", event.ErrorClass(err))
			failures = append(failures, fmt.Errorf("notification retention: %w", err))
		}
	}
	return errors.Join(failures...)
}
