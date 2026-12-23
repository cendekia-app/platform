//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/importer/internal/application"
)

type flakyStorage struct {
	*reportStorage
	bad string
}

func (r *flakyStorage) Delete(ctx context.Context, key string) error {
	if strings.HasSuffix(key, r.bad) {
		return errors.New("transient")
	}
	return r.reportStorage.Delete(ctx, key)
}
func TestIndependentCleanup(t *testing.T) {
	ctx, s, url := fixture(t)
	i := queued(t, ctx, s, false)
	files := &flakyStorage{reportStorage: &reportStorage{fail: true}, bad: value.NewID().String()}
	s.Objects, s.Audit = files, files
	if _, e := s.ErrorReport(ctx, i.ID, "csv", time.Now().Add(time.Hour)); !errors.Is(e, a.ErrAudit) {
		t.Fatal(e)
	}
	var n int
	count := func() {
		if e := db.InTenantBatch(ctx, s.Pool, func(b *pgx.Batch) {
			b.Queue("SELECT count(*) FROM importer.export WHERE status='running'").QueryRow(func(r pgx.Row) error { return r.Scan(&n) })
		}); e != nil {
			t.Fatal(e)
		}
	}
	count()
	if n != 0 {
		t.Error("failed audit reserved report")
	}
	scope, _ := tenancy.From(ctx)
	e := db.InTenantBatch(ctx, s.Pool, func(b *pgx.Batch) {
		for _, id := range []string{files.bad, value.NewID().String(), value.NewID().String()} {
			b.Queue(`INSERT INTO importer.export(id,subject,source,format,status,object_key,expires_at) VALUES($1,'test','import_errors','csv','running',$2,now()-interval '1 hour')`, id, "units/"+scope.Unit.String()+"/importer.report/"+id)
		}
	})
	if e != nil {
		t.Fatal(e)
	}
	w, e := pgxpool.New(ctx, url)
	if e != nil {
		t.Fatal(e)
	}
	defer w.Close()
	worker := s
	worker.Pool = w
	if e = worker.Sweep(ctx, time.Now()); e == nil {
		t.Fatal("lost deletion error")
	}
	count()
	if n != 1 {
		t.Fatal("blocked unrelated files", n)
	}
}
