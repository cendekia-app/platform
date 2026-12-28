//go:build integration

package integration

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
)

func TestRelayCommitAndSweep(t *testing.T) {
	t.Parallel()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, finance.Module)
	var calls int
	ctx := db.WithOutboxCommit(t.Context(), func(context.Context) { calls++ })
	p, err := db.OpenPool(ctx, d.OwnerURL, finance.Name, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	unit := value.NewID()
	for _, commit := range []bool{false, true} {
		tx, err := p.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		for range 2 {
			e, err := event.New(finance.DepositCreated, unit, time.Now().Add(-time.Hour), struct{}{})
			if err != nil {
				t.Fatal(err)
			}
			if err := event.Publish(ctx, tx, finance.Name, e); err != nil {
				t.Fatal(err)
			}
		}
		if calls != 0 {
			t.Fatal("queued before commit")
		}
		if commit {
			err = tx.Commit(ctx)
		} else {
			err = tx.Rollback(ctx)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	if calls != 1 {
		t.Fatalf("want one request for two committed events, got %d", calls)
	}
	b := &pgx.Batch{}
	b.Queue("INSERT INTO outbox(id,name,unit_id,occurred_at,payload) VALUES($1,$2,$3,now(),'{}')", value.NewID(), finance.DepositCreated, unit)
	if err := p.SendBatch(ctx, b).Close(); err != nil || calls != 2 {
		t.Fatalf("batch: %v, calls %d", err, calls)
	}
	worker, err := db.OpenPool(t.Context(), d.WorkerURL, finance.Name, 2)
	if err != nil {
		t.Fatal(err)
	}
	defer worker.Close()
	var logs bytes.Buffer
	relay := event.Relay{Pool: worker, Schemas: []string{finance.Name}, Bus: event.NewLocalBus(), Log: slog.New(slog.NewJSONHandler(&logs, nil))}
	if err := relay.Sweep(ctx); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(logs.String(), `"stale_rows":2`) {
		t.Fatal("missing stale count")
	}
	var n int
	if err := d.Owner.QueryRow(ctx, "SELECT count(*) FROM finance.outbox WHERE published_at IS NOT NULL").Scan(&n); err != nil || n != 3 {
		t.Fatalf("delivered %d: %v", n, err)
	}
}

func TestRelayAfterRelease(t *testing.T) {
	t.Parallel()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, finance.Module)
	blocked := make(chan struct{}, 4)
	release := make(chan struct{})
	ctx := db.WithOutboxCommit(t.Context(), func(context.Context) { blocked <- struct{}{}; <-release })
	p, err := db.OpenPool(ctx, d.OwnerURL, finance.Name, 4)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	defer close(release)
	for range 4 {
		go func() {
			request, finish := db.DeferRelay(ctx)
			defer finish()
			_, err := p.Exec(request, "INSERT INTO outbox(id,name,unit_id,occurred_at,payload) VALUES($1,$2,$3,now(),'{}')", value.NewID(), finance.DepositCreated, value.NewID())
			if err != nil {
				t.Error(err)
			}
		}()
	}
	for range 4 {
		select {
		case <-blocked:
		case <-time.After(5 * time.Second):
			t.Fatal("request did not reach queue")
		}
	}
	ping, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	if err := p.Ping(ping); err != nil {
		t.Fatal("slow queue exhausted pool", err)
	}
}
