package http_test

import (
	"context"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	financehttp "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

type cardPolicy struct {
	access.Service
	deny bool
}

func (p *cardPolicy) Can(context.Context, string, access.Target) error {
	if p.deny {
		return access.ErrForbidden
	}
	return nil
}

type rejectedCards struct{ application.CardRepository }

func (rejectedCards) Issue(context.Context, value.ID, string) (domain.IssuedCard, error) {
	return domain.IssuedCard{}, domain.ErrInvalidStatus
}
func (rejectedCards) Block(context.Context, value.ID, int32, string) (domain.IssuedCard, error) {
	return domain.IssuedCard{}, domain.ErrStaleVersion
}
func documentAPI(t *testing.T, h *financehttp.Savings) humatest.TestAPI {
	t.Helper()
	_, api := humatest.New(t)
	api.UseMiddleware(func(ctx huma.Context, next func(huma.Context)) {
		next(huma.WithContext(ctx, tenancy.WithSubject(ctx.Context(), "treasurer")))
	})
	h.RegisterContracts(app.Contracts{Unit: api, Global: api, Allow: func(huma.Context, string) bool { return true }})
	return api
}
func TestCardProblems(t *testing.T) {
	h := financehttp.NewSavings(nil)
	policy := &cardPolicy{}
	h.Documents = &application.Documents{Cards: rejectedCards{}, Reads: &application.AccountReads{Access: policy}}
	api := documentAPI(t, h)
	path := "/savings/accounts/" + value.NewID().String() + "/cards"
	if r := api.Post(path, "Idempotency-Key: first"); r.Code != 409 || !strings.Contains(r.Body.String(), "/invalid-status") {
		t.Fatal(r.Code, r.Body)
	}
	if r := api.Post("/savings/cards/"+value.NewID().String()+"/block", `If-Match: "2"`, "Content-Type: application/json", strings.NewReader(`{"reason":"lost"}`)); r.Code != 412 || !strings.Contains(r.Body.String(), "/version-conflict") {
		t.Fatal(r.Code, r.Body)
	}
	policy.deny = true
	if r := api.Post(path, "Idempotency-Key: second"); r.Code != 403 {
		t.Fatal(r.Code)
	}
}
