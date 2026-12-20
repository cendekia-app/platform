//go:build integration

package integration

import (
	"context"
	"fmt"
	"log/slog"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
	"github.com/cendekia-app/platform/apps/backend/modules/setting"
)

// TestFinanceReceiptSeries proves finance registers the series its receipts are numbered from: the setting service
// issues KW numbers in sequence, per year, from the default format of spec 0010.
func TestFinanceReceiptSeries(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, finance.Module, setting.Module)

	var numbers setting.Service
	fxApp := fx.New(
		app.Kernel(ctx, testConfig(d.AppURL), slog.New(slog.DiscardHandler)),
		finance.Module,
		setting.Module,
		fx.Populate(&numbers),
	)
	if err := fxApp.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		stopCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if err := fxApp.Stop(stopCtx); err != nil {
			t.Errorf("stop app: %v", err)
		}
	})

	// The caller's own transaction, as a finance write would hold, on finance's own connection, whose search_path is not setting's.
	pc, err := pgxpool.ParseConfig(d.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	pc.ConnConfig.RuntimeParams["search_path"] = finance.Name
	pool, err := pgxpool.NewWithConfig(ctx, pc)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	tCtx := tenancy.With(ctx, tenancy.Scope{Subject: "treasurer", Unit: value.NewID(), Write: true})
	issue := func(day string) string {
		t.Helper()
		on, err := value.ParseDate(day)
		if err != nil {
			t.Fatal(err)
		}
		var number string
		err = pgx.BeginFunc(tCtx, pool, func(tx pgx.Tx) error {
			if err := db.ScopeTx(tCtx, tx); err != nil {
				return err
			}
			number, err = numbers.NextNumber(tCtx, tx, finance.ReceiptSeries, on)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		return number
	}
	for i := 1; i <= 3; i++ {
		if got, want := issue("2027-01-11"), fmt.Sprintf("KW/2027/%06d", i); got != want {
			t.Fatalf("receipt %d = %s, want %s", i, got, want)
		}
	}
	if got := issue("2028-01-03"); got != "KW/2028/000001" {
		t.Fatalf("first receipt of 2028 = %s", got)
	}
}
