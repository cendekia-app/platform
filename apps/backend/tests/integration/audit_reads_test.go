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

	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

// AC-008, AC-009, AC-011. Exercise the read port, real permission matrix and response barrier.
func TestAuditSensitiveReads(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, access.Module, org.Module, audit.Module)
	unit := value.NewID()
	seedOrgUnits(t, d.Owner, value.NewID(), unit)
	for _, role := range []string{"principal", "operator", "foundation_board"} {
		if _, err := d.Owner.Exec(ctx, `INSERT INTO access.membership(unit_id,subject,read_only) VALUES($1,$2,$3)`, unit, role, role == "foundation_board"); err != nil {
			t.Fatal(err)
		}
		if _, err := d.Owner.Exec(ctx, `INSERT INTO access.membership_role(unit_id,subject,role) VALUES($1,$2,$2)`, unit, role); err != nil {
			t.Fatal(err)
		}
	}
	var svc audit.Service
	a := fx.New(app.Kernel(ctx, testConfig(d.AppURL), slog.New(slog.DiscardHandler)), audit.Module, fx.Populate(&svc))
	if err := a.Start(ctx); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = a.Stop(context.Background()) }()
	ids := make([]value.ID, 1200)
	for i := range ids {
		ids[i] = value.NewID()
	}
	actor := tenancy.Actor{Kind: tenancy.ActorUser, Subject: "teacher", Role: "homeroom_teacher"}
	record := func(u value.ID, op, purpose string, targets []value.ID) {
		scoped := tenancy.With(tenancy.WithActor(ctx, actor), tenancy.Scope{Unit: u, Subject: actor.Subject, Write: true})
		if err := svc.RecordRead(scoped, audit.Read{Operation: op, Purpose: purpose, TargetType: "people.student", TargetIDs: targets}); err != nil {
			t.Fatal(err)
		}
	}
	record(unit, "getStudent", "view", ids[:1])
	record(unit, "exportStudents", "export", ids)
	record(value.NewID(), "getStudent", "view", ids[:1])
	router := signedInHandler(t, d.AppURL, access.Module, org.Module, audit.Module, enableAudit)
	list := func(role string) *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/api/v1/audit/reads?targetId="+ids[0].String(), nil)
		req.Header.Set(testSubject, role)
		req.Header.Set(tenancy.Header, unit.String())
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w
	}
	for _, role := range []string{"operator", "foundation_board"} {
		if w := list(role); w.Code != 403 {
			t.Errorf("%s status = %d", role, w.Code)
		}
	}
	w := list("principal")
	var page struct {
		Items []struct {
			Operation   string
			TargetCount int
			TargetIDs   []value.ID
		}
	}
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &page) != nil || len(page.Items) != 2 {
		t.Fatalf("list status = %d, count = %d", w.Code, len(page.Items))
	}
	if page.Items[0].TargetCount != 1200 || len(page.Items[0].TargetIDs) != 200 || page.Items[0].TargetIDs[199] != ids[199] || page.Items[1].Operation != "getStudent" {
		t.Fatal("wrong order or truncated target count")
	}
	var logged bool
	if err := d.Owner.QueryRow(ctx, `SELECT EXISTS(SELECT FROM audit.read_entry WHERE unit_id=$1 AND operation='listSensitiveReads' AND role='principal' AND target_count=2)`, unit).Scan(&logged); err != nil || !logged {
		t.Fatalf("viewer logged = %v, err = %v", logged, err)
	}
	if _, err := d.Owner.Exec(ctx, "REVOKE INSERT ON audit.read_entry FROM cendekia_app"); err != nil {
		t.Fatal(err)
	}
	if w := list("principal"); w.Code != 503 || !strings.Contains(w.Body.String(), "audit-unavailable") || strings.Contains(w.Body.String(), ids[0].String()) {
		t.Fatalf("unsafe response after insert failure, status = %d", w.Code)
	}
}
