//go:build integration

package integration

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
)

func TestReconciliationConsoleAccess(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	d := pg.NewDatabase(t)
	mods := fx.Options(access.Module, audit.Module, finance.Module)
	migrate(t, d.OwnerURL, mods)
	staff, other, unit := value.NewID(), value.NewID(), value.NewID()
	if _, err := d.Owner.Exec(ctx, "INSERT INTO access.console_member(account_id,created_by) VALUES($1,$1)", staff); err != nil {
		t.Fatal(err)
	}
	cfg := testConfig(d.AppURL)
	cfg.ConsoleDatabaseURL = d.ConsoleURL
	var h http.Handler
	auth := server.Middleware(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c := tenancy.WithSubject(r.Context(), r.Header.Get("X-Test-Subject"))
			if r.Header.Get("X-Test-Console") == "yes" {
				c = tenancy.WithConsoleIdentity(c)
			}
			next.ServeHTTP(w, r.WithContext(c))
		})
	})
	a := fx.New(fx.NopLogger, app.Kernel(ctx, cfg, slog.New(slog.DiscardHandler)), mods, app.OnFirstUse, app.Handler(&h),
		fx.Supply(fx.Annotated{Group: "api_middleware", Target: auth}))
	if err := a.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = a.Stop(context.Background()) })
	path := "/api/v1/finance/console/ledger/reconciliation-runs?status=difference&unitId=" + unit.String()
	for _, tc := range []struct {
		subject value.ID
		console string
		want    int
	}{
		{other, "yes", 403}, {staff, "no", 403}, {staff, "yes", 200},
	} {
		req := httptest.NewRequestWithContext(ctx, http.MethodGet, path, nil)
		req.Header.Set("X-Test-Subject", tc.subject.String())
		req.Header.Set("X-Test-Console", tc.console)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != tc.want {
			t.Fatalf("want %d, got %d %s", tc.want, w.Code, w.Body.String())
		}
	}
	var note string
	var count int
	err := d.Owner.QueryRow(ctx, `SELECT count(*),coalesce(max(note),'') FROM audit.entry WHERE action='finance.reconciliation_run.read' AND actor_kind='console' AND actor_subject=$1`, staff.String()).Scan(&count, &note)
	if err != nil || count != 1 || !strings.Contains(note, unit.String()) || !strings.Contains(note, "difference") || !strings.Contains(note, "cursor") {
		t.Fatal(err, count, note)
	}
}
