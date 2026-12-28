//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

func seedOrgUnits(t *testing.T, pool *pgxpool.Pool, f value.ID, units ...value.ID) {
	t.Helper()
	b := &pgx.Batch{}
	i := value.NewID()
	b.Queue("INSERT INTO org.foundation(id,name) VALUES($1,'Yayasan')", f)
	b.Queue("INSERT INTO org.institution(id,name,foundation_id) VALUES($1,'Lembaga',$2)", i, f)
	for n, u := range units {
		level := []string{"tk", "mi", "mts"}[n]
		b.Queue("INSERT INTO org.unit(id,name,institution_id,level) VALUES($1,$2,$3,$2)", u, level, i)
	}
	if err := pool.SendBatch(t.Context(), b).Close(); err != nil {
		t.Fatal(err)
	}
}

// TestFoundationScope exercises spec 0004 AC-016 and AC-017 through access,
// the kernel, the org service and the application database role.
func TestFoundationScope(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, access.Module, org.Module)
	f, other := value.NewID(), value.NewID()
	tk, mi, mts, outside := value.NewID(), value.NewID(), value.NewID(), value.NewID()
	seedOrgUnits(t, d.Owner, f, tk, mi, mts)
	seedOrgUnits(t, d.Owner, other, outside)
	b := &pgx.Batch{}
	for role, units := range map[string][]value.ID{"foundation_board": {tk, mi, mts}, "principal": {mi, outside}} {
		for _, u := range units {
			b.Queue("INSERT INTO access.membership(unit_id,subject,read_only) VALUES($1,$2,$3)", u, role, role == "foundation_board")
			b.Queue("INSERT INTO access.membership_role(unit_id,subject,role) VALUES($1,$2,$2)", u, role)
		}
	}
	if err := d.Owner.SendBatch(ctx, b).Close(); err != nil {
		t.Fatal(err)
	}
	var resolver tenancy.Resolver
	var svc org.Service
	h := signedInHandler(t, d.AppURL, access.Module, org.Module, fx.Populate(&resolver, &svc))
	request := func(subject, method, path string, foundation, unit value.ID) *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(ctx, method, "/api/v1/org/"+path, nil)
		req.Header.Set(testSubject, subject)
		req.Header.Set(tenancy.FoundationHeader, foundation.String())
		req.Header.Set(tenancy.Header, unit.String())
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	for role, want := range map[string][]value.ID{"foundation_board": {tk, mi, mts}, "principal": {mi}} {
		rec := request(role, "GET", "foundation/units", f, outside)
		var page struct{ Items []org.UnitInfo }
		if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &page) != nil {
			t.Fatalf("%s: %d %s", role, rec.Code, rec.Body)
		}
		got := make([]value.ID, 0, len(page.Items))
		for _, item := range page.Items {
			if item.FoundationID != f || item.TimeZone != "Asia/Jakarta" {
				t.Fatalf("wrong summary: %+v", item)
			}
			got = append(got, item.ID)
		}
		if !slices.Equal(got, want) {
			t.Fatalf("%s units %v, want %v", role, got, want)
		}
	}
	first := request("foundation_board", "GET", "foundation/units?limit=2", f, outside)
	var page struct {
		Items      []org.UnitInfo
		NextCursor string
	}
	if first.Code != 200 || json.Unmarshal(first.Body.Bytes(), &page) != nil || len(page.Items) != 2 || page.NextCursor == "" {
		t.Fatalf("first page: %d %s", first.Code, first.Body)
	}
	second := request("foundation_board", "GET", "foundation/units?limit=2&cursor="+page.NextCursor, f, outside)
	page.NextCursor = ""
	if second.Code != 200 || json.Unmarshal(second.Body.Bytes(), &page) != nil || len(page.Items) != 1 || page.Items[0].ID != mts || page.NextCursor != "" {
		t.Fatalf("last page: %d %s", second.Code, second.Body)
	}
	if rec := request("principal", "GET", "foundation/units?cursor="+tk.String(), f, outside); rec.Code != 422 {
		t.Fatalf("foreign cursor: %d", rec.Code)
	}
	rec := request("foundation_board", "GET", "foundation/units", other, mi)
	var problem struct{ Type string }
	if rec.Code != 403 || json.Unmarshal(rec.Body.Bytes(), &problem) != nil || problem.Type != "https://cendekia.app/problems/no-membership" {
		t.Fatalf("forged foundation: %d %s", rec.Code, rec.Body)
	}
	if rec = request("foundation_board", "PATCH", "unit", f, tk); rec.Code != 403 {
		t.Fatalf("board write: %d", rec.Code)
	}
	s, err := resolver.Resolve(ctx, "principal", mi)
	if err != nil || s.Foundation != f || !s.Write {
		t.Fatalf("unit scope %+v: %v", s, err)
	}
	member := tenancy.With(ctx, s)
	info, err := svc.Unit(member, mi)
	if err != nil || info.FoundationID != f || info.ID != mi {
		t.Fatalf("binding %+v: %v", info, err)
	}
	if _, err = svc.Unit(member, outside); !errors.Is(err, org.ErrNotFound) {
		t.Fatalf("foreign binding: %v", err)
	}
	pool, err := pgxpool.New(ctx, d.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	board, err := resolver.ResolveFoundation(ctx, "foundation_board", f)
	if err != nil {
		t.Fatal(err)
	}
	checkReadOnly(t, tenancy.With(ctx, board), pool, mi)
	if _, err := d.Owner.Exec(ctx, "DELETE FROM access.membership WHERE subject='principal' AND unit_id=$1", mi); err != nil {
		t.Fatal(err)
	}
	if rec := request("principal", "GET", "foundation/units", f, mi); rec.Code != 403 {
		t.Fatalf("revoked membership: %d", rec.Code)
	}
}

func checkReadOnly(t *testing.T, ctx context.Context, pool *pgxpool.Pool, unit value.ID) {
	t.Helper()
	err := db.InTenantBatch(ctx, pool, func(b *pgx.Batch) {
		b.Queue("INSERT INTO org.official_appointment(id,unit_id,position,name,effective_from) VALUES($1,$2,'principal','Contoh',current_date)", value.NewID(), unit)
	})
	var pgerr *pgconn.PgError
	if !errors.As(err, &pgerr) || pgerr.Code != "42501" {
		t.Fatalf("expected RLS denial, got %v", err)
	}
}

// TestFoundationScopeSkipsRevokedMembership: a revoked membership grants no unit
// in a foundation scope, even before any unit is selected.
func TestFoundationScopeSkipsRevokedMembership(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, access.Module, org.Module)
	f := value.NewID()
	tk, mi := value.NewID(), value.NewID()
	seedOrgUnits(t, d.Owner, f, tk, mi)
	b := &pgx.Batch{}
	for _, u := range []value.ID{tk, mi} {
		b.Queue("INSERT INTO access.membership(unit_id,subject,read_only) VALUES($1,'principal',false)", u)
		b.Queue("INSERT INTO access.membership_role(unit_id,subject,role) VALUES($1,'principal','principal')", u)
	}
	b.Queue("UPDATE access.membership SET status='revoked',revoked_at=now() WHERE unit_id=$1", tk)
	if err := d.Owner.SendBatch(ctx, b).Close(); err != nil {
		t.Fatal(err)
	}
	h := signedInHandler(t, d.AppURL, access.Module, org.Module)
	req := httptest.NewRequestWithContext(ctx, "GET", "/api/v1/org/foundation/units", nil)
	req.Header.Set(testSubject, "principal")
	req.Header.Set(tenancy.FoundationHeader, f.String())
	req.Header.Set(tenancy.Header, mi.String())
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var page struct{ Items []org.UnitInfo }
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &page) != nil {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if len(page.Items) != 1 || page.Items[0].ID != mi {
		t.Fatalf("units %+v, want only %v", page.Items, mi)
	}
}

func TestRelayDirectory(t *testing.T) {
	t.Parallel()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, access.Module, org.Module)
	u, v, w := value.NewID(), value.NewID(), value.NewID()
	seedOrgUnits(t, d.Owner, value.NewID(), u, v)
	seedOrgUnits(t, d.Owner, value.NewID(), w)
	ctx := tenancy.With(t.Context(), tenancy.Scope{Subject: event.RelaySubject, Unit: u, Write: true})
	for _, url := range []string{d.WorkerURL, d.AppURL} {
		pool, err := db.OpenPool(ctx, url, "org", 1)
		if err != nil {
			t.Fatal(err)
		}
		defer pool.Close()
		var ids []value.ID
		err = db.InTenantBatch(ctx, pool, func(b *pgx.Batch) {
			b.Queue("SELECT * FROM org.relay_foundation_peers()").Query(func(rows pgx.Rows) error {
				var collectErr error
				ids, collectErr = pgx.CollectRows(rows, pgx.RowTo[value.ID])
				return collectErr
			})
		})
		if url == d.WorkerURL {
			if err != nil || !slices.Equal(ids, []value.ID{v}) {
				t.Fatalf("expected only sibling: %v %v", ids, err)
			}
		} else {
			var pgErr *pgconn.PgError
			if !errors.As(err, &pgErr) || pgErr.Code != "42501" {
				t.Fatalf("app may enumerate siblings: %v", err)
			}
		}
	}
}
