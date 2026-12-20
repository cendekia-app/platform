package http_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	financehttp "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

type deskRoles struct {
	access.Service
	id value.ID
}

func (r deskRoles) CurrentStaff(context.Context) (value.ID, error) { return r.id, nil }
func (r deskRoles) MembersWithRole(_ context.Context, role string) ([]value.ID, error) {
	if role == "treasurer" {
		return []value.ID{r.id}, nil
	}
	return nil, nil
}

func (r deskRoles) Can(_ context.Context, p string, _ access.Target) error {
	if p == "finance.purpose.propose" || p == "finance.purpose_payment.approve" {
		return access.ErrForbidden
	}
	return nil
}

func (r deskRoles) Filter(context.Context, string, value.Date) (access.Filter, error) {
	return access.Filter{All: true}, nil
}

type deskStore struct {
	application.DebitStore
	err error
}

func (s *deskStore) Decide(context.Context, domain.CashActor, domain.DeskDecision, string) (domain.DebitRequest, bool, error) {
	return domain.DebitRequest{}, false, s.err
}

func TestDeskRefusals(t *testing.T) {
	_, api := humatest.New(t)
	scope := tenancy.Scope{Unit: value.NewID(), Write: true}
	api.UseMiddleware(func(ctx huma.Context, next func(huma.Context)) {
		next(huma.WithContext(ctx, tenancy.With(tenancy.WithSubject(ctx.Context(), "treasurer"), scope)))
	})
	store := &deskStore{}
	clock := value.FixedClock{T: time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)}
	h := financehttp.NewSavings(nil)
	h.Debits = application.Debits{Roles: deskRoles{id: value.NewID()}, Clock: clock, Store: store}
	h.RegisterContracts(app.Contracts{Unit: api, Global: api, Allow: func(huma.Context, string) bool { return true }})
	id := value.NewID().String()
	if r := api.Post("/savings/purposes", "Idempotency-Key: my-key", "Content-Type: application/json", strings.NewReader(`{"name":"Atlas"}`)); r.Code != 403 {
		t.Fatal(r.Code, r.Body)
	}
	if r := api.Post("/savings/purpose-payments/"+id+"/approve", "Idempotency-Key: my-key", `If-Match: "1"`); r.Code != 403 {
		t.Fatal(r.Code, r.Body)
	}
	for _, tc := range []struct {
		err  error
		code int
		part string
	}{{&people.ErrPINIncorrect{AttemptsLeft: 4}, 422, `"attemptsLeft":4`}, {&people.ErrPINLocked{Until: clock.Now().Add(time.Hour)}, 429, "pin-locked"}, {people.ErrPINNotSet, 422, "pin-not-set"}, {domain.ErrCashMissing, 404, "not-found"}, {domain.Refusal("request-expired"), 409, "request-expired"}} {
		store.err = tc.err
		r := api.Post("/savings/deductions/"+id+"/approve", "Idempotency-Key: my-key", `If-Match: "1"`, "Content-Type: application/json", strings.NewReader(`{"channel":"teller_pin","guardianId":"`+id+`","pin":"123456"}`))
		if r.Code != tc.code || !strings.Contains(r.Body.String(), tc.part) || strings.Contains(r.Body.String(), "123456") {
			t.Fatal(r.Code, r.Body)
		}
		if tc.code == 429 && r.Header().Get("Retry-After") != "1800" {
			t.Fatal(r.Header())
		}
	}
}
