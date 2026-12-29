package http

import (
	"context"
	"encoding/json"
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
func (r custodyRoles) CurrentRoles(context.Context) ([]string, error) { return []string{r.role}, nil }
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

type multiRoles struct {
	staff value.ID
	roles map[string]bool
}

func (r multiRoles) CurrentStaff(context.Context) (value.ID, error) { return r.staff, nil }
func (r multiRoles) CurrentRoles(context.Context) (held []string, _ error) {
	for role, has := range r.roles {
		if has {
			held = append(held, role)
		}
	}
	return held, nil
}
func (r multiRoles) MembersWithRole(_ context.Context, role string) ([]value.ID, error) {
	if r.roles[role] {
		return []value.ID{r.staff}, nil
	}
	return nil, nil
}

type fakeCustodyStore struct {
	application.CustodyStore
	rows []domain.CustodyAccount
}

func (s fakeCustodyStore) Accounts(context.Context, domain.CashActor, application.CustodyFilter) ([]domain.CustodyAccount, error) {
	return s.rows, nil
}

func TestCustodyCanPayWithdrawalMatchesWriteRule(t *testing.T) {
	me, other := value.NewID(), value.NewID()
	rows := []domain.CustodyAccount{
		{ID: value.NewID(), Kind: "safe", Label: "Brankas", Status: "active"},
		{ID: value.NewID(), Kind: "safe", Label: "Brankas lama", Status: "closed"},
		{ID: value.NewID(), Kind: "staff", Holder: &me, Label: "Kas saya", Status: "active"},
		{ID: value.NewID(), Kind: "staff", Holder: &other, Label: "Kas lain", Status: "active"},
		{ID: value.NewID(), Kind: "bank", Label: "Bank", Status: "active"},
	}
	for _, tc := range []struct {
		name  string
		roles map[string]bool
		want  []bool
	}{
		{"treasurer only", map[string]bool{"treasurer": true}, []bool{true, false, false, false, false}},
		{"teller only", map[string]bool{"teller": true}, []bool{false, false, true, false, false}},
		{"treasurer and teller", map[string]bool{"treasurer": true, "teller": true}, []bool{true, false, true, false, false}},
		{"treasurer and homeroom", map[string]bool{"treasurer": true, "homeroom_teacher": true}, []bool{true, false, false, false, false}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, api := humatest.New(t)
			scope := tenancy.Scope{Unit: value.NewID(), Write: true}
			api.UseMiddleware(func(c huma.Context, next func(huma.Context)) {
				next(huma.WithContext(c, tenancy.With(tenancy.WithSubject(c.Context(), "staff"), scope)))
			})
			h := Savings{Custody: application.Custody{Roles: multiRoles{staff: me, roles: tc.roles}, Store: fakeCustodyStore{rows: rows}}}
			h.registerCustodyContracts(app.Contracts{Unit: api, Allow: func(huma.Context, string) bool { return true }})
			res := api.Get("/savings/custody-accounts")
			if res.Code != 200 {
				t.Fatalf("status %d body %s", res.Code, res.Body.String())
			}
			var page CustodyAccountPage
			if err := json.Unmarshal(res.Body.Bytes(), &page); err != nil {
				t.Fatal(err)
			}
			for i, want := range tc.want {
				if page.Items[i].CanPayWithdrawal != want {
					t.Errorf("row %d (%s): canPayWithdrawal=%v, want %v", i, page.Items[i].Label, page.Items[i].CanPayWithdrawal, want)
				}
			}
		})
	}
}
