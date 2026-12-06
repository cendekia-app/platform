// Package event implements the transactional outbox and in-process
// subscriptions. Modules write to other modules only through events.
package event

import (
	"context"
	"encoding/json"
	"fmt"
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
// delivers at least once.
type Handler func(ctx context.Context, e Event) error

// Bus delivers events to subscribers.
type Bus interface {
	Subscribe(name string, h Handler)
	Dispatch(ctx context.Context, e Event) error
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
	sql := fmt.Sprintf(
		`INSERT INTO %s.outbox (id, name, unit_id, occurred_at, payload) VALUES ($1, $2, $3, $4, $5)`,
		pgx.Identifier{schema}.Sanitize(),
	)
	if _, err := tx.Exec(ctx, sql, e.ID, e.Name, e.UnitID, e.OccurredAt, e.Payload); err != nil {
		return fmt.Errorf("outbox insert %s: %w", e.Name, err)
	}
	return nil
}

// LocalBus dispatches events to handlers in the same process.
type LocalBus struct {
	mu       sync.RWMutex
	handlers map[string][]Handler
}

// NewLocalBus returns an empty LocalBus.
func NewLocalBus() *LocalBus { return &LocalBus{handlers: map[string][]Handler{}} }

// Subscribe registers h for events called name.
func (b *LocalBus) Subscribe(name string, h Handler) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.handlers[name] = append(b.handlers[name], h)
}

// Dispatch calls every handler subscribed to e.Name and returns the first error.
func (b *LocalBus) Dispatch(ctx context.Context, e Event) error {
	b.mu.RLock()
	hs := b.handlers[e.Name]
	b.mu.RUnlock()
	for _, h := range hs {
		if err := h(ctx, e); err != nil {
			return fmt.Errorf("handle %s: %w", e.Name, err)
		}
	}
	return nil
}
