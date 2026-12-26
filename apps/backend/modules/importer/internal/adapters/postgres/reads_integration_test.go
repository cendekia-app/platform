//go:build integration

package postgres_test

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	a "github.com/cendekia-app/platform/apps/backend/modules/importer/internal/application"
)

func TestReadAuditUnavailable(t *testing.T) {
	ctx, s, _ := fixture(t)
	i := queued(t, ctx, s, false)
	if e := db.InTenantBatch(ctx, s.Pool, func(b *pgx.Batch) {
		b.Queue("UPDATE importer.import_row SET action='create' WHERE import_id=$1", i.ID)
		b.Queue("UPDATE importer.import SET status='ready' WHERE id=$1", i.ID)
	}); e != nil {
		t.Fatal(e)
	}
	rows, e := s.Rows(ctx, i.ID, a.Filter{Limit: 10})
	if !errors.Is(e, a.ErrAudit) || len(rows) > 0 {
		t.Fatal("unaudited rows", len(rows), e)
	}
}
