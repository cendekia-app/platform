//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/netip"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

// auditService wires the real audit module and returns its Service and an application-role pool.
func auditService(t *testing.T, appURL string) (audit.Service, *pgxpool.Pool) {
	t.Helper()
	var svc audit.Service
	a := fx.New(app.Kernel(t.Context(), testConfig(appURL), slog.New(slog.DiscardHandler)),
		fx.Options(access.Module, org.Module, audit.Module), fx.Populate(&svc))
	if err := a.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = a.Stop(context.Background()) })
	pool, err := pgxpool.New(t.Context(), appURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return svc, pool
}

func scopedTx(ctx context.Context, t *testing.T, pool *pgxpool.Pool) pgx.Tx {
	t.Helper()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback(context.WithoutCancel(ctx)) })
	if err := db.ScopeTx(ctx, tx); err != nil {
		t.Fatal(err)
	}
	return tx
}

// TestAuditRecordService proves audit.Service.Record against real Postgres (AC-001, AC-003, AC-004).
func TestAuditRecordService(t *testing.T) {
	t.Parallel()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, access.Module, org.Module, audit.Module)
	svc, pool := auditService(t, d.AppURL)

	mts, tk := value.NewID(), value.NewID()
	ctx := tenancy.With(t.Context(), tenancy.Scope{Subject: "user_1", Unit: mts, Write: true})
	ctx = tenancy.WithActor(ctx, tenancy.Actor{Kind: tenancy.ActorUser, Subject: "user_1", Role: "treasurer",
		IP: netip.MustParseAddr("203.0.113.7"), UserAgent: "test"})
	entry := func(target value.ID) audit.Entry {
		return audit.Entry{Unit: &tk, Action: "setting.policy.propose", TargetType: "setting.policy", TargetID: target,
			Changes: []audit.Change{{Field: "pin", New: json.RawMessage(`"1234"`)}, {Field: "endsOn", New: json.RawMessage(`"2027-01-01"`)}}}
	}

	// The entry joins the scope unit's chain (not tk), with the full actor and no secret value.
	tx := scopedTx(ctx, t, pool)
	if err := svc.Record(ctx, tx, entry(value.NewID())); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	assertChain(t, d.Owner, mts, 1)
	assertChain(t, d.Owner, tk, 0)
	var kind, role, ip, ua string
	var changes []byte
	if err := d.Owner.QueryRow(ctx, `SELECT actor_kind, role, host(source_ip), user_agent, changes FROM audit.entry WHERE unit_id=$1`, mts).
		Scan(&kind, &role, &ip, &ua, &changes); err != nil {
		t.Fatal(err)
	}
	if kind != "staff" || role != "treasurer" || ip != "203.0.113.7" || ua != "test" {
		t.Fatalf("actor = %s %s %s %s", kind, role, ip, ua)
	}
	var kept []map[string]any
	if err := json.Unmarshal(changes, &kept); err != nil {
		t.Fatal(err)
	}
	for _, c := range kept {
		if c["new"] != nil || c["old"] != nil {
			t.Fatalf("value kept for %v: the empty allowlist must keep field names only", c["field"])
		}
	}

	// A rollback keeps neither the entry nor its sequence number.
	tx = scopedTx(ctx, t, pool)
	if err := svc.Record(ctx, tx, entry(value.NewID())); err != nil {
		t.Fatal(err)
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	tx = scopedTx(ctx, t, pool)
	if err := svc.Record(ctx, tx, entry(value.NewID())); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	assertChain(t, d.Owner, mts, 2)

	// Without an actor or subject nothing is written and the write must fail.
	bare := tenancy.With(t.Context(), tenancy.Scope{Unit: mts, Write: true})
	tx = scopedTx(bare, t, pool)
	if err := svc.Record(bare, tx, entry(value.NewID())); !errors.Is(err, audit.ErrNoActor) {
		t.Fatalf("no actor: err %v, want ErrNoActor", err)
	}
	_ = tx.Rollback(ctx)

	// A subject alone is attributed as staff.
	sub := tenancy.WithSubject(bare, "user_2")
	tx = scopedTx(sub, t, pool)
	if err := svc.Record(sub, tx, entry(value.NewID())); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	assertChain(t, d.Owner, mts, 3)
}

// TestAuditRecordRead proves RecordRead commits on its own and stays in the caller's unit (FR-010, FR-011).
func TestAuditRecordRead(t *testing.T) {
	t.Parallel()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, access.Module, org.Module, audit.Module)
	svc, _ := auditService(t, d.AppURL)

	mts := value.NewID()
	ctx := tenancy.With(t.Context(), tenancy.Scope{Subject: "user_1", Unit: mts, Write: true})
	ctx = tenancy.WithSubject(ctx, "user_1")
	targets := make([]value.ID, 250)
	for i := range targets {
		targets[i] = value.NewID()
	}
	if err := svc.RecordRead(ctx, audit.Read{Operation: "listSavingsAccounts", Purpose: "view", TargetType: "finance.account", TargetIDs: targets}); err != nil {
		t.Fatal(err)
	}
	var unit value.ID
	var kept, count int
	if err := d.Owner.QueryRow(ctx, `SELECT unit_id, cardinality(target_ids), target_count FROM audit.read_entry`).Scan(&unit, &kept, &count); err != nil {
		t.Fatal(err)
	}
	if unit != mts || kept != 200 || count != 250 {
		t.Fatalf("read entry unit %v keeps %d of %d, want %v 200 of 250", unit, kept, count, mts)
	}
	if err := svc.RecordRead(ctx, audit.Read{Operation: "getStudent", Purpose: "support", TargetType: "people.student"}); err == nil {
		t.Fatal("support read without a grant was recorded")
	}
	if err := svc.RecordRead(t.Context(), audit.Read{Operation: "getStudent", Purpose: "view", TargetType: "people.student"}); !errors.Is(err, audit.ErrNoActor) {
		t.Fatalf("no actor: err %v, want ErrNoActor", err)
	}
}
