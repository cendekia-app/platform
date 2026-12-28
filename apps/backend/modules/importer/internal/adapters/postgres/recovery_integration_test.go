//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/authz"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/export"
	"github.com/cendekia-app/platform/apps/backend/kernel/job"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/importer/internal/application"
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

// An interrupted export may not hold one of the caller's three places, or keep its search text, for ever.
func TestStalledExport(t *testing.T) {
	ctx, s, url := fixture(t)
	w, e := pgxpool.New(ctx, url)
	if e != nil {
		t.Fatal(e)
	}
	defer w.Close()
	worker := s
	worker.Pool = w
	req := a.ExportRequest{Source: "people.guardians", Format: "csv", Filters: map[string]string{"q": "siti"}}
	for _, status := range []string{"queued", "running"} {
		stuck, e := s.Reserve(ctx, "stuck-"+status, req)
		if e != nil {
			t.Fatal(e)
		}
		fresh, e := s.Reserve(ctx, "fresh-"+status, req)
		if e != nil {
			t.Fatal(e)
		}
		if e = db.InTenantBatch(ctx, s.Pool, func(b *pgx.Batch) {
			b.Queue("UPDATE importer.export SET status=$2 WHERE id=$1", stuck.ID, status)
			b.Queue("UPDATE importer.job SET status=$2,created_at=now()-interval '16 minutes' WHERE id=$1", stuck.JobID, status)
		}); e != nil {
			t.Fatal(e)
		}
		if e = worker.Sweep(ctx, time.Now()); e != nil {
			t.Fatal(e)
		}
		got, e := s.Lookup(ctx, stuck.ID)
		j, e2 := s.Job(ctx, stuck.JobID)
		if e != nil || e2 != nil || got.Status != "failed" || got.Code != "export-failed" || len(got.Filters) != 0 || j.Status != "failed" {
			t.Fatal("stalled export", got.Status, got.Code, j.Status, e, e2)
		}
		if got, e = s.Lookup(ctx, fresh.ID); e != nil || got.Status != "queued" {
			t.Fatal("recovered a fresh export", got.Status, e)
		}
	}
}

var errQueue = errors.New("queue unavailable")

type lostQueue struct {
	job.Queue
	hangUp context.CancelFunc
}

func (q lostQueue) Enqueue(context.Context, string, any) error {
	q.hangUp()
	return errQueue
}

func TestExportReleasesItsPlaceAfterHangUp(t *testing.T) {
	ctx, s, _ := fixture(t)
	gone, hangUp := context.WithCancel(ctx)
	svc := a.Exports{Rollout: func(context.Context, value.ID) bool { return true }, ExportStore: s, Queue: lostQueue{hangUp: hangUp}, Sources: []export.Source{&testList{}}, Auth: authz.Func(func(context.Context, string) error { return nil })}
	if _, e := svc.Start(gone, "lost", a.ExportRequest{Source: "people.guardians", Format: "csv"}); !errors.Is(e, errQueue) {
		t.Fatal("the queue failure was hidden", e)
	}
	list, e := s.History(ctx, "failed", 10, 0)
	if e != nil || len(list) != 1 {
		t.Fatal("the export still waits", len(list), e)
	}
}
