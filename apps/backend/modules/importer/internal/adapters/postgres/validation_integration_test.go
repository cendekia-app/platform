//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/job"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/document"
	"github.com/cendekia-app/platform/apps/backend/modules/importer"
	"github.com/cendekia-app/platform/apps/backend/modules/importer/internal/adapters/postgres"
	a "github.com/cendekia-app/platform/apps/backend/modules/importer/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

var pg *testpg.Server

func TestMain(m *testing.M) { os.Exit(testpg.Main(m, &pg)) }

type files struct {
	scope   tenancy.Scope
	deleted bool
}

func (f *files) ClaimUpload(ctx context.Context, _ pgx.Tx, target *value.ID, _ value.ID, purpose string) (document.StoredFile, error) {
	s, _ := tenancy.From(ctx)
	if target != nil || s.Unit != f.scope.Unit || s.Subject != f.scope.Subject || purpose != "importer.import" {
		return document.StoredFile{}, document.ErrUploadNotFound
	}
	return document.StoredFile{Key: "verified", ContentType: "text/csv"}, nil
}

func (*files) OpenImport(context.Context, string) (io.ReadCloser, error) {
	return io.NopCloser(strings.NewReader("Nama Lengkap,NISN\nContoh,0001\n=1,002\n")), nil
}

func (f *files) DeleteImport(context.Context, string) error { f.deleted = true; return nil }

type writer struct{ people.Service }

func (writer) ImportStudents(ctx context.Context, tx pgx.Tx, rows []people.StudentRow) ([]people.RowOutcome, error) {
	if len(rows) != 1 {
		return nil, errors.New("invalid row reached owner")
	}
	_, e := tx.Exec(ctx, `UPDATE importer.import SET file_name='trial.csv'`)
	return []people.RowOutcome{{Row: rows[0].Row, RecordID: new(value.NewID()), Action: "created"}}, e
}

type groups struct{ roster.Service }

func TestValidationRollback(t *testing.T) {
	d := pg.NewDatabase(t)
	cfg := config.Config{Env: config.Local, DatabaseURL: d.OwnerURL, DBMaxConns: 1}
	log := slog.New(slog.DiscardHandler)
	if err := fx.New(app.Kernel(t.Context(), cfg, log), audit.Module, importer.Module, app.Migrate).Err(); err != nil {
		t.Fatal(err)
	}
	scope := tenancy.Scope{Unit: value.NewID(), Subject: value.NewID().String(), Write: true}
	ctx := tenancy.With(tenancy.WithSubject(t.Context(), scope.Subject), scope)
	pool, err := pgxpool.New(ctx, d.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	f := &files{scope: scope}
	q := job.NewLocalQueue(log)
	store := postgres.Store{Authority: allowed(), Audit: audit.NewService(pool), Pool: pool, Claims: f, Objects: f, People: writer{}, Roster: groups{}}
	v := a.Validation{Repository: store, Queue: q, Clock: value.FixedClock{T: time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)}}
	v.Register()
	date, _ := value.ParseDate("2026-01-01")
	req := a.Submission{Key: "once", Hash: "hash", UploadID: value.NewID(), Name: "x.csv", Kind: "students", Source: "client_submission", Provenance: a.Provenance{Origin: "emis", Namespace: "nsm", Identifier: "001234567890", Extracted: date, Revision: "1"}}
	for _, bad := range []tenancy.Scope{{Unit: scope.Unit, Subject: "other", Write: true}, {Unit: value.NewID(), Subject: scope.Subject, Write: true}} {
		if _, e := v.Start(tenancy.With(ctx, bad), req); !errors.Is(e, a.ErrUpload) {
			t.Fatalf("owner check %v", e)
		}
	}
	i, e := v.Start(ctx, req)
	if e != nil {
		t.Fatal(e)
	}
	q.Wait()
	got, e := v.Get(ctx, i.ID)
	if e != nil || got.Status != "has_errors" || got.Name != "x.csv" || !f.deleted || got.Counts["students"]["create"] != 1 {
		t.Fatalf("rollback or counts: status %s err %v", got.Status, e)
	}
	checkReportAccess(t, ctx, store, i.ID)
	if _, e = v.Get(tenancy.With(ctx, tenancy.Scope{Unit: value.NewID(), Subject: scope.Subject, Write: true}), i.ID); !errors.Is(e, a.ErrMissing) {
		t.Fatal("visible in another unit")
	}
	if _, e = v.Job(tenancy.With(ctx, tenancy.Scope{Unit: scope.Unit, Subject: "other", Write: true}), i.JobID); !errors.Is(e, a.ErrMissing) {
		t.Fatal("another operator sees job")
	}
	list, e := v.Rows(ctx, i.ID, a.Filter{Limit: 10})
	if e != nil || len(list) != 2 || list[0].Action != "reject" || list[1].Cells["NISN"] != "••••" {
		t.Fatalf("masked preview: %v", e)
	}
	_, e = v.Recheck(ctx, i.ID, got.Version, []a.Ref{{Sheet: "students", Number: 3}}, true)
	if e != nil {
		t.Fatal(e)
	}
	q.Wait()
	got, e = v.Get(ctx, i.ID)
	if e != nil || got.Status != "ready" || got.Counts["students"]["excluded"] != 1 {
		t.Fatalf("exclude: %v %s", e, got.Status)
	}
	replay, e := v.Start(ctx, req)
	if e != nil || replay.ID != got.ID {
		t.Fatal("replay")
	}
	if replay.Status != i.Status || replay.JobID != i.JobID || replay.Version != i.Version {
		t.Error("did not replay the original response")
	}
	other := req
	other.Hash = "changed"
	if _, err := v.Start(ctx, other); err == nil || err.Error() != "idempotency-key-reused" {
		t.Errorf("wrong mismatch error: %v", err)
	}
	e = db.InTenantBatch(ctx, pool, func(b *pgx.Batch) {
		b.Queue(`UPDATE importer.import SET status='expired',updated_at=created_at WHERE id=$1`, i.ID)
	})
	if e != nil {
		t.Fatal(e)
	}
	if e = store.Purge(ctx, got.Expires); e != nil {
		t.Fatal(e)
	}
	got, e = v.Get(ctx, i.ID)
	if e != nil || got.Provenance != req.Provenance || got.Name == req.Name {
		t.Fatal("lost provenance")
	}
	if _, e = v.Rows(ctx, i.ID, a.Filter{}); !errors.Is(e, a.ErrPurged) {
		t.Fatal("rows after purge")
	}
}

func TestWorkerRetention(t *testing.T) {
	d := pg.NewDatabase(t)
	ctx := t.Context()
	cfg := config.Config{Env: config.Local, DatabaseURL: d.OwnerURL, DBMaxConns: 1}
	if err := fx.New(app.Kernel(ctx, cfg, slog.New(slog.DiscardHandler)), importer.Module, app.Migrate).Err(); err != nil {
		t.Fatal(err)
	}
	worker, err := pgxpool.New(ctx, d.WorkerURL)
	if err != nil {
		t.Fatal(err)
	}
	defer worker.Close()
	if _, err = worker.Exec(ctx, "SELECT * FROM importer.due_import_units()"); err != nil {
		t.Error(err)
	}
	scope := tenancy.Scope{Unit: value.NewID(), Subject: "operator", Write: true}
	ctx = tenancy.With(ctx, scope)
	f := &files{scope: scope}
	store := postgres.Store{Pool: worker, Claims: f, Objects: f}
	now := time.Now().UTC()
	date, _ := value.ParseDate("2026-01-01")
	req := a.Submission{ID: value.NewID(), JobID: value.NewID(), Created: now, Expires: now.Add(7 * 24 * time.Hour), Key: "failed", Hash: "hash", UploadID: value.NewID(), Name: "x.csv", Kind: "students", Source: "client_submission", Provenance: a.Provenance{Origin: "emis", Namespace: "nsm", Identifier: "001234567890", Extracted: date, Revision: "1"}}
	i, err := store.Create(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	if err = store.Fail(ctx, i.JobID); err != nil {
		t.Fatal(err)
	}
	if _, err = store.Rows(ctx, i.ID, a.Filter{}); !errors.Is(err, a.ErrPurged) {
		t.Error("failed import retained rows")
	}
	for _, state := range []string{"cancelled", "expired", "committed", "ready", "committing"} {
		req.ID, req.JobID, req.Key = value.NewID(), value.NewID(), state
		req.Expires = now.Add(24 * time.Hour)
		if state == "expired" || state == "committing" {
			req.Created = now.Add(-8 * 24 * time.Hour)
			req.Expires = now.Add(-time.Hour)
		}
		record, e := store.Create(ctx, req)
		if e != nil {
			t.Fatal(e)
		}
		if state == "cancelled" {
			if _, e = store.Cancel(ctx, record.ID, record.Version); e != nil {
				t.Fatal(e)
			}
		} else if state != "expired" {
			if e = db.InTenantBatch(ctx, worker, func(b *pgx.Batch) { b.Queue("UPDATE importer.import SET status=$2 WHERE id=$1", record.ID, state) }); e != nil {
				t.Fatal(e)
			}
		}
		if state != "ready" {
			if e = db.InTenantBatch(ctx, worker, func(b *pgx.Batch) { b.Queue("UPDATE importer.import SET object_key='verified' WHERE id=$1", record.ID) }); e != nil {
				t.Fatal(e)
			}
		}
		f.deleted = false
		if e = store.Sweep(t.Context(), now); e != nil {
			t.Fatal(e)
		}
		got, e := store.Get(ctx, record.ID)
		if state == "committing" {
			state = "expired"
		}
		if e != nil || got.Status != state || f.deleted != (state != "ready") {
			t.Fatalf("cleanup %s: %s %v deleted %v", state, got.Status, e, f.deleted)
		}
		var remaining int
		if e = d.Owner.QueryRow(ctx, "SELECT count(*) FROM importer.import_row WHERE import_id=$1", record.ID).Scan(&remaining); e != nil || (remaining > 0) != (state == "ready") {
			t.Fatalf("staged rows %s: %d %v", state, remaining, e)
		}
	}
}

type reportStorage struct {
	postgres.Objects
	audit.Service
	fail  bool
	calls []string
	until time.Time
}

func (r *reportStorage) RecordRead(_ context.Context, read audit.Read) error {
	r.calls = append(r.calls, "audit")
	if r.fail || read.Purpose != "export" || read.Operation != "getImportErrorReport" {
		return errors.New("audit unavailable")
	}
	return nil
}
func (r *reportStorage) Stage(_ context.Context, _ pgx.Tx, _ string, _ []byte) error {
	r.calls = append(r.calls, "stage")
	return nil
}
func (r *reportStorage) DownloadURL(context.Context, string) (string, error) {
	r.calls = append(r.calls, "sign")
	return "https://example.invalid/file", nil
}

// DownloadFile refuses a link that would not save under the list's own name.
func (r *reportStorage) DownloadFile(_ context.Context, _, name string, until time.Time) (string, error) {
	r.calls, r.until = append(r.calls, "sign"), until
	if !strings.HasPrefix(name, "daftar-wali-20") || !strings.HasSuffix(name, ".xlsx") {
		return "", errors.New("wrong file name")
	}
	return "https://example.invalid/file", nil
}
func (r *reportStorage) Delete(context.Context, string) error {
	r.calls = append(r.calls, "delete")
	return nil
}

func checkReportAccess(t *testing.T, ctx context.Context, s postgres.Store, id value.ID) {
	t.Helper()
	r := &reportStorage{Objects: s.Objects, fail: true}
	s.Audit = r
	s.Objects = r
	until := time.Now().Add(15 * time.Minute)
	bad := tenancy.With(ctx, tenancy.Scope{Unit: value.NewID(), Subject: "operator", Write: true})
	if _, e := s.ErrorReport(bad, id, "xlsx", until); !errors.Is(e, a.ErrMissing) {
		t.Fatalf("foreign report %v", e)
	}
	if _, e := s.ErrorReport(ctx, id, "csv", until); !errors.Is(e, a.ErrAudit) || strings.Join(r.calls, ",") != "audit" {
		t.Fatalf("audit failure %v", e)
	}
	r.fail = false
	for _, format := range []string{"csv", "xlsx"} {
		r.calls = nil
		if _, e := s.ErrorReport(ctx, id, format, until); e != nil || strings.Join(r.calls, ",") != "audit,stage,sign" {
			t.Fatalf("report %v", e)
		}
	}
}
