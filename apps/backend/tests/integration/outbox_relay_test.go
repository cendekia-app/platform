//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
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

// relayEnv is a finance outbox with a relay on the worker role, and the dead-letter records it leaves.
type relayEnv struct {
	d      *testpg.Database
	relay  *event.Relay
	bus    *event.LocalBus
	nextAt time.Time
}

func newRelayEnv(t *testing.T, max int) *relayEnv {
	t.Helper()
	ctx := t.Context()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, finance.Module)
	cfg, err := pgxpool.ParseConfig(d.WorkerURL)
	if err != nil {
		t.Fatal(err)
	}
	p, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Close)
	bus := event.NewLocalBus()
	return &relayEnv{d: d, bus: bus, nextAt: time.Now().Add(-time.Hour), relay: &event.Relay{
		Pool: p, Schemas: []string{finance.Name}, Bus: bus, Log: slog.New(slog.DiscardHandler), MaxAttempts: max,
	}}
}

// add puts one event in the outbox, after the ones added before it.
func (r *relayEnv) add(t *testing.T, payload string) value.ID {
	t.Helper()
	id := value.NewID()
	r.nextAt = r.nextAt.Add(time.Second)
	if _, err := r.d.Owner.Exec(t.Context(), `INSERT INTO finance.outbox (id, name, unit_id, occurred_at, payload)
		VALUES ($1, $2, $3, $4, $5)`, id, finance.DepositCreated, value.NewID(), r.nextAt, payload); err != nil {
		t.Fatal(err)
	}
	return id
}

func (r *relayEnv) published(t *testing.T, id value.ID) bool {
	t.Helper()
	var done bool
	if err := r.d.Owner.QueryRow(t.Context(), `SELECT published_at IS NOT NULL FROM finance.outbox WHERE id = $1`, id).Scan(&done); err != nil {
		t.Fatal(err)
	}
	return done
}

type failure struct {
	Handler, Name, Class string
	Attempts             int
	Dead                 bool
}

func (r *relayEnv) failures(t *testing.T, id value.ID) []failure {
	t.Helper()
	rows, err := r.d.Owner.Query(t.Context(), `SELECT handler, event_name, error_class, attempts, dead_at IS NOT NULL
		FROM finance.outbox_failure WHERE event_id = $1 ORDER BY handler`, id)
	if err != nil {
		t.Fatal(err)
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (f failure, err error) {
		return f, row.Scan(&f.Handler, &f.Name, &f.Class, &f.Attempts, &f.Dead)
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// TestRelayDeadLettersPoison proves a malformed event no longer blocks the outbox: a handler that marks it poison
// dead-letters it at once, the valid event after it is delivered, and the record holds no payload values.
func TestRelayDeadLettersPoison(t *testing.T) {
	t.Parallel()
	r := newRelayEnv(t, 5)
	var seen []string
	r.bus.Subscribe(finance.DepositCreated, func(_ context.Context, e event.Event) error {
		var p struct {
			Amount int `json:"amount"`
		}
		if err := json.Unmarshal(e.Payload, &p); err != nil {
			return event.Poison(fmt.Errorf("decode payload: %w", err))
		}
		seen = append(seen, string(e.Payload))
		return nil
	})
	bad := r.add(t, `{"amount":"secret-5000"}`)
	good := r.add(t, `{"amount":5000}`)

	if n, err := r.relay.RunOnce(t.Context()); err != nil || n != 2 {
		t.Fatalf("pass: %d events finished (%v), want 2", n, err)
	}
	if len(seen) != 1 || seen[0] != `{"amount": 5000}` { // jsonb normalises the spacing
		t.Fatalf("delivered %v, want only the valid event", seen)
	}
	if !r.published(t, bad) || !r.published(t, good) {
		t.Fatal("an event was left unpublished")
	}
	got := r.failures(t, bad)
	if len(got) != 1 || !got[0].Dead || got[0].Attempts != 1 || got[0].Name != finance.DepositCreated || got[0].Handler == "" || got[0].Class != "*json.UnmarshalTypeError" {
		t.Fatalf("dead letter = %+v", got)
	}
	var leaked bool
	if err := r.d.Owner.QueryRow(t.Context(), `SELECT bool_or(r::text LIKE '%secret%') FROM finance.outbox_failure r`).Scan(&leaked); err != nil || leaked {
		t.Fatalf("a payload value reached the dead-letter record (%v)", err)
	}
	if n, err := r.relay.RunOnce(t.Context()); err != nil || n != 0 {
		t.Fatalf("second pass: %d (%v), want 0", n, err)
	}
}

// TestRelayRetriesTransientErrors proves a transient failure keeps retrying, in order, and is dead-lettered only
// after MaxAttempts failures, when the next event goes on.
func TestRelayRetriesTransientErrors(t *testing.T) {
	t.Parallel()
	r := newRelayEnv(t, 3)
	var calls, delivered int
	r.bus.Subscribe(finance.DepositCreated, func(_ context.Context, e event.Event) error {
		if strings.Contains(string(e.Payload), "flaky") {
			calls++
			if calls < 3 {
				return errors.New("connection reset")
			}
		}
		delivered++
		return nil
	})
	flaky := r.add(t, `{"flaky":true}`)
	after := r.add(t, `{"amount":1}`)

	for pass := 1; pass <= 2; pass++ {
		if n, err := r.relay.RunOnce(t.Context()); err != nil || n != 0 {
			t.Fatalf("pass %d: %d finished (%v), want 0: a transient error blocks and retries", pass, n, err)
		}
		if r.published(t, flaky) || r.published(t, after) {
			t.Fatalf("pass %d published an event past a transient failure", pass)
		}
		if got := r.failures(t, flaky); len(got) != 1 || got[0].Dead || got[0].Attempts != pass {
			t.Fatalf("pass %d attempts = %+v", pass, got)
		}
	}
	if n, err := r.relay.RunOnce(t.Context()); err != nil || n != 2 {
		t.Fatalf("third pass: %d finished (%v), want 2", n, err)
	}
	if got := r.failures(t, flaky); len(got) != 0 {
		t.Fatalf("a delivered event keeps failure records: %+v", got)
	}
	_ = after
	if delivered != 2 {
		t.Fatalf("delivered %d, want 2", delivered)
	}
}

func TestRelayDeadLettersAfterMaxAttempts(t *testing.T) {
	t.Parallel()
	r := newRelayEnv(t, 3)
	var delivered []string
	r.bus.Subscribe(finance.DepositCreated, func(_ context.Context, e event.Event) error {
		if strings.Contains(string(e.Payload), "stuck") {
			return errors.New("constraint will never pass")
		}
		delivered = append(delivered, string(e.Payload))
		return nil
	})
	stuck := r.add(t, `{"stuck":true}`)
	next := r.add(t, `{"amount":2}`)
	for pass := 1; pass <= 2; pass++ {
		if n, _ := r.relay.RunOnce(t.Context()); n != 0 {
			t.Fatalf("pass %d finished %d events before the limit", pass, n)
		}
	}
	if n, err := r.relay.RunOnce(t.Context()); err != nil || n != 2 {
		t.Fatalf("pass at the limit: %d finished (%v), want 2", n, err)
	}
	got := r.failures(t, stuck)
	if len(got) != 1 || !got[0].Dead || got[0].Attempts != 3 {
		t.Fatalf("dead letter = %+v", got)
	}
	if !r.published(t, next) || len(delivered) != 1 {
		t.Fatalf("the event after the stuck one was not delivered: %v", delivered)
	}
}

// TestRelaySkipsADeadLetteredHandler proves one handler's dead letter does not stop the others: the healthy handler
// still gets the event, and a handler that failed transiently retries without the dead one running again.
func TestRelaySkipsADeadLetteredHandler(t *testing.T) {
	t.Parallel()
	r := newRelayEnv(t, 5)
	var poisonRuns, flakyRuns int
	r.bus.Subscribe(finance.DepositCreated, func(context.Context, event.Event) error {
		poisonRuns++
		return event.Poison(errors.New("bad input"))
	})
	r.bus.Subscribe(finance.DepositCreated, func(context.Context, event.Event) error {
		flakyRuns++
		if flakyRuns == 1 {
			return errors.New("timeout")
		}
		return nil
	})
	id := r.add(t, `{}`)
	if n, _ := r.relay.RunOnce(t.Context()); n != 0 {
		t.Fatalf("first pass finished %d, want 0 while a handler retries", n)
	}
	if n, err := r.relay.RunOnce(t.Context()); err != nil || n != 1 {
		t.Fatalf("second pass: %d (%v), want 1", n, err)
	}
	if poisonRuns != 1 || flakyRuns != 2 {
		t.Fatalf("poison handler ran %d times (want 1), flaky %d (want 2)", poisonRuns, flakyRuns)
	}
	dead := 0
	for _, f := range r.failures(t, id) {
		if f.Dead {
			dead++
		}
	}
	if dead != 1 || !r.published(t, id) {
		t.Fatalf("dead letters = %d, published = %v", dead, r.published(t, id))
	}
}
