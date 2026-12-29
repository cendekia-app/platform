//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/privacy"
)

func TestWeeklyMetricsConsole(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	d := pg.NewDatabase(t)
	mods := fx.Options(access.Module, audit.Module, org.Module, privacy.Module, finance.Module)
	migrate(t, d.OwnerURL, mods)
	staff, foundation, unit, other := value.NewID(), value.NewID(), value.NewID(), value.NewID()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := d.Owner.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec("INSERT INTO access.console_member(account_id,created_by) VALUES($1,$1)", staff)
	seedOrgUnits(t, d.Owner, foundation, unit)
	seedOrgUnits(t, d.Owner, value.NewID(), other)
	exec(`INSERT INTO privacy.incident(id,foundation_id,unit_ids,detected_at,severity,summary)
 VALUES(gen_random_uuid(),$1,ARRAY[$2::uuid],'2027-01-11 03:00Z','critical','Insiden contoh')`, foundation, unit)
	for _, id := range []value.ID{unit, other} {
		exec(`INSERT INTO finance.pilot_usage_week VALUES
 ($1,'2027-01-11',5,4,3,0,0,1,4200000,5,0,now()),
 ($1,'2027-01-18',0,4,0,0,0,0,0,0,0,now()),
 ($1,'2027-01-25',5,4,4,0,0,1,15000,5,0,now())`, id)
	}
	large, first, units := value.NewID(), value.NewID(), make([]value.ID, 40)
	seedOrgUnits(t, d.Owner, large, first)
	for n := range units {
		units[n] = value.NewID()
	}
	exec(`INSERT INTO org.unit(id,name,institution_id,level) SELECT u,u::text,(SELECT institution_id FROM org.unit WHERE id=$2),'mi' FROM unnest($1::uuid[]) u`, units, first)
	exec(`INSERT INTO finance.pilot_usage_week
 SELECT u,w,5,1,1,0,0,1,1000,5,0,now() FROM unnest($1::uuid[]) u, unnest('{2027-01-11,2027-01-18}'::date[]) w`, units)
	cfg := testConfig(d.AppURL)
	cfg.ConsoleDatabaseURL = d.ConsoleURL
	var h http.Handler
	auth := server.Middleware(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c := tenancy.WithSubject(r.Context(), staff.String())
			if r.Header.Get("X-Test-Console") == "yes" {
				c = tenancy.WithConsoleIdentity(c)
			}
			next.ServeHTTP(w, r.WithContext(c))
		})
	})
	clock := &value.FixedClock{T: time.Date(2027, 1, 15, 3, 0, 0, 0, time.UTC)}
	a := fx.New(fx.NopLogger, app.Kernel(ctx, cfg, slog.New(slog.DiscardHandler)), mods, app.OnFirstUse, app.Handler(&h),
		fx.Supply(fx.Annotated{Group: "api_middleware", Target: auth}), fx.Replace(fx.Annotate(clock, fx.As(new(value.Clock)))))
	if err := a.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = a.Stop(context.Background()) })
	path := "/api/v1/finance/console/pilot-metrics?from=2027-01-11&to=2027-01-25&foundationId=" + foundation.String()
	for _, console := range []bool{false, true} {
		req := httptest.NewRequestWithContext(ctx, http.MethodGet, path, nil)
		if console {
			req.Header.Set("X-Test-Console", "yes")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if !console {
			if w.Code != 403 {
				t.Fatalf("non-console status %d", w.Code)
			}
			continue
		}
		var body struct {
			Weeks []struct {
				UnitID                     value.ID
				State                      string
				ActiveShare, DepositsTotal int
			}
			Months []struct{ CriticalOpened, CriticalOverThreeWorkingDays, MaxCriticalAgeWorkingDays int }
		}
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &body) != nil || strings.Contains(w.Body.String(), staff.String()) || len(body.Weeks) != 2 || len(body.Months) != 1 {
			t.Fatalf("unexpected metrics response, status %d", w.Code)
		}
		holiday, school, month := body.Weeks[0], body.Weeks[1], body.Months[0]
		if holiday.UnitID != unit || school.UnitID != unit || holiday.State != "no_school" || school.State != "below_target" || school.ActiveShare != 7500 || school.DepositsTotal != 4200000 || month.CriticalOpened != 1 || month.CriticalOverThreeWorkingDays != 1 || month.MaxCriticalAgeWorkingDays != 4 {
			t.Fatal("wrong foundation, weekly activity or incident age")
		}
	}
	req := httptest.NewRequestWithContext(ctx, http.MethodGet, strings.Replace(path, foundation.String(), large.String(), 1), nil)
	req.Header.Set("X-Test-Console", "yes")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if n := strings.Count(w.Body.String(), `"weekStart"`); w.Code != 200 || n != 80 {
		t.Fatalf("a foundation with 40 schools: status %d, %d weeks", w.Code, n)
	}
}
