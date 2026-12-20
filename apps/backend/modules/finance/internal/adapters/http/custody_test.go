package http

import (
	"context"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

type custodyRoles struct {
	staff value.ID
	role  string
}

func (r custodyRoles) CurrentStaff(context.Context) (value.ID, error) { return r.staff, nil }
func (r custodyRoles) MembersWithRole(_ context.Context, role string) ([]value.ID, error) {
	if role == r.role {
		return []value.ID{r.staff}, nil
	}
	return nil, nil
}

func TestCustodyPermissionsAndLastFour(t *testing.T) {
	_, api := humatest.New(t)
	scope := tenancy.Scope{Unit: value.NewID(), Write: true}
	api.UseMiddleware(func(c huma.Context, next func(huma.Context)) {
		next(huma.WithContext(c, tenancy.With(tenancy.WithSubject(c.Context(), "staff"), scope)))
	})
	h := Savings{Custody: application.Custody{Roles: custodyRoles{value.NewID(), "treasurer"}}, Tasks: application.SavingsTasks{Roles: custodyRoles{value.NewID(), "homeroom_teacher"}}}
	h.registerCustodyContracts(app.Contracts{Unit: api, Allow: func(huma.Context, string) bool { return true }})
	if r := api.Get("/savings/tasks"); r.Code != 403 {
		t.Fatalf("teacher tasks: %d", r.Code)
	}
	for digits, want := range map[string]int{"4821": 403, "12345678": 422} {
		r := api.Post("/savings/bank-accounts", "Content-Type: application/json", "Idempotency-Key: bank", strings.NewReader(`{"label":"Tabungan","bankName":"Bank Contoh","accountNumberLast4":"`+digits+`"}`))
		if r.Code != want || want == 422 && !strings.Contains(r.Body.String(), "body.accountNumberLast4") {
			t.Fatal(r.Code, r.Body.String())
		}
	}
}

type emptyHandovers struct{ application.HandoverStore }

func (emptyHandovers) Handovers(context.Context, domain.CashActor, application.CashFilter) ([]domain.Handover, error) {
	return nil, nil
}

func TestCustodyHandoverNotFound(t *testing.T) {
	_, api := humatest.New(t)
	scope := tenancy.Scope{Unit: value.NewID(), Write: true}
	api.UseMiddleware(func(c huma.Context, next func(huma.Context)) {
		next(huma.WithContext(c, tenancy.With(tenancy.WithSubject(c.Context(), "staff"), scope)))
	})
	h := Savings{Handovers: application.Handovers{Roles: custodyRoles{value.NewID(), "treasurer"}, Store: emptyHandovers{}}}
	h.registerHandoverContracts(app.Contracts{Unit: api, Allow: func(huma.Context, string) bool { return true }})
	if r := api.Get("/savings/handovers/" + value.NewID().String()); r.Code != 404 || !strings.Contains(r.Body.String(), "not-found") {
		t.Fatal(r.Code, r.Body.String())
	}
}
