//go:build integration

package postgres_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	a "github.com/cendekia-app/platform/apps/backend/modules/importer/internal/application"
)

func TestAcceptedCommitReplay(t *testing.T) {
	ctx, s, _ := fixture(t)
	i := queued(t, ctx, s, false)
	digest := strings.Repeat("a", 64)
	e := db.InTenantBatch(ctx, s.Pool, func(b *pgx.Batch) {
		b.Queue(`UPDATE importer.import SET status='ready',preview_digest=$2,counts='{"students":{"create":1}}' WHERE id=$1`, i.ID, digest)
	})
	if e != nil {
		t.Fatal(e)
	}
	req := a.Approval{ID: i.ID, At: s.Clock.Now(), Version: i.Version, Digest: digest, Key: "commit", Hash: "hash"}
	first, e := s.Approve(ctx, req)
	if e != nil {
		t.Fatal(e)
	}
	e = db.InTenantBatch(ctx, s.Pool, func(b *pgx.Batch) {
		b.Queue(`UPDATE importer.import SET status='has_errors',counts='{}',warnings_count=2,preview_digest=NULL,file_name='impor.csv' WHERE id=$1`, i.ID)
	})
	if e != nil {
		t.Fatal(e)
	}
	again, e := s.Approve(ctx, req)
	first.Replayed = true
	if e != nil || !reflect.DeepEqual(first, again) {
		t.Fatal("accepted response changed", e)
	}
}
