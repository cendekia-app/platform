//go:build integration

package finance_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
	financehttp "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

var pg *testpg.Server

func TestMain(m *testing.M) { os.Exit(testpg.Main(m, &pg)) }

func seedRun(t *testing.T, owner *pgxpool.Pool, unit value.ID, status, differences string) {
	t.Helper()
	_, err := owner.Exec(t.Context(), `INSERT INTO finance.ledger_reconciliation(id,unit_id,run_id,started_at,finished_at,status,journals_checked,accounts_checked,postings_checked,difference_count,differences)
 VALUES($1,$2,$3,now(),now(),$4,1,2,2,jsonb_array_length($5::jsonb),$5)`, value.NewID(), unit, value.NewID(), status, differences)
	if err != nil {
		t.Fatal(err)
	}
}

type reconciliationAudit struct {
	audit.Service
	entries []audit.Entry
	fail    bool
	actor   string
}

func (a *reconciliationAudit) Record(ctx context.Context, _ pgx.Tx, e audit.Entry) error {
	if !tenancy.IsConsole(ctx) || tenancy.HasTenantOrigin(ctx) {
		return domain.ErrForbidden
	}
	a.actor, _ = tenancy.SubjectFrom(ctx)
	if a.fail {
		return domain.ErrUnavailable
	}
	a.entries = append(a.entries, e)
	return nil
}

func TestReconciliationReads(t *testing.T) {
	d := pg.NewDatabase(t)
	cfg := config.Config{Env: config.Local, DatabaseURL: d.OwnerURL, DBMaxConns: 1}
	if err := fx.New(app.Kernel(t.Context(), cfg, slog.New(slog.DiscardHandler)), finance.Module, app.Migrate).Err(); err != nil {
		t.Fatal(err)
	}
	pool, err := db.OpenPool(t.Context(), d.AppURL, "finance", 2)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	console, err := db.OpenConsolePool(t.Context(), d.ConsoleURL, 2)
	if err != nil {
		t.Fatal(err)
	}
	defer console.Pool.Close()
	log := &reconciliationAudit{}
	repo := postgres.NewSavingsRepository(pool, value.SystemClock{})
	repo.Console, repo.Audit = console, log
	h := financehttp.NewSavings(nil)
	h.Reconciliations = repo
	a, b, c, actor := value.NewID(), value.NewID(), value.NewID(), value.NewID()
	const diff = `[{"check":"balance_mismatch","expected":-9007199254740991,"actual":0}]`
	seedRun(t, d.Owner, a, "difference", diff)
	_, api := humatest.New(t)
	unit := b
	api.UseMiddleware(func(ctx huma.Context, next func(huma.Context)) {
		scoped := tenancy.WithSubject(ctx.Context(), actor.String())
		if !strings.HasPrefix(ctx.URL().Path, "/console/") {
			scoped = tenancy.With(scoped, tenancy.Scope{Unit: unit})
		}
		next(huma.WithContext(ctx, scoped))
	})
	permission := "finance.reconciliation.read"
	h.RegisterContracts(app.Contracts{Global: api, Unit: api, Allow: func(_ huma.Context, p string) bool { return permission == p }})
	get := func(path string, code int, contains string) string {
		t.Helper()
		w := api.Get(path)
		if w.Code != code || !strings.Contains(w.Body.String(), contains) {
			t.Fatal(w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	const tenant = "/ledger/reconciliation"
	const all = "/console/ledger/reconciliation-runs"
	get(tenant, 200, "never_run")
	get(all, 403, "")
	permission = ""
	get(tenant, 403, "")
	permission = "finance.reconciliation.read"
	unit = a
	if strings.Contains(get(tenant, 200, `"differenceCount":1`), "expected") {
		t.Fatal("leaked amounts")
	}
	seedRun(t, d.Owner, b, "ok", "[]")
	unit = b
	get(tenant, 200, `"differenceCount":0`)
	seedRun(t, d.Owner, c, "difference", diff)
	permission = "finance.reconciliation_run.read"
	var page financehttp.ReconciliationRunList
	const path = all + "?status=difference&limit=1"
	if err = json.Unmarshal([]byte(get(path, 200, "-9007199254740991")), &page); err != nil || len(page.Items) != 1 || page.Items[0].UnitID != c || page.NextCursor == nil {
		t.Fatal(err, page)
	}
	get(path+"&cursor="+*page.NextCursor, 200, a.String())
	get(path+"&cursor="+*page.NextCursor+"A", 400, "invalid-cursor")
	get(all+"?cursor="+*page.NextCursor, 400, "invalid-cursor")
	get(all+"?unitId="+b.String(), 200, b.String())
	if log.actor != actor.String() || len(log.entries) != 3 || log.entries[0].Action != permission {
		t.Fatal(log.entries)
	}
	if !strings.Contains(log.entries[1].Note, "cursor="+*page.NextCursor) {
		t.Fatal(log.entries[1])
	}
	seedRun(t, d.Owner, a, "difference", `[{"check":"balance_mismatch","expected":-9007199254740991,"actual":1}]`)
	body := get(all, 200, `"amountOutOfRange":true`)
	if !strings.Contains(body, `"expected":null`) || !strings.Contains(body, `"actual":null`) || !strings.Contains(body, b.String()) || len(log.entries) != 5 {
		t.Fatal(body, log.entries)
	}
	if !strings.Contains(log.entries[3].Note, "amountOutOfRange=1") || log.entries[3].Action != permission {
		t.Fatal(log.entries[3])
	}
	log.fail = true
	get(all+"?status=ok", 503, "")
}
