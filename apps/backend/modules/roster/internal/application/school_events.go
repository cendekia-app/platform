package application

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"
)

// maxCalendarDays bounds one calendar read: a school year with its edges.
const maxCalendarDays = 400

// SchoolEventStore persists the caller unit's school events.
type SchoolEventStore interface {
	// Events returns the events that touch period, by start day, then id.
	Events(ctx context.Context, period domain.Period) ([]domain.SchoolEvent, error)
	// Write runs fn in one transaction. fn's error rolls it back.
	Write(ctx context.Context, fn func(SchoolEventWriter) error) error
}

// SchoolEventWriter is the store inside SchoolEventStore.Write.
type SchoolEventWriter interface {
	// Event returns one event, removed ones included, or
	// domain.ErrSchoolEventNotFound.
	Event(ctx context.Context, id value.ID) (domain.SchoolEvent, error)
	// Insert stores a new event.
	Insert(ctx context.Context, event domain.SchoolEvent) error
	// Update stores after, if the stored version is still before's.
	Update(ctx context.Context, before, after domain.SchoolEvent) error
	// Replay returns the event an earlier request with key created. found is
	// false for a new key; ErrIdempotencyKeyReused means the key belongs to a
	// different request.
	Replay(ctx context.Context, key string, request []byte) (created domain.SchoolEvent, found bool, err error)
	// Remember keeps event as the response to replay for key.
	Remember(ctx context.Context, key string, request []byte, event domain.SchoolEvent) error
}

// SchoolEvents holds the school calendar use cases (FR-074, FR-075).
type SchoolEvents struct{ store SchoolEventStore }

// NewSchoolEvents returns the school calendar use cases backed by store.
func NewSchoolEvents(store SchoolEventStore) *SchoolEvents { return &SchoolEvents{store: store} }

// List returns the events that touch period.
func (s *SchoolEvents) List(ctx context.Context, period domain.Period) ([]domain.SchoolEvent, error) {
	if period.End.Before(period.Start) || !period.End.Before(period.Start.AddDays(maxCalendarDays)) {
		return nil, &domain.FieldError{Location: "query.to", Message: "Pilih rentang tanggal yang benar, paling lama 400 hari"}
	}
	events, err := s.store.Events(ctx, period)
	if err != nil {
		return nil, fmt.Errorf("list school events: %w", err)
	}
	return events, nil
}

// Create puts one event on the calendar. Retrying with the same key returns it
// as the first request returned it.
func (s *SchoolEvents) Create(ctx context.Context, key string, details domain.EventDetails) (domain.SchoolEvent, error) {
	request, err := json.Marshal(struct {
		Op      string
		Details domain.EventDetails
	}{"create school event", details})
	if err != nil {
		return domain.SchoolEvent{}, fmt.Errorf("school event request: %w", err)
	}
	var out domain.SchoolEvent
	err = s.store.Write(ctx, func(w SchoolEventWriter) error {
		created, found, err := w.Replay(ctx, key, request)
		if err != nil || found {
			out = created
			return err
		}
		if out, err = domain.NewSchoolEvent(details); err != nil {
			return err
		}
		if err := w.Insert(ctx, out); err != nil {
			return err
		}
		return w.Remember(ctx, key, request, out)
	})
	if err != nil {
		return domain.SchoolEvent{}, fmt.Errorf("create school event: %w", err)
	}
	return out, nil
}

// Change replaces an event's details.
func (s *SchoolEvents) Change(ctx context.Context, id value.ID, version int32, details domain.EventDetails) (domain.SchoolEvent, error) {
	return s.update(ctx, id, func(e domain.SchoolEvent) (domain.SchoolEvent, error) { return e.Change(version, details) })
}

// Remove takes an event off the calendar.
func (s *SchoolEvents) Remove(ctx context.Context, id value.ID, version int32) (domain.SchoolEvent, error) {
	return s.update(ctx, id, func(e domain.SchoolEvent) (domain.SchoolEvent, error) { return e.Remove(version) })
}

func (s *SchoolEvents) update(ctx context.Context, id value.ID, apply func(domain.SchoolEvent) (domain.SchoolEvent, error)) (domain.SchoolEvent, error) {
	var out domain.SchoolEvent
	err := s.store.Write(ctx, func(w SchoolEventWriter) error {
		before, err := w.Event(ctx, id)
		if err != nil {
			return err
		}
		if out, err = apply(before); err != nil {
			return err
		}
		return w.Update(ctx, before, out)
	})
	if err != nil {
		return domain.SchoolEvent{}, fmt.Errorf("update school event: %w", err)
	}
	return out, nil
}
