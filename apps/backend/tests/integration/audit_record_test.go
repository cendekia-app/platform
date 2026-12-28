//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/netip"
	"strings"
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
	// Browsers inside other apps send long names. The entry keeps the first 300 characters.
	long := tenancy.WithActor(ctx, tenancy.Actor{Kind: tenancy.ActorUser, Subject: "user_1", UserAgent: strings.Repeat("é", 400)})
	if err := svc.RecordRead(long, audit.Read{Operation: "getStudent", Purpose: "view", TargetType: "people.student", TargetIDs: targets[:1]}); err != nil {
		t.Fatalf("read from a browser with a long name: %v", err)
	}
	if err := svc.RecordRead(ctx, audit.Read{Operation: "getStudent", Purpose: "support", TargetType: "people.student"}); err == nil {
		t.Fatal("support read without a grant was recorded")
	}
	if err := svc.RecordRead(t.Context(), audit.Read{Operation: "getStudent", Purpose: "view", TargetType: "people.student"}); !errors.Is(err, audit.ErrNoActor) {
		t.Fatalf("no actor: err %v, want ErrNoActor", err)
	}
}

// TestAuditRecordReadScopes covers read-only and foundation scopes, which have no write unit, and a count-only read.
func TestAuditRecordReadScopes(t *testing.T) {
	t.Parallel()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, access.Module, org.Module, audit.Module)
	svc, _ := auditService(t, d.AppURL)

	mts, tk := value.NewID(), value.NewID()
	read := audit.Read{Operation: "exportStudents", Purpose: "export", TargetType: "people.student", TargetCount: 500}
	count := func(unit value.ID) int {
		t.Helper()
		var n int
		if err := d.Owner.QueryRow(t.Context(), `SELECT count(*) FROM audit.read_entry WHERE unit_id=$1`, unit).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	// A read-only unit scope has no write unit; the entry still lands in that unit. TargetCount alone is a valid read.
	board := tenancy.WithSubject(tenancy.With(t.Context(), tenancy.Scope{Subject: "board_1", Unit: mts}), "board_1")
	if err := svc.RecordRead(board, read); err != nil {
		t.Fatalf("read-only scope: %v", err)
	}
	if count(mts) != 1 {
		t.Fatalf("read-only scope left %d entries in its unit, want 1", count(mts))
	}

	// A foundation scope leaves one entry in each readable unit.
	foundation := tenancy.WithSubject(tenancy.With(t.Context(), tenancy.Scope{Subject: "board_1", Units: []value.ID{mts, tk}}), "board_1")
	if err := svc.RecordRead(foundation, read); err != nil {
		t.Fatalf("foundation scope: %v", err)
	}
	if count(mts) != 2 || count(tk) != 1 {
		t.Fatalf("foundation scope entries: mts %d (want 2), tk %d (want 1)", count(mts), count(tk))
	}

	// No unit at all cannot be attributed.
	none := tenancy.WithSubject(tenancy.With(t.Context(), tenancy.Scope{Subject: "board_1"}), "board_1")
	if err := svc.RecordRead(none, read); err == nil {
		t.Fatal("a scope with no unit recorded a read")
	}
}

// AC-039: custody writes retain the status transition, never the free text.
func TestCustodyAuditFields(t *testing.T) {
	t.Parallel()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, access.Module, org.Module, audit.Module)
	svc, pool := auditService(t, d.AppURL)
	unit := value.NewID()
	ctx := tenancy.With(t.Context(), tenancy.Scope{Unit: unit, Write: true})
	ctx = tenancy.WithActor(ctx, tenancy.Actor{Kind: tenancy.ActorUser, Subject: "staff", Role: "treasurer", IP: netip.MustParseAddr("203.0.113.7"), UserAgent: "test"})
	tx := scopedTx(ctx, t, pool)
	e := audit.Entry{Action: "finance.handover.resolve", TargetType: "finance.handover", TargetID: value.NewID(), Changes: []audit.Change{
		{Field: "status", Old: json.RawMessage(`"disputed"`), New: json.RawMessage(`"closed_short"`)},
		{Field: "note", New: json.RawMessage(`"unlisted"`)},
	}}
	if err := svc.Record(ctx, tx, e); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	var ok bool
	err := d.Owner.QueryRow(ctx, `SELECT changes @> '[{"field":"status","old":"disputed","new":"closed_short"}]'::jsonb
 AND changes @> '[{"field":"note","secret":true}]'::jsonb AND changes::text NOT LIKE '%unlisted%'
 AND role='treasurer' AND host(source_ip)='203.0.113.7' AND user_agent='test'
 FROM audit.entry WHERE unit_id=$1 AND target_id=$2 AND action=$3`, unit, e.TargetID, e.Action).Scan(&ok)
	if err != nil || !ok {
		t.Fatalf("custody audit: %v", err)
	}
}
