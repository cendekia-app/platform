//go:build integration

package integration

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
)

// TestOutboxRelay proves the relay delivers every unit's events once per pass,
// each in its own unit's scope, marks them published, retries a failed one,
// and that the application role cannot see other units' outbox rows.
func TestOutboxRelay(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, finance.Module)
	unitA, unitB := value.NewID(), value.NewID()
	for _, u := range []value.ID{unitA, unitB} {
		if _, err := d.Owner.Exec(ctx, `INSERT INTO finance.outbox (id, name, unit_id, occurred_at, payload)
			VALUES ($1, $2, $3, now(), '{"schema_version":1}')`, value.NewID(), finance.DepositCreated, u); err != nil {
			t.Fatal(err)
		}
	}
	pool := func(url string) *pgxpool.Pool {
		p, err := pgxpool.New(ctx, url)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(p.Close)
		return p
	}

	var (
		mu    sync.Mutex
		units []value.ID
		fail  = true
	)
	bus := event.NewLocalBus()
	bus.Subscribe(finance.DepositCreated, func(ctx context.Context, e event.Event) error {
		mu.Lock()
		defer mu.Unlock()
		if fail {
			fail = false
			return errors.New("handler down")
		}
		s, _ := tenancy.From(ctx)
		if s.Unit != e.UnitID {
			t.Errorf("dispatched in unit %s, event belongs to %s", s.Unit, e.UnitID)
		}
		units = append(units, e.UnitID)
		return nil
	})
	log := slog.New(slog.DiscardHandler)

	app := &event.Relay{Pool: pool(d.AppURL), Schemas: []string{finance.Name}, Bus: bus, Log: log}
	// The application role may not claim outbox rows at all (no UPDATE grant), and
	// its tenancy policy would hide other units' rows anyway.
	if n, _ := app.RunOnce(ctx); n != 0 {
		t.Fatalf("application role relayed %d events, want 0", n)
	}

	relay := &event.Relay{Pool: pool(d.WorkerURL), Schemas: []string{finance.Name}, Bus: bus, Log: log}
	if n, err := relay.RunOnce(ctx); err != nil || n != 0 {
		t.Fatalf("first pass with a failing handler: %d published (%v), want 0", n, err)
	}
	if n, err := relay.RunOnce(ctx); err != nil || n != 2 {
		t.Fatalf("second pass: %d published (%v), want 2", n, err)
	}
	if n, err := relay.RunOnce(ctx); err != nil || n != 0 {
		t.Fatalf("third pass: %d published (%v), want 0", n, err)
	}
	if len(units) != 2 || units[0] == units[1] {
		t.Fatalf("delivered to units %v, want one event each for A and B", units)
	}
}

// TestInboxOnce proves a handler wrapped in event.Once runs once per event,
// however often the event is delivered.
func TestInboxOnce(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL) // tenancy only
	if _, err := d.Owner.Exec(ctx, `
		CREATE SCHEMA consumer;
		CREATE TABLE consumer.inbox (
			event_id uuid NOT NULL, handler text NOT NULL,
			unit_id uuid NOT NULL DEFAULT tenancy.current_unit(),
			processed_at timestamptz NOT NULL DEFAULT now(),
			PRIMARY KEY (event_id, handler));
		ALTER TABLE consumer.inbox ENABLE ROW LEVEL SECURITY;
		ALTER TABLE consumer.inbox FORCE ROW LEVEL SECURITY;
		CREATE POLICY inbox_tenant ON consumer.inbox USING (unit_id = (SELECT tenancy.current_unit()))
			WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
		GRANT USAGE ON SCHEMA consumer TO cendekia_app;
		GRANT SELECT, INSERT ON consumer.inbox TO cendekia_app;`); err != nil {
		t.Fatal(err)
	}
	cfg, err := pgxpool.ParseConfig(d.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = "consumer"
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	e := event.Event{ID: value.NewID(), Name: finance.DepositCreated, UnitID: value.NewID()}
	scoped := tenancy.With(ctx, tenancy.Scope{Subject: event.RelaySubject, Unit: e.UnitID, Write: true})
	runs := 0
	for range 3 {
		if err := event.Once(scoped, pool, "consumer.count", e, func(context.Context, pgx.Tx) error {
			runs++
			return nil
		}); err != nil {
			t.Fatal(err)
		}
	}
	if runs != 1 {
		t.Fatalf("handler ran %d times for one event, want 1", runs)
	}
}
