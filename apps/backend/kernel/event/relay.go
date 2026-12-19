package event

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
)

// RelaySubject is the subject of every scope the relay dispatches with.
const RelaySubject = "system:relay"

// relayBatch is how many events one claim takes from one outbox.
const relayBatch = 100

// Relay moves events from each module's outbox to the bus. Several workers can
// run it at once: each claims rows with FOR UPDATE SKIP LOCKED, so no event is
// dispatched by two workers in the same pass. Delivery is at least once (a
// crash after dispatch redelivers), so handlers record what they processed in
// their module's inbox (Once).
type Relay struct {
	// Pool connects as a member of cendekia_relay, whose policy on each outbox
	// shows every unit's events.
	Pool    *pgxpool.Pool
	Schemas []string
	Bus     Bus
	Log     *slog.Logger
}

// RunOnce dispatches up to one batch from every outbox and returns how many
// events it published. A failing handler stops that outbox's batch; the event
// stays unpublished and is retried on the next pass.
func (r *Relay) RunOnce(ctx context.Context) (int, error) {
	total := 0
	for _, schema := range r.Schemas {
		n, err := r.drain(ctx, schema)
		total += n
		if err != nil {
			return total, err
		}
	}
	return total, nil
}

func (r *Relay) drain(ctx context.Context, schema string) (int, error) {
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("relay %s: %w", schema, err)
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	table := pgx.Identifier{schema, "outbox"}.Sanitize()
	rows, err := tx.Query(ctx, `SELECT id, name, unit_id, occurred_at, payload FROM `+table+`
		WHERE published_at IS NULL ORDER BY occurred_at LIMIT $1 FOR UPDATE SKIP LOCKED`, relayBatch)
	if err != nil {
		return 0, fmt.Errorf("relay %s: claim: %w", schema, err)
	}
	events, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Event, error) {
		var e Event
		return e, row.Scan(&e.ID, &e.Name, &e.UnitID, &e.OccurredAt, &e.Payload)
	})
	if err != nil {
		return 0, fmt.Errorf("relay %s: read: %w", schema, err)
	}
	var published []any
	for _, e := range events {
		scoped := tenancy.With(ctx, tenancy.Scope{Subject: RelaySubject, Unit: e.UnitID, Write: true})
		if err := r.Bus.Dispatch(scoped, e); err != nil {
			r.Log.ErrorContext(ctx, "dispatch event", "event", e.Name, "id", e.ID, "error_type", fmt.Sprintf("%T", err))
			break
		}
		published = append(published, e.ID)
	}
	if len(published) > 0 {
		if _, err := tx.Exec(ctx, `UPDATE `+table+` SET published_at = now() WHERE id = ANY($1)`, published); err != nil {
			return 0, fmt.Errorf("relay %s: mark published: %w", schema, err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("relay %s: commit: %w", schema, err)
	}
	return len(published), nil
}

// Run calls RunOnce every interval until ctx is cancelled. A full batch is
// followed at once by the next pass, so a backlog drains without waiting.
func (r *Relay) Run(ctx context.Context, interval time.Duration) {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		n, err := r.RunOnce(ctx)
		if err != nil && ctx.Err() == nil {
			r.Log.ErrorContext(ctx, "relay pass", "error_type", fmt.Sprintf("%T", err))
		}
		if n >= relayBatch {
			continue
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}
