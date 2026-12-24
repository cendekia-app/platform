// Package event implements the transactional outbox and in-process
// subscriptions. Modules write to other modules only through events.
package event

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Event is a fact a module has published, named "<module>.<object>_<action>",
// for example "finance.deposit_created".
type Event struct {
	ID         value.ID        `json:"id"`
	Name       string          `json:"name"`
	UnitID     value.ID        `json:"unit_id"`
	OccurredAt time.Time       `json:"occurred_at"`
	Payload    json.RawMessage `json:"payload"`
}

// Handler reacts to one event. Handlers must be idempotent: the outbox
// delivers at least once. A handler returns an error only for a failure a retry
// can cure; an error that no retry can cure is marked with Poison.
type Handler func(ctx context.Context, e Event) error

// Bus delivers events to subscribers.
type Bus interface {
	// Subscribe registers h for events called name. handler is its stable name, "<module>.<what it does>", kept in
	// failure records and dead letters; a name used twice for one event is an error.
	Subscribe(name, handler string, h Handler) error
	// Dispatch runs every handler of e, except those named by WithSkipped. When handlers fail it returns a
	// *DispatchError that lists each failure with its handler.
	Dispatch(ctx context.Context, e Event) error
}

type skippedKey struct{}

// WithSkipped returns a context that makes Dispatch leave out the named handlers: the relay uses it for handlers
// it has dead-lettered for the event.
func WithSkipped(ctx context.Context, handlers []string) context.Context {
	return context.WithValue(ctx, skippedKey{}, handlers)
}

func skipped(ctx context.Context) []string {
	s, _ := ctx.Value(skippedKey{}).([]string)
	return s
}

// New builds an Event with a fresh ID and the payload encoded as JSON.
func New(name string, unit value.ID, at time.Time, payload any) (Event, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return Event{}, fmt.Errorf("event %s: %w", name, err)
	}
	return Event{ID: value.NewID(), Name: name, UnitID: unit, OccurredAt: at, Payload: raw}, nil
}

// Publish stores the event in the module's outbox table inside the caller's
// transaction, so the event exists if and only if the business change commits.
// The worker's Relay reads the outbox and calls Bus.Dispatch.
func Publish(ctx context.Context, tx pgx.Tx, schema string, e Event) error {
	if _, err := tx.Exec(ctx, outboxInsert(schema), e.ID, e.Name, e.UnitID, e.OccurredAt, e.Payload); err != nil {
		return fmt.Errorf("outbox insert %s: %w", e.Name, err)
	}
	return nil
}

// Queue is Publish for a caller that writes many rows in one trip. The caller sends the batch in its own transaction.
func Queue(b *pgx.Batch, schema string, e Event) {
	b.Queue(outboxInsert(schema), e.ID, e.Name, e.UnitID, e.OccurredAt, e.Payload)
}

func outboxInsert(schema string) string {
	return fmt.Sprintf(`INSERT INTO %s.outbox (id, name, unit_id, occurred_at, payload) VALUES ($1, $2, $3, $4, $5)`,
		pgx.Identifier{schema}.Sanitize())
}

// LocalBus dispatches events to handlers in the same process.
type LocalBus struct {
	mu       sync.RWMutex
	handlers map[string][]subscription
}

// subscription is a handler with the name it is known by in dead letters.
type subscription struct {
	name string
	fn   Handler
}

// NewLocalBus returns an empty LocalBus.
func NewLocalBus() *LocalBus { return &LocalBus{handlers: map[string][]subscription{}} }

// Subscribe registers h for events called name under the stable handler name. A second handler with the same name
// for the same event is refused, so a name always means one handler.
func (b *LocalBus) Subscribe(name, handler string, h Handler) error {
	if handler == "" || h == nil {
		return fmt.Errorf("subscribe %s: a handler needs a name and a function", name)
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if slices.ContainsFunc(b.handlers[name], func(s subscription) bool { return s.name == handler }) {
		return fmt.Errorf("subscribe %s: handler %q is already registered", name, handler)
	}
	b.handlers[name] = append(b.handlers[name], subscription{name: handler, fn: h})
	return nil
}

// Dispatch calls every handler subscribed to e.Name that is not skipped, and returns a *DispatchError for the ones
// that failed. A failing handler does not stop the others: handlers are idempotent, and one handler's poison event
// must not keep another from seeing it.
func (b *LocalBus) Dispatch(ctx context.Context, e Event) error {
	b.mu.RLock()
	hs := b.handlers[e.Name]
	b.mu.RUnlock()
	skip := skipped(ctx)
	var failed *DispatchError
	for _, h := range hs {
		if slices.Contains(skip, h.name) {
			continue
		}
		if err := h.fn(ctx, e); err != nil {
			if failed == nil {
				failed = &DispatchError{Event: e.Name}
			}
			failed.Failures = append(failed.Failures, HandlerFailure{Handler: h.name, Err: err})
		}
	}
	if failed != nil {
		return failed
	}
	return nil
}
