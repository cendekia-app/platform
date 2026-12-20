package event

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// RelaySubject is the subject of every scope the relay dispatches with.
const RelaySubject = "system:relay"

// relayBatch is how many events one claim takes from one outbox.
const relayBatch = 100

// defaultMaxAttempts is how many times a handler may fail on one event before the relay gives up on it.
const defaultMaxAttempts = 10

// Relay moves events from each module's outbox to the bus. Several workers can
// run it at once: each claims rows with FOR UPDATE SKIP LOCKED, so no event is
// dispatched by two workers in the same pass. Delivery is at least once (a
// crash after dispatch redelivers), so handlers record what they processed in
// their module's inbox (Once).
//
// A handler that fails does not block its outbox forever. The relay counts the
// failures of each (event, handler) in the module's outbox_failure table. A
// handler error marked with Poison, one no retry can cure, is dead-lettered at
// once; any other error is transient: it stops the outbox's batch and the event
// is retried on the next pass, until the handler has failed MaxAttempts times
// and is dead-lettered too. A dead letter keeps the handler, the event's ID,
// name and unit and the error's class, never the payload or the error text, and
// is logged at error level for an alert. The event then counts as finished, the
// dead-lettered handler is skipped from then on, and the events after it flow.
type Relay struct {
	// Pool connects as a member of cendekia_relay, whose policy on each outbox
	// shows every unit's events.
	Pool    *pgxpool.Pool
	Schemas []string
	Bus     Bus
	Log     *slog.Logger
	// MaxAttempts is how many failures of one handler on one event are retried
	// before it is dead-lettered. Zero means 10.
	MaxAttempts int
}

func (r *Relay) maxAttempts() int {
	if r.MaxAttempts > 0 {
		return r.MaxAttempts
	}
	return defaultMaxAttempts
}

// RunOnce dispatches up to one batch from every outbox and returns how many
// events it finished: delivered to every handler, or left with dead letters
// for the handlers that cannot take them. A transient failure stops that
// outbox's batch; the event stays unpublished and is retried on the next pass.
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
	history, err := r.loadFailures(ctx, tx, table, events)
	if err != nil {
		return 0, fmt.Errorf("relay %s: %w", schema, err)
	}
	var finished []any
	for _, e := range events {
		done, err := r.deliver(ctx, tx, table, e, history[e.ID])
		if err != nil {
			return 0, fmt.Errorf("relay %s: %w", schema, err)
		}
		if !done {
			break
		}
		finished = append(finished, e.ID)
	}
	if len(finished) > 0 {
		if _, err := tx.Exec(ctx, `UPDATE `+table+` SET published_at = now() WHERE id = ANY($1)`, finished); err != nil {
			return 0, fmt.Errorf("relay %s: mark published: %w", schema, err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("relay %s: commit: %w", schema, err)
	}
	return len(finished), nil
}

// handlerHistory is what is known of one event's handlers: failures so far, and which are dead-lettered.
type handlerHistory struct {
	attempts map[string]int
	dead     []string
}

// loadFailures reads the failure records of the claimed events.
func (r *Relay) loadFailures(ctx context.Context, tx pgx.Tx, outbox string, events []Event) (map[value.ID]*handlerHistory, error) {
	history := map[value.ID]*handlerHistory{}
	if len(events) == 0 {
		return history, nil
	}
	ids := make([]value.ID, len(events))
	for i, e := range events {
		ids[i] = e.ID
	}
	rows, err := tx.Query(ctx, `SELECT event_id, handler, attempts, dead_at IS NOT NULL FROM `+failureTable(outbox)+`
		WHERE event_id = ANY($1)`, ids)
	if err != nil {
		return nil, fmt.Errorf("read failures: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var (
			id       value.ID
			handler  string
			attempts int
			dead     bool
		)
		if err := rows.Scan(&id, &handler, &attempts, &dead); err != nil {
			return nil, fmt.Errorf("read failures: %w", err)
		}
		h := history[id]
		if h == nil {
			h = &handlerHistory{attempts: map[string]int{}}
			history[id] = h
		}
		h.attempts[handler] = attempts
		if dead {
			h.dead = append(h.dead, handler)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read failures: %w", err)
	}
	return history, nil
}

// failureTable is the failure table next to an outbox, both already quoted.
func failureTable(outbox string) string {
	return strings.TrimSuffix(outbox, `"outbox"`) + `"outbox_failure"`
}

// deliver dispatches one event and records what its handlers did. It returns false when a transient failure must
// stop the batch, true when the event is finished.
func (r *Relay) deliver(ctx context.Context, tx pgx.Tx, outbox string, e Event, h *handlerHistory) (bool, error) {
	if h == nil {
		h = &handlerHistory{attempts: map[string]int{}}
	}
	scoped := tenancy.With(ctx, tenancy.Scope{Subject: RelaySubject, Unit: e.UnitID, Write: true})
	if len(h.dead) > 0 {
		scoped = WithSkipped(scoped, h.dead)
	}
	err := r.Bus.Dispatch(scoped, e)
	if err == nil {
		if len(h.attempts) > len(h.dead) { // some handler failed before and has now succeeded
			if _, err := tx.Exec(ctx, `DELETE FROM `+failureTable(outbox)+` WHERE event_id = $1 AND dead_at IS NULL`, e.ID); err != nil {
				return false, fmt.Errorf("clear failures: %w", err)
			}
		}
		return true, nil
	}
	var d *DispatchError
	if !errors.As(err, &d) { // a bus that does not say which handler failed
		d = &DispatchError{Event: e.Name, Failures: []HandlerFailure{{Handler: "unknown", Err: err}}}
	}
	retry := false
	for _, f := range d.Failures {
		attempts := h.attempts[f.Handler] + 1
		dead := IsPoison(f.Err) || attempts >= r.maxAttempts()
		if _, err := tx.Exec(ctx, `INSERT INTO `+failureTable(outbox)+`
			(event_id, handler, event_name, unit_id, attempts, error_class, dead_at)
			VALUES ($1, $2, $3, $4, $5, $6, CASE WHEN $7 THEN now() END)
			ON CONFLICT (event_id, handler) DO UPDATE SET attempts = EXCLUDED.attempts,
				error_class = EXCLUDED.error_class, last_failed_at = now(), dead_at = EXCLUDED.dead_at`,
			e.ID, f.Handler, e.Name, e.UnitID, attempts, ErrorClass(f.Err), dead); err != nil {
			return false, fmt.Errorf("record failure: %w", err)
		}
		if dead {
			r.Log.ErrorContext(ctx, "event dead-lettered", "event", e.Name, "id", e.ID, "handler", f.Handler,
				"attempts", attempts, "poison", IsPoison(f.Err), "error_class", ErrorClass(f.Err))
			continue
		}
		retry = true
		r.Log.WarnContext(ctx, "dispatch event", "event", e.Name, "id", e.ID, "handler", f.Handler,
			"attempts", attempts, "error_class", ErrorClass(f.Err))
	}
	return !retry, nil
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
