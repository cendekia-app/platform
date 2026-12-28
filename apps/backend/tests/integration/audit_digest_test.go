//go:build integration

package integration

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
)

type digestBucket map[string][]byte

func (b digestBucket) CreateDigest(_ context.Context, k string, v []byte) error {
	if _, ok := b[k]; ok {
		return errors.New("locked")
	}
	b[k] = v
	return nil
}
func (b digestBucket) ReadDigest(_ context.Context, k string) ([]byte, error) {
	v, ok := b[k]
	if !ok {
		return nil, fs.ErrNotExist
	}
	return v, nil
}

func TestAuditNightly(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, audit.Module)
	pool, err := db.OpenPool(ctx, d.ReconcileURL, audit.Name, 2)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	var logs bytes.Buffer
	store := digestBucket{}
	clock := value.FixedClock{T: time.Date(2027, 1, 11, 17, 30, 0, 0, time.UTC)}
	run := func(verify bool) {
		t.Helper()
		if err := audit.RunNightly(ctx, pool, clock, slog.New(slog.NewJSONHandler(&logs, nil)), store, verify); err != nil {
			t.Fatal(err)
		}
	}
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := d.Owner.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	units := []value.ID{value.NewID(), value.NewID(), audit.PlatformChain}
	for _, u := range units {
		exec(`WITH source AS (SELECT $1::uuid AS unit,uuidv7() AS target,'2027-01-11 00:00+07'::timestamptz AS at,decode(repeat('00',32),'hex') AS prev)
 INSERT INTO audit.entry(id,unit_id,seq,prev_hash,hash,occurred_at,actor_kind,action,target_type,target_id,note)
 SELECT uuidv7(),unit,1,prev,audit.entry_hash(prev,unit,1,at,'system',NULL,NULL,NULL,NULL,'test','audit.test',target,'[]','ok'),at,'system','test','audit.test',target,'ok' FROM source`, u)
	}
	exec("INSERT INTO audit.chain_head SELECT unit_id,seq,hash FROM audit.entry")
	run(false)
	run(false)
	if len(store) != 3 {
		t.Fatal(len(store))
	}
	run(true)
	var n int
	if err := d.Owner.QueryRow(ctx, "SELECT count(*) FROM audit.chain_break").Scan(&n); err != nil || n != 0 {
		t.Fatal("unexpected findings", n, err)
	}
	exec("ALTER TABLE audit.entry DISABLE TRIGGER USER")
	exec("UPDATE audit.entry SET note='ox' WHERE unit_id=$1", units[0])
	exec("DELETE FROM audit.entry WHERE unit_id=$1", units[1])
	delete(store, "audit/"+units[2].String()+"/2027/01/11.json")
	run(true)
	run(true)
	for _, kind := range []string{"hash_mismatch", "sequence_gap", "digest_missing", "digest_mismatch"} {
		if err := d.Owner.QueryRow(ctx, "SELECT count(*) FROM audit.outbox WHERE name='audit.chain_broken' AND payload->>'kind'=$1", kind).Scan(&n); err != nil || n != 1 {
			t.Fatalf("%s: %d %v", kind, n, err)
		}
	}
	if !bytes.Contains(logs.Bytes(), []byte("CRITICAL")) {
		t.Fatal("missing critical alert")
	}
}
