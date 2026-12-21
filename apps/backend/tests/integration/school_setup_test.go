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

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

type madrasah struct{ org.Service }

func (madrasah) Unit(_ context.Context, id org.UnitID) (org.UnitInfo, error) {
	return org.UnitInfo{ID: id, Level: "mts"}, nil
}

// TestSchoolSetupOverHTTP covers AC-001, AC-002, AC-006, AC-007 and FR-058.
func TestSchoolSetupOverHTTP(t *testing.T) {
	t.Parallel()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, roster.Module, people.Module, audit.Module)
	unit := value.NewID()
	ctx := tenancy.With(tenancy.WithSubject(t.Context(), "operator"), tenancy.Scope{Unit: unit, Foundation: value.NewID(), Subject: "operator", Write: true})
	trail := &rosterTrail{}
	clock := value.FixedClock{T: time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)}
	var routes app.RoutesIn
	instance := fx.New(app.Kernel(ctx, testConfig(d.AppURL), slog.New(slog.DiscardHandler)), people.Module, roster.Module, audit.Module,
		fx.Decorate(func(inner audit.Service) audit.Service { trail.Service = inner; return trail }),
		fx.Replace(fx.Annotate(clock, fx.As(new(value.Clock)))),
		fx.Provide(func() access.Service { return &rosterPermissions{allowed: access.Filter{All: true}} },
			func() entitlement.Service { return rosterCore{} }, func() org.Service { return madrasah{} }),
		fx.Populate(&routes))
	if err := instance.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = instance.Stop(context.Background()) })
	router := server.NewRouter(server.Options{Timeout: time.Minute, Log: slog.New(slog.DiscardHandler), TrustedProxy: true})
	api := huma.NewGroup(humago.New(router.API(), huma.DefaultConfig("Roster test", "1")), "/api")
	for _, r := range routes.All {
		if r.Module == roster.Name {
			r.Contracts(app.Contracts{Unit: api, Global: api, Allow: func(huma.Context, string) bool { return true }})
		}
	}
	type record struct {
		ID        value.ID `json:"id"`
		Code      string   `json:"code"`
		Version   int32    `json:"version"`
		Position  int32    `json:"position"`
		Semesters []record `json:"semesters"`
		Items     []record `json:"items"`
	}
	call := func(method, path, body string, status int, contains string) record {
		t.Helper()
		req := httptest.NewRequestWithContext(ctx, method, "/api"+path, strings.NewReader(body))
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		req.Header.Set("Idempotency-Key", value.NewID().String())
		req.Header.Set("If-Match", `"1"`)
		req.Header.Set("X-Forwarded-For", "198.51.100.7, 203.0.113.9")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != status || !strings.Contains(w.Body.String(), contains) {
			t.Fatalf("%s %s = %d %s, want %d %s", method, path, w.Code, w.Body, status, contains)
		}
		var out record
		if status >= 400 {
			return out
		}
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	year := func(name, start, end, first, second string) string {
		return `{"name":"` + name + `","startsOn":"` + start + `","endsOn":"` + end + `","semesters":[{"number":1,"startsOn":"` + start + `","endsOn":"` + first + `"},{"number":2,"startsOn":"` + second + `","endsOn":"` + end + `"}]}`
	}
	current := year("2026/2027", "2026-07-01", "2027-06-30", "2026-12-31", "2027-01-01")

	trail.fail = true
	call(http.MethodPost, "/school-years", current, 503, "audit-unavailable")
	trail.fail = false
	y := call(http.MethodPost, "/school-years", current, 201, `"planned"`)
	if y.Version != 1 || len(y.Semesters) != 2 {
		t.Fatalf("AC-001: %+v", y)
	}
	call(http.MethodPost, "/school-years", year("2026/2028", "2028-07-01", "2029-06-30", "2028-12-31", "2029-01-01"), 422, "body.name")
	call(http.MethodPost, "/school-years", year("2027/2028", "2027-06-01", "2028-06-30", "2027-12-31", "2028-01-01"), 422, "school-year-overlap")
	call(http.MethodPost, "/school-years", year("2027/2028", "2027-07-01", "2028-06-30", "2027-12-31", "2027-12-15"), 422, "semester-dates-invalid")
	call(http.MethodPatch, "/semesters/"+y.Semesters[0].ID.String(), `{"endsOn":"2026-12-30"}`, 200, "2026-12-30")
	call(http.MethodPost, "/school-years/"+y.ID.String()+"/activate", "", 200, `"active"`)

	grades := call(http.MethodPost, "/grade-levels/seed", "", 201, `"items"`).Items
	if len(grades) != 3 || grades[0].Code != "7" || grades[1].Code != "8" || grades[2].Code != "9" || grades[2].Position != 3 {
		t.Fatalf("AC-006: %+v", grades)
	}
	call(http.MethodPost, "/grade-levels/seed", "", 409, "grade-levels-exist")
	if _, err := d.Owner.Exec(ctx, "INSERT INTO roster.class_group(id,unit_id,school_year_id,grade_level_id,name) VALUES ($1,$2,$3,$4,'7A')", value.NewID(), unit, y.ID, grades[0].ID); err != nil {
		t.Fatal(err)
	}
	call(http.MethodPost, "/grade-levels/"+grades[0].ID.String()+"/archive", "", 409, "grade-level-in-use")
	call(http.MethodPost, "/grade-levels/"+grades[1].ID.String()+"/archive", "", 200, `"archived":true`)
	call(http.MethodPatch, "/grade-levels/"+grades[2].ID.String(), `{"name":"Kelas IX"}`, 200, "Kelas IX")

	for action, want := range map[string]struct {
		n       int
		changes string
	}{
		"roster.school_year.create":   {1, `[{"field":"label","new":"2026/2027"},{"field":"status","new":"planned"},{"field":"startsOn","new":"2026-07-01"}]`},
		"roster.school_year.activate": {1, `[{"field":"status","old":"planned","new":"active"}]`},
		"roster.semester.update":      {1, `[{"field":"endsOn","old":"2026-12-31","new":"2026-12-30"}]`},
		"roster.grade_level.create":   {3, `[{"field":"archived","new":"false"}]`},
		"roster.grade_level.archive":  {1, `[{"field":"archived","old":"false","new":"true"}]`},
		"roster.grade_level.update":   {1, `[{"field":"label","old":"9","new":"Kelas IX"}]`},
	} {
		var n int
		if err := d.Owner.QueryRow(ctx, `SELECT count(*) FROM audit.entry WHERE unit_id=$1 AND action=$2 AND actor_subject='operator' AND source_ip='203.0.113.9' AND changes @> $3::jsonb`, unit, action, want.changes).Scan(&n); err != nil || n != want.n {
			var got string
			_ = d.Owner.QueryRow(ctx, "SELECT string_agg(changes::text, ' ') FROM audit.entry WHERE action=$1", action).Scan(&got)
			t.Errorf("%s: %d entries, want %d (%v): %s", action, n, want.n, err, got)
		}
	}
	var total int
	if err := d.Owner.QueryRow(ctx, "SELECT count(*) FROM audit.entry WHERE unit_id=$1", unit).Scan(&total); err != nil || total != 8 {
		t.Fatalf("%d entries, want 8 (%v)", total, err)
	}
}
