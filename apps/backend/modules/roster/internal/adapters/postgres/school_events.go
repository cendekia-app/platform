package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"
)

// SchoolEventStore is the PostgreSQL application.SchoolEventStore.
type SchoolEventStore struct {
	pool  *pgxpool.Pool
	trail audit.Service
}

var _ application.SchoolEventStore = (*SchoolEventStore)(nil)

// NewSchoolEventStore returns a SchoolEventStore backed by roster's pool.
// Writes fail without a trail.
func NewSchoolEventStore(pool *pgxpool.Pool, trail audit.Service) *SchoolEventStore {
	return &SchoolEventStore{pool: pool, trail: trail}
}

// Events implements application.SchoolEventStore.
func (s *SchoolEventStore) Events(ctx context.Context, period domain.Period) ([]domain.SchoolEvent, error) {
	var events []domain.SchoolEvent
	err := inTx(ctx, s.pool, func(q *Queries, unit value.ID) error {
		rows, err := q.SchoolEvents(ctx, SchoolEventsParams{
			UnitID: unit, Since: db.RequiredDate(period.Start), Until: db.RequiredDate(period.End),
		})
		if err != nil {
			return fmt.Errorf("read school events: %w", err)
		}
		events = make([]domain.SchoolEvent, len(rows))
		for i, r := range rows {
			events[i] = domain.SchoolEvent{ID: r.ID, Version: r.Version, EventDetails: domain.EventDetails{
				Title: r.Title, Kind: domain.EventKind(r.Kind), Note: r.Note,
				Period: domain.Period{Start: db.ReadDate(r.StartsOn), End: db.ReadDate(r.EndsOn)},
			}}
		}
		return nil
	})
	return events, err
}

// Write implements application.SchoolEventStore: one transaction holding the
// unit's school-event lock, so a repeated request waits for the first.
func (s *SchoolEventStore) Write(ctx context.Context, fn func(application.SchoolEventWriter) error) error {
	return inTx(ctx, s.pool, func(q *Queries, unit value.ID) error {
		if err := q.LockSchoolEvents(ctx, "roster.school_event:"+unit.String()); err != nil {
			return fmt.Errorf("lock school events: %w", err)
		}
		return fn(&eventWriter{q: q, unit: unit, trail: s.trail})
	})
}

// eventWriter is application.SchoolEventWriter inside one locked transaction.
type eventWriter struct {
	q     *Queries
	unit  value.ID
	trail audit.Service
}

func (w *eventWriter) Event(ctx context.Context, id value.ID) (domain.SchoolEvent, error) {
	r, err := w.q.SchoolEvent(ctx, SchoolEventParams{UnitID: w.unit, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.SchoolEvent{}, domain.ErrSchoolEventNotFound
	}
	if err != nil {
		return domain.SchoolEvent{}, fmt.Errorf("read school event: %w", err)
	}
	return domain.SchoolEvent{ID: r.ID, Removed: r.Removed, Version: r.Version, EventDetails: domain.EventDetails{
		Title: r.Title, Kind: domain.EventKind(r.Kind), Note: r.Note,
		Period: domain.Period{Start: db.ReadDate(r.StartsOn), End: db.ReadDate(r.EndsOn)},
	}}, nil
}

func (w *eventWriter) Insert(ctx context.Context, e domain.SchoolEvent) error {
	err := w.q.InsertSchoolEvent(ctx, InsertSchoolEventParams{
		ID: e.ID, Title: e.Title, Kind: string(e.Kind), Note: e.Note, Version: e.Version,
		StartsOn: db.RequiredDate(e.Period.Start), EndsOn: db.RequiredDate(e.Period.End),
	})
	if err != nil {
		return fmt.Errorf("insert school event: %w", err)
	}
	return recordSetup(ctx, w.trail, w.q, "roster.school_event", "create", e.ID, nil, eventFields(e))
}

func (w *eventWriter) Update(ctx context.Context, before, after domain.SchoolEvent) error {
	n, err := w.q.UpdateSchoolEvent(ctx, UpdateSchoolEventParams{
		ID: after.ID, Title: after.Title, Kind: string(after.Kind), Note: after.Note,
		StartsOn: db.RequiredDate(after.Period.Start), EndsOn: db.RequiredDate(after.Period.End),
		Removed: after.Removed, Version: after.Version, Previous: before.Version,
	})
	if err != nil {
		return fmt.Errorf("update school event: %w", err)
	}
	if n == 0 {
		return domain.ErrVersionMismatch
	}
	op := "update"
	if after.Removed {
		op = "remove"
	}
	return recordSetup(ctx, w.trail, w.q, "roster.school_event", op, after.ID, eventFields(before), eventFields(after))
}

// Replay and Remember keep the event itself: its field names are the stored
// format for the seven days a key lives.
func (w *eventWriter) Replay(ctx context.Context, key string, request []byte) (domain.SchoolEvent, bool, error) {
	var created domain.SchoolEvent
	found, err := savedResponse(ctx, w.q, key, request, &created)
	return created, found, err
}

func (w *eventWriter) Remember(ctx context.Context, key string, request []byte, e domain.SchoolEvent) error {
	return saveResponse(ctx, w.q, key, request, e)
}
