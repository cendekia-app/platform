//go:build integration

package postgres_test

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
)

func TestStalledImport(t *testing.T) {
	ctx, s, url := fixture(t)
	w, e := pgxpool.New(ctx, url)
	if e != nil {
		t.Fatal(e)
	}
	defer w.Close()
	worker := s
	worker.Pool = w
	for _, commit := range []bool{false, true} {
		for _, status := range []string{"queued", "running"} {
			i := queued(t, ctx, s, commit)
			e = db.InTenantBatch(ctx, s.Pool, func(b *pgx.Batch) {
				b.Queue("UPDATE importer.job SET status=$2,created_at=now()-interval '16 minutes' WHERE id=$1", i.JobID, status)
			})
			if e != nil {
				t.Fatal(e)
			}
			if e = worker.Sweep(ctx, time.Now()); e != nil {
				t.Fatal(e)
			}
			if e = s.Validate(ctx, i.JobID); e != nil {
				t.Fatal(e)
			}
			j, e := s.Job(ctx, i.JobID)
			if e != nil || j.Status != "failed" {
				t.Fatal("late job", j.Status, e)
			}
			got, e := s.Get(ctx, i.ID)
			if e != nil || commit && got.Status != "ready" || !commit && got.Status != "failed" {
				t.Fatal("stalled", got.Status, e)
			}
		}
	}
}

func TestRecoverySkipsLiveTransaction(t *testing.T) {
	ctx, s, _ := fixture(t)
	i := queued(t, ctx, s, true)
	tx, e := s.Pool.Begin(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if e = db.ScopeTx(ctx, tx); e != nil {
		t.Fatal(e)
	}
	if _, e = tx.Exec(ctx, "UPDATE importer.job SET status='running' WHERE id=$1", i.JobID); e != nil {
		t.Fatal(e)
	}
	if e = s.Purge(ctx, time.Now().Add(20*time.Minute)); e != nil {
		t.Fatal(e)
	}
	got, e := s.Get(ctx, i.ID)
	if e != nil || got.Status != "committing" {
		t.Fatal("recovered an active transaction", e)
	}
}
