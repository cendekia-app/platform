package event

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/job"
)

// RequestRelay is called only after the outbox transaction commits.
func RequestRelay(ctx context.Context, q job.Queue) error {
	return q.Enqueue(ctx, "relay", nil)
}

// Drain makes progress until no more events are ready or the task deadline arrives.
func (r *Relay) Drain(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	for {
		n, err := r.RunOnce(ctx)
		if err != nil {
			return err
		}
		if n == 0 {
			// A backed-off handler or concurrent claim can leave the oldest row unpublished.
			for _, schema := range r.Schemas {
				var pending bool
				table := pgx.Identifier{schema, "outbox"}.Sanitize()
				if err := r.Pool.QueryRow(ctx, "SELECT EXISTS(SELECT FROM "+table+" WHERE published_at IS NULL)").Scan(&pending); err != nil {
					return fmt.Errorf("check relay progress: %w", err)
				}
				if pending {
					return fmt.Errorf("relay %s has pending deliveries", schema)
				}
			}
			return nil
		}
	}
}

// Sweep records the pre-delivery count so a successful recovery remains visible.
func (r *Relay) Sweep(ctx context.Context) error {
	var total int64
	for _, schema := range r.Schemas {
		var n int64
		table := pgx.Identifier{schema, "outbox"}.Sanitize()
		if err := r.Pool.QueryRow(ctx, "SELECT count(*) FROM "+table+" WHERE published_at IS NULL AND occurred_at <= now()-interval '10 minutes'").Scan(&n); err != nil {
			return fmt.Errorf("count stale outbox rows: %w", err)
		}
		total += n
	}
	r.Log.InfoContext(ctx, "outbox-sweep", "stale_rows", total)
	return r.Drain(ctx)
}
