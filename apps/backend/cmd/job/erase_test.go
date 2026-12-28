//go:build integration

package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"log/slog"
	"os"
	"strings"
	"testing"

	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/notify"
	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

var pg *testpg.Server

func TestMain(m *testing.M) { os.Exit(testpg.Main(m, &pg)) }

func TestEraseNotificationAddress(t *testing.T) {
	ctx := t.Context()
	d := pg.NewDatabase(t)
	var logs bytes.Buffer
	log := slog.New(slog.NewTextHandler(&logs, nil))
	cfg := config.Config{DatabaseURL: d.OwnerURL, Env: config.Local, DBMaxConns: 2}
	if err := fx.New(app.Kernel(ctx, cfg, log), notify.Module, app.Migrate).Err(); err != nil {
		t.Fatal(err)
	}
	cfg.DatabaseURL = d.AppURL
	unit, other, receipt := value.NewID(), value.NewID(), value.NewID()
	const address = "staff@example.invalid"
	for _, id := range []value.ID{unit, other} {
		if _, err := d.Owner.Exec(ctx, `WITH delivery AS (
 INSERT INTO notify.email_delivery(id,unit_id,address_hash,template,params,source_key,status,queued_at)
 VALUES($1,$2,$3,'invitation','{}','erase','sent',now()) RETURNING unit_id,address_hash)
 INSERT INTO notify.email_suppression(unit_id,address_hash,reason,created_at)
 SELECT unit_id,address_hash,'complaint',now() FROM delivery`, value.NewID(), id, eraseDigest()); err != nil {
			t.Fatal(err)
		}
	}
	args := []string{unit.String(), receipt.String()}
	if err := eraseAddress(ctx, cfg, log, args, strings.NewReader(address+"\n"+address)); err == nil {
		t.Fatal("accepted two addresses")
	}
	for range 2 {
		if err := eraseAddress(ctx, cfg, log, args, strings.NewReader(address+"\n")); err != nil {
			t.Fatal(err)
		}
	}
	var ok bool
	if err := d.Owner.QueryRow(ctx, "SELECT (SELECT unit_id FROM notify.email_delivery)=$1 AND (SELECT unit_id FROM notify.email_suppression)=$1", other).Scan(&ok); err != nil || !ok {
		t.Fatalf("erasure isolation: %v", err)
	}
	if strings.Contains(logs.String(), address) || strings.Contains(logs.String(), unit.String()) || !strings.Contains(logs.String(), "receipt_ref="+receipt.String()) {
		t.Fatal("unsafe or missing receipt")
	}
}
func eraseDigest() []byte {
	h := hmac.New(sha256.New, []byte("local-synthetic-notifications"))
	h.Write([]byte("notify/address/v1:staff@example.invalid"))
	return h.Sum(nil)
}
