package http_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	financehttp "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

type scanStore struct {
	application.DepositStore
	card domain.Card
}

func (s scanStore) Scan(context.Context, string) (domain.Candidate, domain.Card, error) {
	return domain.Candidate{Account: s.card.Account, Balance: 20000, Status: "active"}, s.card, nil
}
func (s scanStore) Submit(_ context.Context, d domain.Submission) (domain.RecordedDeposit, error) {
	if !d.Teller || d.Card == nil {
		return domain.RecordedDeposit{}, domain.ErrForbidden
	}
	return domain.RecordedDeposit{}, s.card.Check(*d.Card, d.Lines[0].AccountID)
}

func TestBlockedScan(t *testing.T) {
	_, api := humatest.New(t)
	api.UseMiddleware(func(ctx huma.Context, next func(huma.Context)) {
		next(huma.WithContext(ctx, tenancy.WithSubject(ctx.Context(), "teller")))
	})
	card := domain.Card{ID: value.NewID(), Account: value.NewID(), Status: "blocked", Version: 2}
	store := scanStore{card: card}
	h := financehttp.NewSavings(nil)
	h.Cards = store
	h.LocalDemo = true // the unfiltered scan serves only the local demo
	h.Deposits = application.Deposits{Store: store}
	h.RegisterContracts(app.Contracts{Unit: api, Global: api, Allow: func(huma.Context, string) bool { return true }})
	scan := api.Post("/savings/cards/lookup", "Content-Type: application/json", strings.NewReader(`{"cardCode":"ABCDEFGHIJKLMNOPQRSTUVWXYZ"}`))
	var page financehttp.SavingsAccountList
	if strings.Contains(scan.Body.String(), "ABCDEFGHIJKLMNOPQRSTUVWXYZ") {
		t.Fatal("card code leaked")
	}
	if err := json.Unmarshal(scan.Body.Bytes(), &page); err != nil || scan.Code != http.StatusOK || len(page.Items) != 1 || page.Items[0].Balance != 20000 || page.Items[0].Card == nil || page.Items[0].Card.Status != "blocked" {
		t.Fatal(scan.Code, page, err)
	}
	post := api.Post("/savings/deposits/teller", "Idempotency-Key: attempt", "Content-Type: application/json", strings.NewReader(`{"cardId":"`+card.ID.String()+`","accountId":"`+card.Account.String()+`","amount":10000}`))
	var p app.ProblemDetails
	if err := json.Unmarshal(post.Body.Bytes(), &p); err != nil || post.Code != http.StatusConflict || !strings.HasSuffix(p.Type, "/card-blocked") || p.Title != "Kartu diblokir. Saldo tetap aman." {
		t.Fatal(post.Code, p, err)
	}
}

// TestScanOutsideDemoNeedsReads: without the class-scoped read pipeline, a card
// code must not reach the unfiltered scan outside local demo (BR-006).
func TestScanOutsideDemoNeedsReads(t *testing.T) {
	_, api := humatest.New(t)
	api.UseMiddleware(func(ctx huma.Context, next func(huma.Context)) {
		next(huma.WithContext(ctx, tenancy.WithSubject(ctx.Context(), "homeroom")))
	})
	card := domain.Card{ID: value.NewID(), Account: value.NewID(), Status: "active", Version: 1}
	store := scanStore{card: card}
	h := financehttp.NewSavings(nil)
	h.Cards = store
	h.Deposits = application.Deposits{Store: store}
	h.RegisterContracts(app.Contracts{Unit: api, Global: api, Allow: func(huma.Context, string) bool { return true }})
	if res := api.Post("/savings/cards/lookup", "Content-Type: application/json", strings.NewReader(`{"cardCode":"ABCDEFGHIJKLMNOPQRSTUVWXYZ"}`)); res.Code != http.StatusNotImplemented {
		t.Fatalf("scan without reads outside demo: %d %s", res.Code, res.Body)
	}
}
