//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/authz"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/export"
	"github.com/cendekia-app/platform/apps/backend/kernel/job"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/importer"
	"github.com/cendekia-app/platform/apps/backend/modules/importer/internal/adapters/postgres"
	a "github.com/cendekia-app/platform/apps/backend/modules/importer/internal/application"
)

type testList struct{ n int }

func (*testList) Name() string       { return "people.guardians" }
func (*testList) Title() string      { return "Daftar wali" }
func (*testList) Permission() string { return "people.guardian.read" }
func (*testList) Filters() []string  { return []string{"q"} }
func (*testList) Columns() []export.Column {
	return []export.Column{{Key: "name", Header: "Nama", Kind: export.Text}}
}
func (s *testList) Rows(ctx context.Context, f map[string]string, y func([]any) error) error {
	if !authz.NeedsFreshReads(ctx) || f["q"] != "siti" {
		return authz.ErrForbidden
	}
	for range s.n {
		if err := y([]any{"Contoh"}); err != nil {
			return err
		}
	}
	return nil
}

func TestExportFlow(t *testing.T) {
	d := pg.NewDatabase(t)
	log := slog.New(slog.DiscardHandler)
	cfg := config.Config{Env: config.Local, DatabaseURL: d.OwnerURL, DBMaxConns: 1}
	if err := fx.New(app.Kernel(t.Context(), cfg, log), audit.Module, importer.Module, app.Migrate).Err(); err != nil {
		t.Fatal(err)
	}
	scope := tenancy.Scope{Subject: value.NewID().String(), Unit: value.NewID(), Write: true}
	ctx := tenancy.With(tenancy.WithSubject(t.Context(), scope.Subject), scope)
	pool, err := pgxpool.New(ctx, d.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	files := &reportStorage{}
	store := postgres.Store{Authority: allowed(), Pool: pool, Objects: files, Audit: audit.NewService(pool), Clock: value.FixedClock{T: time.Now().UTC()}}
	q := job.NewLocalQueue(log)
	list := &testList{37}
	svc := a.Exports{Rollout: func(context.Context, value.ID) bool { return true }, ExportStore: store, Queue: q, Sources: []export.Source{list}, Auth: authz.Func(func(context.Context, string) error { return nil })}
	svc.Register()
	req := a.ExportRequest{Source: list.Name(), Format: "xlsx", Filters: map[string]string{"q": "siti"}}
	x, err := svc.Start(ctx, "first", req)
	if err != nil {
		t.Fatal(err)
	}
	q.Wait()
	got, err := svc.GetExport(ctx, x.ID)
	if err != nil || got.Count == nil || *got.Count != 37 || got.URL == "" || strings.Join(files.calls, ",") != "stage,sign" {
		t.Fatalf("get: %s %s %v", got.Status, got.Code, err)
	}
	if !files.until.Equal(*got.Expires) {
		t.Fatalf("the link may live until %s, the file until %s", files.until, *got.Expires)
	}
	late, signed := store, len(files.calls)
	late.Clock = value.FixedClock{T: got.Expires.Add(-500 * time.Millisecond)}
	if _, err = late.Link(ctx, got, "daftar-wali.xlsx"); !errors.Is(err, a.ErrMissing) || len(files.calls) != signed {
		t.Fatal("a link for less than a second", err)
	}
	verifyExport(t, ctx, store, svc, x, req)
	checkFailedExports(t, ctx, store, svc, list, files, req)
	checkDisabledExport(t, ctx, store, svc, files, x, req)
	measureExports(t, ctx, svc, list, q, req)
	worker, err := pgxpool.New(ctx, d.WorkerURL)
	if err != nil {
		t.Fatal(err)
	}
	defer worker.Close()
	store.Pool = worker
	if err = db.InTenantBatch(ctx, worker, func(b *pgx.Batch) {
		b.Queue("UPDATE importer.export SET expires_at=now()-interval '1 hour' WHERE id=$1", x.ID)
	}); err != nil {
		t.Fatal(err)
	}
	if err = store.Sweep(t.Context(), time.Now()); err != nil {
		t.Fatal(err)
	}
	got, err = svc.GetExport(ctx, x.ID)
	if err != nil || got.Status != "expired" || got.URL != "" || files.calls[len(files.calls)-1] != "delete" {
		t.Fatal("expiry", err)
	}
}

func verifyExport(t *testing.T, ctx context.Context, store postgres.Store, svc a.Exports, x a.Export, req a.ExportRequest) {
	t.Helper()
	j, err := store.Job(ctx, x.JobID)
	if err != nil || j.ExportID != x.ID || j.Status != "succeeded" {
		t.Fatal("job", err)
	}
	replay, err := svc.Start(ctx, "first", req)
	if err != nil || !replay.Replay || replay.ID != x.ID || replay.Status != "queued" {
		t.Fatal("replay", err)
	}
	history, err := store.History(ctx, "succeeded", 10, 0)
	if err != nil || len(history) != 1 || history[0].ID != x.ID || history[0].URL != "" {
		t.Fatal("history", err)
	}
	scope, _ := tenancy.From(ctx)
	for _, other := range []tenancy.Scope{{Unit: scope.Unit, Subject: "other"}, {Unit: value.NewID(), Subject: scope.Subject}} {
		if _, e := svc.GetExport(tenancy.With(ctx, other), x.ID); !errors.Is(e, a.ErrMissing) {
			t.Fatal("foreign", e)
		}
	}
	err = pgx.BeginFunc(ctx, store.Pool, func(tx pgx.Tx) error {
		if e := db.ScopeTx(ctx, tx); e != nil {
			return e
		}
		var ok bool
		e := tx.QueryRow(ctx, `SELECT (SELECT count(*)=1 FROM importer.outbox WHERE name='importer.export_completed' AND payload->>'exportId'=$1) AND EXISTS(
  SELECT FROM audit.read_entry WHERE target_type='people.guardians' AND target_count=37 AND export_details='{"format":"xlsx","filters":["q"],"columns":["name"],"queryLength":4}'::jsonb) AND EXISTS(
  SELECT FROM audit.read_entry WHERE target_type='importer.export' AND target_ids=ARRAY[$1::uuid] AND target_count=37 AND export_details='{"format":"xlsx","filters":[],"columns":["name"]}'::jsonb)`, x.ID.String()).Scan(&ok)
		if e != nil {
			return e
		}
		if !ok {
			return errors.New("missing export evidence")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func checkFailedExports(t *testing.T, ctx context.Context, store postgres.Store, svc a.Exports, list *testList, files *reportStorage, req a.ExportRequest) {
	t.Helper()
	files.calls = nil
	pending := make([]a.Export, 0, 3)
	for _, key := range []string{"revoked", "audit", "oversize"} {
		x, e := store.Reserve(ctx, key, req)
		if e != nil {
			t.Fatal(e)
		}
		pending = append(pending, x)
	}
	if _, e := store.Reserve(ctx, "fourth", req); !errors.Is(e, a.ErrRunning) {
		t.Fatal("limit", e)
	}
	orig := svc.Auth
	for i, code := range []string{"forbidden", a.ErrAudit.Error(), "export-too-large"} {
		switch i {
		case 0:
			svc.Auth = authz.Func(func(context.Context, string) error { return authz.ErrForbidden })
		case 1:
			svc.Auth = orig
			store.Audit = files
			svc.ExportStore = store
		case 2:
			list.n = 50001
		}
		if e := svc.Run(ctx, pending[i].ID); e != nil {
			t.Fatal(e)
		}
		got, e := svc.GetExport(ctx, pending[i].ID)
		if e != nil || got.Status != "failed" || got.Code != code || got.URL != "" {
			t.Fatalf("failed %d: %s %s %v", i, got.Status, got.Code, e)
		}
	}
	if strings.Join(files.calls, ",") != "audit" {
		t.Fatal("file created after refusal")
	}
}

func measureExports(t *testing.T, ctx context.Context, svc a.Exports, list *testList, q *job.LocalQueue, req a.ExportRequest) {
	t.Helper()
	list.n = 10000
	var times [20]time.Duration
	for i := range times {
		start := time.Now()
		x, e := svc.Start(ctx, "sample"+strconv.Itoa(i), req)
		if e != nil {
			t.Fatal(e)
		}
		q.Wait()
		got, e := svc.GetExport(ctx, x.ID)
		if e != nil || got.Count == nil || *got.Count != 10000 || got.URL == "" {
			t.Fatal("sample", i, e)
		}
		times[i] = time.Since(start)
	}
	slices.Sort(times[:])
	t.Log("10,000 rows, 20 jobs, synthetic source and object storage, p95", times[18])
	if times[18] >= time.Minute {
		t.Fatal("10,000 row p95 exceeds one minute")
	}
}

func checkDisabledExport(t *testing.T, ctx context.Context, store postgres.Store, svc a.Exports, files *reportStorage, done a.Export, req a.ExportRequest) {
	t.Helper()
	pending, err := store.Reserve(ctx, "disabled", req)
	if err != nil {
		t.Fatal(err)
	}
	store.Authority.Accounts = &accountState{disabled: true}
	svc.ExportStore = store
	files.calls = nil
	if err = svc.Run(ctx, pending.ID); err != nil {
		t.Fatal(err)
	}
	got, err := store.Lookup(ctx, pending.ID)
	if err != nil || got.Code != "forbidden" {
		t.Errorf("disabled export %s %v", got.Code, err)
	}
	if x, e := svc.GetExport(ctx, done.ID); !errors.Is(e, a.ErrForbidden) || x.URL != "" || len(files.calls) != 0 {
		t.Errorf("disabled link %v", e)
	}
}
