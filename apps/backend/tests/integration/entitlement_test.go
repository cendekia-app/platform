//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
)

func TestUnitEntitlements(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, entitlement.Module)
	start := func(url string, dest any) {
		a := fx.New(app.Kernel(ctx, testConfig(url), slog.New(slog.DiscardHandler)), entitlement.Module, fx.Populate(dest))
		if err := a.Start(ctx); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _, a = a.Stop(context.WithoutCancel(ctx)), nil })
	}
	var seed entitlement.Seeder
	var svc entitlement.Service
	start(d.ConsoleURL, &seed)
	start(d.AppURL, &svc)
	f, u, v := value.NewID(), value.NewID(), value.NewID()
	day := value.DayOf(time.Date(2027, 1, 4, 0, 0, 0, 0, time.UTC))
	for range 2 {
		if err := seed.Seed(tenancy.WithConsole(ctx), f, u); err != nil {
			t.Fatal(err)
		}
	}
	scope := func(unit value.ID) context.Context {
		return tenancy.With(ctx, tenancy.Scope{Unit: unit, Write: true, Foundation: f})
	}
	// The local owner can bypass RLS. Loading an empty unit first must not cache its sibling's finance activation.
	var owner entitlement.Service
	start(d.OwnerURL, &owner)
	for _, tc := range []struct {
		unit value.ID
		want entitlement.State
	}{{v, entitlement.NotActive}, {u, entitlement.Active}, {v, entitlement.NotActive}} {
		if got, err := owner.State(scope(tc.unit), tc.unit, "finance", day); err != nil || got != tc.want {
			t.Errorf("owner calendar: %s, want %s (%v)", got, tc.want, err)
		}
	}
	state, err := svc.State(scope(u), u, "finance", day)
	if err != nil || state != entitlement.Active {
		t.Fatalf("finance: %s %v", state, err)
	}
	if _, err := svc.State(scope(v), u, "finance", day); err == nil {
		t.Fatal("read another unit through warm cache")
	}
	if limit, err := svc.StudentCap(scope(u), f, day); err != nil || limit != 1000 {
		t.Fatalf("cap %d want 1000: %v", limit, err)
	}
	if err := svc.CheckStudentQuota(scope(u), 999, 1, day); err != nil {
		t.Fatal(err)
	}
	if err := svc.CheckStudentQuota(scope(u), 1000, 1, day); !errors.Is(err, entitlement.ErrQuotaExceeded) {
		t.Fatal(err)
	}
	pool, err := db.OpenPool(ctx, d.AppURL, "entitlement", 2)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := db.InTenantBatch(scope(u), pool, func(b *pgx.Batch) {
		b.Queue(`INSERT INTO activation(id,agreement_id,unit_id,module,starts_on,ends_on,created_by)
SELECT $1,id,$2,'exam',starts_on,ends_on,'operator' FROM agreement`, value.NewID(), u)
	}); err == nil {
		t.Fatal("tenant inserted an activation")
	}

	for _, tc := range []struct {
		ctx  context.Context
		want int
	}{{scope(u), 2}, {scope(v), 0}, {tenancy.With(ctx, tenancy.Scope{Units: []value.ID{u, v}}), 2}} {
		var n int
		err = db.InTenantBatch(tc.ctx, pool, func(b *pgx.Batch) {
			b.Queue("SELECT count(*) FROM activation").QueryRow(func(row pgx.Row) error { return row.Scan(&n) })
		})
		if err != nil || n != tc.want {
			t.Fatalf("activation count %d want %d: %v", n, tc.want, err)
		}
	}
	if err := db.InTenantBatch(scope(u), pool, func(b *pgx.Batch) { b.Queue("UPDATE activation SET ends_on=starts_on") }); err == nil {
		t.Fatal("tenant changed activations")
	}
}

func TestFinanceEntitlementHTTP(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, modules.All)
	f, u, account, agreement := value.NewID(), value.NewID(), value.NewID(), value.NewID()
	other := value.NewID()
	seedOrgUnits(t, d.Owner, f, u, other)
	d.ClearSavings(t, u)
	b := &pgx.Batch{}
	b.Queue("INSERT INTO access.membership(unit_id,subject,read_only) VALUES ($1,'operator',false)", u)
	b.Queue("INSERT INTO access.membership_role(unit_id,subject,role) VALUES ($1,'operator','operator')", u)
	b.Queue("INSERT INTO finance.savings_account(id,unit_id,student_id) VALUES ($1,$2,$3)", account, u, value.NewID())
	b.Queue(`INSERT INTO entitlement.agreement(id,foundation_id,reference,plan_code,student_quota,starts_on,ends_on,created_by)
VALUES($1,$2,'test','test',1000,'2026-12-15','2027-06-30','test')`, agreement, f)
	b.Queue(`INSERT INTO entitlement.activation(id,agreement_id,unit_id,module,starts_on,ends_on,created_by)
VALUES($1,$2,$3,'core','2026-12-15','2027-06-30','test'),($4,$2,$3,'finance','2027-01-04','2027-06-30','test')`, value.NewID(), agreement, u, value.NewID())
	if err := d.Owner.SendBatch(ctx, b).Close(); err != nil {
		t.Fatal(err)
	}
	clock := &value.FixedClock{T: time.Date(2027, 1, 3, 16, 59, 59, 0, time.UTC)}
	var h http.Handler
	a := fx.New(app.Kernel(ctx, testConfig(d.AppURL), slog.New(slog.DiscardHandler)), modules.All, fx.Replace(fx.Annotate(clock, fx.As(new(value.Clock)))), app.Handler(&h))
	if err := a.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, a = a.Stop(context.WithoutCancel(ctx)), nil })
	call := func(path, key string, want int) string {
		t.Helper()
		method, body := "GET", ""
		if key != "" {
			method, body = "POST", `{"lines":[{"accountId":"`+account.String()+`","amount":10000}]}`
		}
		req := httptest.NewRequestWithContext(ctx, method, "/api/v1/"+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set(tenancy.Header, u.String())
		if key != "" {
			req.Header.Set("Idempotency-Key", key)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("%s got %d want %d: %s", path, rec.Code, want, rec.Body)
		}
		return rec.Body.String()
	}
	const deposit = "finance/savings/deposits/collective"
	if got := call(deposit, "first", 403); !strings.Contains(got, "module-not-active") {
		t.Fatal(got)
	}
	const list = "entitlement/entitlements"
	if got := call(list, "", 200); !strings.Contains(got, `"startsOn":"2027-01-04"`) {
		t.Fatal(got)
	}
	clock.T = clock.T.Add(time.Second)
	call(deposit, "first", 201)
	var page struct {
		Items []struct{ Module, State string }
	}
	if err := json.Unmarshal([]byte(call(list, "", 200)), &page); err != nil || len(page.Items) < 3 {
		t.Fatalf("catalogue: %v %v", page, err)
	}
	for _, item := range page.Items {
		want := "not_active"
		if item.Module == "core" || item.Module == "finance" {
			want = "active"
		}
		if item.State != want {
			t.Fatalf("%s got %s want %s", item.Module, item.State, want)
		}
	}
	clock.T = time.Date(2027, 6, 30, 16, 59, 59, 0, time.UTC)
	call(deposit, "second", 201)
	clock.T = clock.T.Add(time.Second)
	if got := call(deposit, "third", 403); !strings.Contains(got, "module-read-only") || !strings.Contains(got, "Masa aktif modul ini sudah berakhir; data hanya bisa dilihat") {
		t.Fatal(got)
	}
	if got := call("finance/savings/accounts/"+account.String(), "", 200); !strings.Contains(got, `"balance":20000`) {
		t.Fatal(got)
	}

	signed := signedInHandler(t, d.AppURL, modules.All, fx.Replace(fx.Annotate(clock, fx.As(new(value.Clock)))))
	for _, tc := range []struct {
		method, path string
		unit         value.ID
		status       int
		problem      string
	}{
		{"GET", list, other, 403, "no-membership"},
		{"GET", "finance/savings/handovers/" + value.NewID().String(), other, 403, "no-membership"},
		{"GET", "people/students", u, 200, ""},
		{"PATCH", "people/students/" + value.NewID().String(), u, 403, "module-read-only"},
		{"GET", "setting/number-series", u, 200, ""},
	} {
		req := httptest.NewRequestWithContext(ctx, tc.method, "/api/v1/"+tc.path, nil)
		req.Header.Set(tenancy.Header, tc.unit.String())
		req.Header.Set(testSubject, "operator")
		rec := httptest.NewRecorder()
		signed.ServeHTTP(rec, req)
		if rec.Code != tc.status || !strings.Contains(rec.Body.String(), tc.problem) {
			t.Errorf("%s got %d want %d: %s", tc.path, rec.Code, tc.status, rec.Body)
		}
	}
}
