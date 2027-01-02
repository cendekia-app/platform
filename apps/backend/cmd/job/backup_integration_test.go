//go:build integration

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"strings"
	"testing"
	"time"

	"filippo.io/age"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules"
)

type objects map[string][]byte

func (o objects) Put(_ context.Context, k string, r io.Reader, n int64) error {
	b, err := io.ReadAll(r)
	if err != nil || int64(len(b)) != n {
		return errors.New("incomplete upload")
	}
	o[k] = b
	return nil
}
func (o objects) Get(_ context.Context, k string) (io.ReadCloser, error) {
	b, ok := o[k]
	if !ok {
		return nil, fs.ErrNotExist
	}
	return io.NopCloser(bytes.NewReader(b)), nil
}

func TestArchive(t *testing.T) {
	ctx := t.Context()
	d := pg.NewDatabase(t)
	maintenance := pg.NewDatabase(t)
	var logs bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&logs, nil))
	cfg := config.Config{DatabaseURL: d.OwnerURL, Env: config.Local, DBMaxConns: 2}
	if err := fx.New(app.Kernel(ctx, cfg, log), modules.All, app.Migrate).Err(); err != nil {
		t.Fatal(err)
	}
	_, err := d.Owner.Exec(ctx, `CREATE ROLE drill_test LOGIN PASSWORD 'synthetic' CREATEDB BYPASSRLS; CREATE ROLE backup_test LOGIN PASSWORD 'synthetic' IN ROLE pg_read_all_data;
 INSERT INTO finance.ledger_account(id,unit_id,kind,holder_kind,normal_side)
 SELECT gen_random_uuid(),gen_random_uuid(),'suspense','unit','credit' FROM generate_series(1,2)`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.Owner.Exec(ctx, "COMMENT ON DATABASE "+d.Name+" IS 'cendekia.environment=production'"); err != nil {
		t.Fatal(err)
	}
	id, err := age.GenerateHybridIdentity()
	if err != nil {
		t.Fatal(err)
	}
	store := objects{}
	if _, err := maintenance.Owner.Exec(ctx, "COMMENT ON DATABASE "+maintenance.Name+" IS 'cendekia.environment=production'"); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Owner.Exec(ctx, "REVOKE CONNECT ON DATABASE "+d.Name+" FROM PUBLIC; GRANT CONNECT ON DATABASE "+d.Name+" TO backup_test"); err != nil {
		t.Fatal(err)
	}
	// Only synthetic testpg bypasses the production URL constructor.
	j := archiveJob{store: store, clock: value.FixedClock{T: time.Date(2026, 12, 31, 18, 0, 0, 0, time.UTC)}, policy: archivePolicy{"backup_test", "drill_test", d.Name, maintenance.Name}, log: log, database: strings.Replace(d.OwnerURL, "owner:owner", "backup_test:synthetic", 1)}
	save := func() error { return j.save(ctx, id.Recipient().String(), "sha256:"+strings.Repeat("a", 64)) }
	if err := save(); err == nil || len(store) != 0 {
		t.Fatal("backup accepted a login without BYPASSRLS")
	}
	if _, err := d.Owner.Exec(ctx, "ALTER ROLE backup_test BYPASSRLS"); err != nil {
		t.Fatal(err)
	}
	exec := func(sql string) {
		t.Helper()
		if _, e := d.Owner.Exec(ctx, sql); e != nil {
			t.Fatal(e)
		}
	}
	for _, pair := range [][2]string{
		{"GRANT pg_write_all_data TO backup_test", "REVOKE pg_write_all_data FROM backup_test"},
		{"ALTER ROLE backup_test CREATEDB", "ALTER ROLE backup_test NOCREATEDB"},
		{"GRANT UPDATE ON finance.ledger_account TO backup_test", "REVOKE UPDATE ON finance.ledger_account FROM backup_test"},
		{"ALTER TABLE finance.goose_db_version RENAME TO absent_version", "ALTER TABLE finance.absent_version RENAME TO goose_db_version"},
	} {
		exec(pair[0])
		if save() == nil {
			t.Errorf("unsafe backup accepted %s", pair[0])
			clear(store)
		}
		exec(pair[1])
	}
	if err := save(); err != nil {
		t.Fatal(err)
	}
	if len(store) != 4 || !strings.Contains(logs.String(), "backup-complete") {
		t.Fatal("missing copies or heartbeat")
	}
	var m manifest
	for _, kind := range []string{"monthly", "daily"} {
		if err := json.Unmarshal(store[kind+"/2027-01-01.json"], &m); err != nil {
			t.Fatal(err)
		}
		data := store[m.object()]
		sum := sha256.Sum256(data)
		if m.Kind != kind || m.Rows["finance.ledger_account"] != 2 || m.Schemas["finance"] < 7 || m.Size != int64(len(data)) || m.SHA != hex.EncodeToString(sum[:]) || !bytes.HasPrefix(data, []byte("age-encryption.org/")) {
			t.Fatal("invalid backup")
		}
	}

	j.database = strings.Replace(maintenance.OwnerURL, "owner:owner", "drill_test:synthetic", 1)
	wrong, err := age.GenerateHybridIdentity()
	if err != nil {
		t.Fatal(err)
	}
	check := func(ctx context.Context, key, step string) {
		t.Helper()
		delete(store, "drills/2027-01.json")
		err := j.drill(ctx, key)
		var result drillResult
		if e := json.Unmarshal(store["drills/2027-01.json"], &result); e != nil {
			t.Fatal(e)
		}
		if result.Step != step || (err != nil) != (step != "") || (result.Outcome == "passed") != (step == "") {
			t.Fatalf("want step %q, got %+v, err %v", step, result, err)
		}
		if step == "" && (result.Differences == nil || *result.Differences != 0) {
			t.Fatal("missing reconciliation")
		}
		var n int
		if err := d.Owner.QueryRow(context.WithoutCancel(ctx), "SELECT count(*) FROM pg_database WHERE datname LIKE 'drill_%'").Scan(&n); err != nil || n != 0 {
			t.Fatal("scratch database remains", err)
		}
		if err := d.Owner.QueryRow(context.WithoutCancel(ctx), "SELECT count(*) FROM finance.ledger_reconciliation").Scan(&n); err != nil || n != 0 {
			t.Fatal("source modified", err)
		}
	}
	exec("GRANT pg_read_all_data TO drill_test")
	check(ctx, id.String(), "restore")
	exec("REVOKE pg_read_all_data FROM drill_test")
	exec("GRANT CONNECT ON DATABASE " + d.Name + " TO drill_test")
	check(ctx, id.String(), "restore")
	exec("REVOKE CONNECT ON DATABASE " + d.Name + " FROM drill_test")
	check(ctx, id.String(), "")
	j.log = slog.New(crashHandler{log.Handler(), "restore", func() {
		var killed bool
		if e := d.Owner.QueryRow(ctx, "SELECT pg_terminate_backend(pid,3000) FROM pg_stat_activity WHERE usename='drill_test' AND datname=$1", maintenance.Name).Scan(&killed); e != nil || !killed {
			t.Fatal("maintenance connection not terminated", e)
		}
	}})
	check(ctx, id.String(), "")
	j.log = log
	for _, step := range []string{"download", "checksum", "decrypt", "restore", "row_counts", "reconcile", "cleanup"} {
		j.log = slog.New(crashHandler{log.Handler(), step, func() { panic("interrupted") }})
		check(ctx, id.String(), step)
	}
	cancelCtx, cancel := context.WithCancel(ctx)
	j.log = slog.New(crashHandler{log.Handler(), "restore", cancel})
	check(cancelCtx, id.String(), "restore")
	cancel()
	j.log = log
	check(ctx, wrong.String(), "decrypt")
	data := store[m.object()]
	data[0] ^= 1
	check(ctx, id.String(), "checksum")
	data[0] ^= 1
	delete(store, m.object())
	check(ctx, id.String(), "download")
	store[m.object()] = data
	j.clock = value.FixedClock{T: m.Started.Add(48*time.Hour + time.Second)}
	check(ctx, id.String(), "download")
	j.clock = value.FixedClock{T: m.Started}
	m.Rows["finance.ledger_account"]++
	store[m.prefix()+".json"], err = json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	check(ctx, id.String(), "row_counts")
}

type crashHandler struct {
	slog.Handler
	step      string
	interrupt func()
}

func (h crashHandler) Handle(ctx context.Context, r slog.Record) error {
	r.Attrs(func(a slog.Attr) bool {
		if a.Key == "step" && a.Value.String() == h.step {
			h.interrupt()
		}
		return true
	})
	return h.Handler.Handle(ctx, r)
}
