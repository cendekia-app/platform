//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"fmt"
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
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

type appointmentResult struct {
	ID          string
	Name        string
	Version     int
	EffectiveTo string
	Items       []appointmentResult
	Type        string
}

func TestDatedOfficials(t *testing.T) {
	t.Parallel()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, org.Module, audit.Module)
	ctx := t.Context()
	unit, other := value.NewID(), value.NewID()
	seedOrgUnits(t, d.Owner, value.NewID(), unit, other)
	var routes app.RoutesIn
	var service org.Service
	clock := value.FixedClock{T: time.Date(2027, 1, 10, 0, 0, 0, 0, time.UTC)}
	instance := fx.New(app.Kernel(ctx, testConfig(d.AppURL), slog.New(slog.DiscardHandler)), org.Module, fx.Replace(fx.Annotate(clock, fx.As(new(value.Clock)))), audit.Module, fx.Populate(&routes, &service))
	if err := instance.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = instance.Stop(context.Background()) })
	mux := http.NewServeMux()
	api := humago.New(mux, huma.DefaultConfig("org", "1"))
	for _, r := range routes.All {
		if r.Module == org.Name {
			r.Contracts(app.Contracts{Unit: api, Global: api, Allow: func(huma.Context, string) bool { return true }})
		}
	}
	subject := value.NewID().String()
	scope := func(id value.ID) context.Context {
		return tenancy.With(tenancy.WithSubject(ctx, subject), tenancy.Scope{Unit: id, Write: true, Subject: subject})
	}
	call := func(id value.ID, method, path, body, key string, want int) appointmentResult {
		t.Helper()
		req := httptest.NewRequestWithContext(scope(id), method, "/officials"+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", key)
		req.Header.Set("If-Match", `"1"`)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("%s %s: %d %s", method, path, w.Code, w.Body)
		}
		var got appointmentResult
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		return got
	}
	create := func(name, date string, status int) appointmentResult {
		return call(unit, "POST", "", fmt.Sprintf(`{"position":"principal","name":"%s","effectiveFrom":"%s"}`, name, date), name, status)
	}
	call(unit, "POST", "", `{"position":"principal","name":"A","effectiveFrom":"2026-07-01","identifier":{"kind":"nip","value":"123456789012345678"}}`, "missingEvidence", 422)
	a := create("A", "2026-07-01", 201)
	b := create("B", "2027-01-04", 201)
	if create("A", "2026-07-01", 201).ID != a.ID {
		t.Fatal("replay")
	}
	if !strings.HasSuffix(create("C", "2027-01-04", 422).Type, "appointment-out-of-order") {
		t.Fatal("order")
	}
	old := call(unit, "GET", "?on=2027-01-03", "", "get", 200).Items
	if len(old) != 1 || old[0].Name != "A" || old[0].EffectiveTo != "2027-01-03" {
		t.Fatal(old)
	}
	day, _ := value.ParseDate("2027-01-03")
	head, err := service.LetterheadOn(scope(unit), unit, day)
	if err != nil || len(head.Officials) != 1 || head.Officials[0].Name != "A" {
		t.Fatal(head, err)
	}
	if got := call(unit, "GET", "?on=2027-01-04", "", "get", 200).Items; len(got) != 1 || got[0].Name != "B" {
		t.Fatal(got)
	}
	path := "/" + b.ID
	if !strings.HasSuffix(call(other, "PATCH", path, `{"name":"X"}`, "edit", 404).Type, "not-found") {
		t.Fatal("foreign appointment")
	}
	if len(call(other, "GET", "", "", "get", 200).Items) != 0 {
		t.Fatal("foreign list")
	}
	call(unit, "PATCH", path, `{"effectiveFrom":"2027-02-01"}`, "move", 409)
	call(unit, "POST", path+"/cancel", "", "cancel", 409)
	if call(unit, "PATCH", path, `{"name":"Corrected"}`, "edit", 200).Version != 2 {
		t.Fatal("version")
	}
	call(unit, "PATCH", path, `{"name":"Stale"}`, "edit", 412)
	future := create("D", "2027-03-01", 201)
	call(unit, "POST", "/"+future.ID+"/cancel", "", "cancel", 200)
	got := call(unit, "GET", "?on=2027-03-01", "", "get", 200).Items
	if len(got) != 1 || got[0].Name != "Corrected" || got[0].EffectiveTo != "" {
		t.Fatal(got)
	}
	var events, logs int
	if err := d.Owner.QueryRow(ctx, "SELECT (SELECT count(*) FROM org.outbox WHERE name='org.official_appointed'),(SELECT count(*) FROM audit.entry WHERE action LIKE 'org.official.%')").Scan(&events, &logs); err != nil || events != 3 || logs != 5 {
		t.Fatal(events, logs, err)
	}
	if err := d.Owner.QueryRow(ctx, `SELECT count(*) FROM audit.entry WHERE action='org.official.create' AND actor_subject=$1 AND changes @> '[{"field":"name","secret":true},{"field":"position","secret":false}]'`, subject).Scan(&logs); err != nil || logs != 3 {
		t.Fatal(logs, err)
	}
}
