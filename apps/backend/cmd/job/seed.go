package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/jackc/pgx/v5"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/obs"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

const seederSubject = "seeder"

func runSeed(ctx context.Context, version string, lookup func(string) (string, bool), unit string) error {
	appEnv, err := ValidateAppEnv(lookup)
	if err != nil {
		return err
	}
	dbURL, err := ResolveDatabaseURL(appEnv, lookup)
	if err != nil {
		return err
	}
	if err := checkMarkerConn(ctx, appEnv, dbURL); err != nil {
		return err
	}

	logLevel, _ := lookup("LOG_LEVEL")
	if logLevel == "" {
		logLevel = "info"
	}
	cfg := config.Config{
		Env:         appEnv,
		Version:     version,
		DatabaseURL: dbURL,
		DBMaxConns:  parseDBMaxConns(lookup),
		LogLevel:    logLevel,
	}
	log := obs.NewLogger(os.Stdout, cfg.LogLevel)

	var (
		orgConsole org.Console
		financeSvc finance.Service
		grants     entitlement.Seeder
		directory  tenancy.Directory
	)
	fxApp := fx.New(
		app.Kernel(ctx, cfg, log),
		modules.All,
		fx.Populate(&orgConsole, &financeSvc, &grants, &directory),
	)
	if err := fxApp.Start(ctx); err != nil {
		return fmt.Errorf("start seeder: %w", err)
	}
	defer func() { _ = fxApp.Stop(context.WithoutCancel(ctx)) }()

	if unit != "" {
		return seedEntitlements(ctx, unit, directory, grants)
	}
	scenario, err := LoadScenario()
	if err != nil {
		return err
	}
	plan, err := BuildSeedPlan(scenario)
	if err != nil {
		return fmt.Errorf("build seed plan: %w", err)
	}

	if err := SeedDatabase(ctx, orgConsole, financeSvc, plan, log); err != nil {
		return err
	}
	for _, t := range plan.Tenants {
		for _, u := range t.Units {
			if err := grants.Seed(tenancy.WithConsole(ctx), t.FoundationID, u.ID); err != nil {
				return fmt.Errorf("seed unit entitlements: %w", err)
			}
		}
	}
	return nil
}

func checkMarkerConn(ctx context.Context, appEnv, dbURL string) error {
	conn, err := pgx.Connect(ctx, dbURL)
	if err != nil {
		return fmt.Errorf("seed refused: connect to verify database environment marker: %w", err)
	}
	defer func() { _ = conn.Close(context.WithoutCancel(ctx)) }()
	return CheckDatabaseMarker(ctx, conn, appEnv, dbURL)
}

// SeedDatabase runs phase 1 (console tree writes) and phase 2 (tenant-scoped
// writes) idempotently as the audited system actor "seeder".
func SeedDatabase(ctx context.Context, orgConsole org.Console, financeSvc finance.Service, plan SeedPlan, log *slog.Logger) error {
	baseCtx := tenancy.WithActor(ctx, tenancy.Actor{Kind: tenancy.ActorSystem, Subject: seederSubject})
	baseCtx = tenancy.WithSubject(baseCtx, seederSubject)
	if err := seedOrgTree(tenancy.WithConsole(baseCtx), orgConsole, plan.Tenants, log); err != nil {
		return err
	}
	for _, t := range plan.Tenants {
		for _, u := range t.Units {
			if err := seedUnitSavings(baseCtx, financeSvc, t.ID, u, log); err != nil {
				return err
			}
		}
	}
	return nil
}

func seedOrgTree(consoleCtx context.Context, orgConsole org.Console, tenants []TenantSeed, log *slog.Logger) error {
	for _, t := range tenants {
		if _, _, err := orgConsole.EnsureFoundation(consoleCtx, t.FoundationID, t.FoundationName); err != nil {
			return fmt.Errorf("seed foundation %s: %w", t.ID, err)
		}
		if _, _, err := orgConsole.EnsureInstitution(consoleCtx, t.InstitutionID, t.FoundationID, t.InstitutionName); err != nil {
			return fmt.Errorf("seed institution %s: %w", t.ID, err)
		}
		for _, u := range t.Units {
			_, created, err := orgConsole.EnsureUnit(consoleCtx, org.CreateUnitInput{
				ID:            u.ID,
				InstitutionID: t.InstitutionID,
				Name:          u.Name,
				Level:         u.Level,
				Regency:       finance.SeedRegion,
			})
			if err != nil {
				return fmt.Errorf("seed unit %s/%s: %w", t.ID, u.Key, err)
			}
			if log != nil {
				log.InfoContext(consoleCtx, "seeded unit", "tenant", t.ID, "unit_key", u.Key, "created", created)
			}
		}
	}
	return nil
}

func seedUnitSavings(baseCtx context.Context, financeSvc finance.Service, tenantID string, u UnitSeed, log *slog.Logger) error {
	// Every scenario unit activates finance, including units without opening balances.
	if err := financeSvc.SeedRegionalCheck(tenancy.WithConsole(baseCtx), u.ID); err != nil {
		return fmt.Errorf("seed regional check: %w", err)
	}
	if !u.HasSavings {
		return nil
	}
	unitCtx := tenancy.With(baseCtx, tenancy.Scope{
		Subject: seederSubject,
		Unit:    u.ID,
		Write:   true,
	})
	accounts := make([]finance.EnsureSavingsAccountInput, len(u.SavingsAccounts))
	for i, a := range u.SavingsAccounts {
		accounts[i] = finance.EnsureSavingsAccountInput{AccountID: a.AccountID, StudentID: a.StudentID}
	}
	created, err := financeSvc.EnsureSavingsAccounts(unitCtx, accounts)
	if err != nil {
		return fmt.Errorf("seed savings accounts %s/%s: %w", tenantID, u.Key, err)
	}
	for _, batch := range u.OpeningDeposits {
		lines := make([]finance.DepositLineInput, len(batch.Lines))
		for i, l := range batch.Lines {
			lines[i] = finance.DepositLineInput{AccountID: l.AccountID, Amount: l.Amount}
		}
		if _, err := financeSvc.RecordCollectiveDeposit(unitCtx, finance.CollectiveDepositInput{
			Key:   batch.Key,
			Note:  batch.Note,
			Lines: lines,
		}); err != nil {
			return fmt.Errorf("seed savings deposit %s/%s (%s): %w", tenantID, u.Key, batch.Key, err)
		}
	}
	if log != nil {
		log.InfoContext(unitCtx, "seeded savings", "tenant", tenantID, "unit_key", u.Key, "accounts_created", created, "deposit_batches", len(u.OpeningDeposits))
	}
	return nil
}

func seedEntitlements(ctx context.Context, unit string, directory tenancy.Directory, grants entitlement.Seeder) error {
	id, err := value.ParseID(unit)
	if err != nil {
		return fmt.Errorf("seed entitlements: invalid unit: %w", err)
	}
	bindings, err := directory.Bindings(tenancy.With(ctx, tenancy.Scope{Subject: seederSubject, Unit: id}))
	if err != nil {
		return fmt.Errorf("seed entitlements: resolve unit: %w", err)
	}
	foundation, ok := bindings[id]
	if !ok {
		return fmt.Errorf("seed entitlements: unknown unit")
	}
	return grants.Seed(tenancy.WithConsole(ctx), foundation, id)
}
