//go:build integration

package integration

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

func TestOrgConsoleAndRLS(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, org.Module, audit.Module)

	var console org.Console
	fxApp := fx.New(
		app.Kernel(ctx, testConfig(d.ConsoleURL), slog.New(slog.DiscardHandler)),
		org.Module, audit.Module,
		fx.Populate(&console),
	)
	if err := fxApp.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		stopCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if err := fxApp.Stop(stopCtx); err != nil {
			t.Errorf("stop org fx app: %v", err)
		}
	})

	fID, iID, uID := value.NewID(), value.NewID(), value.NewID()

	// Without console scope in context, db.InConsoleBatch refuses before querying.
	if _, _, err := console.EnsureFoundation(ctx, fID, "Yayasan Test"); !errors.Is(err, db.ErrNoConsole) {
		t.Fatalf("missing console scope: got %v, want ErrNoConsole", err)
	}

	cCtx := tenancy.WithActor(tenancy.WithConsole(ctx), tenancy.Actor{Kind: tenancy.ActorSystem, Subject: "seeder"})
	if _, created, err := console.EnsureFoundation(cCtx, fID, "Yayasan Test"); err != nil || !created {
		t.Fatalf("first EnsureFoundation: created=%t err=%v", created, err)
	}
	if _, created, err := console.EnsureFoundation(cCtx, fID, "Yayasan Test"); err != nil || created {
		t.Fatalf("second EnsureFoundation: created=%t err=%v, want false/nil", created, err)
	}
	if _, created, err := console.EnsureInstitution(cCtx, iID, fID, "Lembaga Test"); err != nil || !created {
		t.Fatalf("first EnsureInstitution: created=%t err=%v", created, err)
	}
	if _, created, err := console.EnsureUnit(cCtx, org.CreateUnitInput{
		ID: uID, InstitutionID: iID, Name: "SD Test", Level: "sd",
	}); err != nil || !created {
		t.Fatalf("first EnsureUnit: created=%t err=%v", created, err)
	}

	staff := tenancy.WithActor(tenancy.WithConsole(ctx), tenancy.Actor{Kind: tenancy.ActorUser, Subject: "console-staff", Role: "console", UserAgent: "console-test"})
	if _, _, err := console.EnsureFoundation(staff, value.NewID(), "Yayasan Baru"); err != nil {
		t.Fatal(err)
	}
	var total, seeded, staffWrites int
	if err := d.Owner.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE actor_kind='system' AND actor_subject='seeder' AND (action != 'org.unit.create' OR (unit_id=$1 AND changes @> '[{"field":"level","new":"sd"}]'))), count(*) FILTER (WHERE actor_kind='console' AND actor_subject='console-staff' AND role='console' AND user_agent='console-test' AND action='org.foundation.create') FROM audit.entry`, uID).Scan(&total, &seeded, &staffWrites); err != nil || total != 4 || seeded != 3 || staffWrites != 1 {
		t.Fatal(total, seeded, staffWrites, err)
	}
	missingActor := value.NewID()
	if _, _, err := console.EnsureFoundation(tenancy.WithConsole(ctx), missingActor, "Gagal"); err == nil {
		t.Fatal("missing audit actor accepted")
	}
	if _, created, err := console.EnsureFoundation(staff, missingActor, "Gagal"); err != nil || !created {
		t.Fatal("failed audit did not roll back", err)
	}
	// cendekia_app cannot insert into org tables.
	appPool, err := pgxpool.New(ctx, d.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(appPool.Close)
	if _, err := appPool.Exec(ctx, `INSERT INTO org.foundation (id, name) VALUES ($1, 'Forbidden')`, value.NewID()); err == nil {
		t.Fatal("cendekia_app inserted into org.foundation, want permission error")
	}

	// cendekia_console without app.console = 'on' sees nothing and cannot insert.
	conPool, err := pgxpool.New(ctx, d.ConsoleURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(conPool.Close)
	var visible int
	if err := conPool.QueryRow(ctx, `SELECT count(*) FROM org.foundation`).Scan(&visible); err != nil || visible != 0 {
		t.Fatalf("console without scope saw %d foundations (%v), want 0", visible, err)
	}
	if _, err := conPool.Exec(ctx, `INSERT INTO org.foundation (id, name) VALUES ($1, 'NoScope')`, value.NewID()); err == nil {
		t.Fatal("cendekia_console inserted without app.console=on, want RLS error")
	}
}

func TestFinanceSeedMethodsIdempotent(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, access.Module, finance.Module, org.Module)

	var svc finance.Service
	fxApp := fx.New(
		app.Kernel(ctx, testConfig(d.AppURL), slog.New(slog.DiscardHandler)),
		access.Module,
		org.Module,
		finance.Module,
		fx.Populate(&svc),
	)
	if err := fxApp.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		stopCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if err := fxApp.Stop(stopCtx); err != nil {
			t.Errorf("stop finance fx app: %v", err)
		}
	})

	unitID := value.NewID()
	seedOrgUnits(t, d.Owner, value.NewID(), unitID)
	d.ClearSavings(t, unitID)
	tCtx := tenancy.With(ctx, tenancy.Scope{Subject: "seeder", Unit: unitID, Write: true})

	accs := []finance.EnsureSavingsAccountInput{
		{AccountID: value.NewID(), StudentID: value.NewID()},
		{AccountID: value.NewID(), StudentID: value.NewID()},
	}
	created, err := svc.EnsureSavingsAccounts(tCtx, accs)
	if err != nil || created != 2 {
		t.Fatalf("first EnsureSavingsAccounts: created=%d err=%v, want 2/nil", created, err)
	}
	created, err = svc.EnsureSavingsAccounts(tCtx, accs)
	if err != nil || created != 0 {
		t.Fatalf("second EnsureSavingsAccounts: created=%d err=%v, want 0/nil", created, err)
	}

	if _, err := svc.RecordCollectiveDeposit(tCtx, finance.CollectiveDepositInput{
		Key:   "seed:too-large",
		Lines: []finance.DepositLineInput{{AccountID: accs[0].AccountID, Amount: 100_000_001}},
	}); err == nil {
		t.Fatal("expected BR-004 refusal for amount > Rp100,000,000")
	}

	dep := finance.CollectiveDepositInput{
		Key:  "seed:test:r0:c0",
		Note: "Setoran awal demo",
		Lines: []finance.DepositLineInput{
			{AccountID: accs[0].AccountID, Amount: 10000},
			{AccountID: accs[1].AccountID, Amount: 25000},
		},
	}
	rc1, err := svc.RecordCollectiveDeposit(tCtx, dep)
	if err != nil || rc1.Total != 35000 {
		t.Fatalf("first deposit: %+v err=%v", rc1, err)
	}
	rc2, err := svc.RecordCollectiveDeposit(tCtx, dep)
	if err != nil || rc2.BatchID != rc1.BatchID {
		t.Fatalf("second deposit: %+v err=%v, want same batch %s", rc2, err, rc1.BatchID)
	}

	if _, err := svc.RecordCollectiveDeposit(tCtx, finance.CollectiveDepositInput{
		Key:  dep.Key,
		Note: dep.Note,
		Lines: []finance.DepositLineInput{
			{AccountID: accs[0].AccountID, Amount: 20000},
			{AccountID: accs[1].AccountID, Amount: 25000},
		},
	}); err == nil {
		t.Fatal("expected FR-013 refusal when reusing key with different body")
	}

	bal, err := svc.SavingsBalance(tCtx, accs[0].AccountID)
	if err != nil || bal.Amount != 10000 {
		t.Fatalf("balance after 2 runs: %+v err=%v, want 10000", bal, err)
	}
}
