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
	if err := fx.New(app.Kernel(t.Context(), cfg, log), importer.Module, app.Migrate).Err(); err != nil {
		t.Fatal(err)
	}
	scope := tenancy.Scope{Unit: value.NewID(), Subject: "operator", Write: true}
	ctx := tenancy.With(t.Context(), scope)
	pool, err := pgxpool.New(ctx, d.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	f := &files{scope: scope}
	q := job.NewLocalQueue(log)
	store := postgres.Store{Pool: pool, Claims: f, Objects: f, People: writer{}, Roster: groups{}}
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
