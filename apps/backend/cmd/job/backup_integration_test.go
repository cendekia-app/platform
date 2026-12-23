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
	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules"
	"go.uber.org/fx"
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
	var logs bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&logs, nil))
	cfg := config.Config{DatabaseURL: d.OwnerURL, Env: config.Local, DBMaxConns: 2}
	if err := fx.New(app.Kernel(ctx, cfg, log), modules.All, app.Migrate).Err(); err != nil {
		t.Fatal(err)
	}
	_, err := d.Owner.Exec(ctx, `CREATE ROLE backup_test LOGIN PASSWORD 'synthetic' IN ROLE pg_read_all_data;
 INSERT INTO finance.ledger_account(id,unit_id,kind,holder_kind,normal_side)
 SELECT gen_random_uuid(),gen_random_uuid(),'suspense','unit','credit' FROM generate_series(1,2)`)
	if err != nil {
		t.Fatal(err)
	}
	id, err := age.GenerateHybridIdentity()
	if err != nil {
		t.Fatal(err)
	}
	store := objects{}
	j := archiveJob{store, value.FixedClock{T: time.Date(2026, 12, 31, 18, 0, 0, 0, time.UTC)}, log, strings.Replace(d.OwnerURL, "owner:owner", "backup_test:synthetic", 1)}
	save := func() error { return j.save(ctx, id.Recipient().String(), "sha256:"+strings.Repeat("a", 64)) }
	if err := save(); err == nil || len(store) != 0 {
		t.Fatal("backup accepted a login without BYPASSRLS")
	}
	if _, err := d.Owner.Exec(ctx, "ALTER ROLE backup_test BYPASSRLS"); err != nil {
		t.Fatal(err)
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
}
