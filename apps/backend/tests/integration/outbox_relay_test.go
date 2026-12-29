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
	mustSubscribe(t, bus, "test.deliver", func(ctx context.Context, e event.Event) error {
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

	relay := &event.Relay{Pool: pool(d.WorkerURL), Schemas: []string{finance.Name}, Bus: bus, Log: log, Backoff: func(int) time.Duration { return 0 }}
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

func mustSubscribe(t *testing.T, bus event.Bus, handler string, h event.Handler) {
	t.Helper()
	if err := bus.Subscribe(finance.DepositCreated, handler, h); err != nil {
		t.Fatal(err)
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
		DeadAfter: time.Nanosecond,                      // the window has its own test
		Backoff:   func(int) time.Duration { return 0 }, // passes run back to back; the backoff has its own test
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
	mustSubscribe(t, r.bus, "test.decode", func(_ context.Context, e event.Event) error {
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

// TestRelayGoesOnPastABrokenOutbox proves that an outbox the relay cannot read is reported and keeps no other module's
// events from being delivered in the same pass.
func TestRelayGoesOnPastABrokenOutbox(t *testing.T) {
	t.Parallel()
	r := newRelayEnv(t, 0)
	id := r.add(t, `{"schema_version":1}`)
	r.relay.Schemas = []string{"broken", finance.Name, "missing"}
	n, err := r.relay.RunOnce(t.Context())
	if n != 1 || !r.published(t, id) {
		t.Errorf("finished %d events past a broken outbox, want 1", n)
	}
	for _, schema := range []string{"broken", "missing"} {
		if err == nil || !strings.Contains(err.Error(), "relay "+schema) {
			t.Errorf("the pass does not report %s: %v", schema, err)
		}
	}
}

// TestRelayRetriesTransientErrors proves a transient failure keeps retrying, in order, and is dead-lettered only
// after MaxAttempts failures, when the next event goes on.
func TestRelayRetriesTransientErrors(t *testing.T) {
	t.Parallel()
	r := newRelayEnv(t, 3)
	var calls, delivered int
	mustSubscribe(t, r.bus, "test.flaky", func(_ context.Context, e event.Event) error {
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
	mustSubscribe(t, r.bus, "test.stuck", func(_ context.Context, e event.Event) error {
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
	mustSubscribe(t, r.bus, "test.poison", func(context.Context, event.Event) error {
		poisonRuns++
		return event.Poison(errors.New("bad input"))
	})
	mustSubscribe(t, r.bus, "test.flaky", func(context.Context, event.Event) error {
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

// TestRelayOutageNeverDeadLetters proves a database or network outage cannot dead-letter events: a transient handler
// that fails far more often than MaxAttempts, within the minimum window, stays retryable and is delivered once it
// recovers. Only Poison dead-letters at once.
func TestRelayOutageNeverDeadLetters(t *testing.T) {
	t.Parallel()
	r := newRelayEnv(t, 3)
	r.relay.DeadAfter = time.Hour
	down := true
	delivered := 0
	mustSubscribe(t, r.bus, "test.outage", func(context.Context, event.Event) error {
		if down {
			return errors.New("connection refused")
		}
		delivered++
		return nil
	})
	id := r.add(t, `{}`)
	for range 10 {
		if n, err := r.relay.RunOnce(t.Context()); err != nil || n != 0 {
			t.Fatalf("a pass during the outage finished %d (%v)", n, err)
		}
	}
	got := r.failures(t, id)
	if len(got) != 1 || got[0].Dead || got[0].Attempts != 10 {
		t.Fatalf("after 10 failures inside the window: %+v", got)
	}
	down = false
	if n, err := r.relay.RunOnce(t.Context()); err != nil || n != 1 || delivered != 1 {
		t.Fatalf("after recovery: %d finished (%v), delivered %d", n, err, delivered)
	}
}

// TestRelayBacksOff proves a failed handler is not tried again before its backoff has passed, so a brief outage
// does not burn through its attempts in seconds.
func TestRelayBacksOff(t *testing.T) {
	t.Parallel()
	r := newRelayEnv(t, 3)
	r.relay.Backoff = nil // the default: one second, doubling, capped at ten minutes
	calls := 0
	mustSubscribe(t, r.bus, "test.down", func(context.Context, event.Event) error {
		calls++
		return errors.New("timeout")
	})
	id := r.add(t, `{}`)
	for range 3 {
		if _, err := r.relay.RunOnce(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	if calls != 1 {
		t.Fatalf("handler ran %d times in three immediate passes, want 1 (the rest wait for the backoff)", calls)
	}
	if got := r.failures(t, id); len(got) != 1 || got[0].Attempts != 1 {
		t.Fatalf("failures = %+v", got)
	}
}

// TestRelayCancelledContextIsNoAttempt proves a shutdown mid-dispatch is not counted against the event.
func TestRelayCancelledContextIsNoAttempt(t *testing.T) {
	t.Parallel()
	r := newRelayEnv(t, 3)
	ctx, cancel := context.WithCancel(t.Context())
	mustSubscribe(t, r.bus, "test.shutdown", func(ctx context.Context, _ event.Event) error {
		cancel()
		return ctx.Err()
	})
	id := r.add(t, `{}`)
	_, _ = r.relay.RunOnce(ctx)
	if got := r.failures(t, id); len(got) != 0 {
		t.Fatalf("a cancelled dispatch counted as an attempt: %+v", got)
	}
	if r.published(t, id) {
		t.Fatal("a cancelled dispatch published the event")
	}
}

// TestRelayRedeliveryIsProtectedByOnce proves a handler that runs again after its sibling failed does not repeat its
// effect, because it records itself with event.Once.
func TestRelayRedeliveryIsProtectedByOnce(t *testing.T) {
	t.Parallel()
	r := newRelayEnv(t, 5)
	ctx := t.Context()
	if _, err := r.d.Owner.Exec(ctx, `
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
	cfg, err := pgxpool.ParseConfig(r.d.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = "consumer"
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	effects, flakyCalls := 0, 0
	mustSubscribe(t, r.bus, "test.once", func(ctx context.Context, e event.Event) error {
		return event.Once(ctx, pool, "test.once", e, func(context.Context, pgx.Tx) error {
			effects++
			return nil
		})
	})
	mustSubscribe(t, r.bus, "test.sibling", func(context.Context, event.Event) error {
		flakyCalls++
		if flakyCalls == 1 {
			return errors.New("timeout")
		}
		return nil
	})
	r.add(t, `{}`)
	for range 2 {
		if _, err := r.relay.RunOnce(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if flakyCalls != 2 || effects != 1 {
		t.Fatalf("sibling ran %d times (want 2), the Once handler's effect %d times (want 1)", flakyCalls, effects)
	}
}

func TestRelayIncomplete(t *testing.T) {
	t.Parallel()
	r := newRelayEnv(t, 3)
	r.relay.Backoff = func(int) time.Duration { return time.Hour }
	calls := 0
	mustSubscribe(t, r.bus, "test.recover", func(context.Context, event.Event) error {
		calls++
		if calls == 1 {
			return errors.New("offline")
		}
		return nil
	})
	first, next := r.add(t, "{}"), r.add(t, "{}")
	if r.relay.Drain(t.Context()) == nil {
		t.Error("task acknowledged unfinished delivery")
	}
	if r.relay.Sweep(t.Context()) == nil {
		t.Error("sweep ignored backoff")
	}
	if _, err := r.d.Owner.Exec(t.Context(), "UPDATE finance.outbox_failure SET next_attempt_at=now()"); err != nil {
		t.Fatal(err)
	}
	if err := r.relay.Drain(t.Context()); err != nil || calls != 3 || !r.published(t, first) || !r.published(t, next) {
		t.Fatalf("recovery: %d calls, %v", calls, err)
	}
}
