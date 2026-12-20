package http_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	nethttp "net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	financehttp "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

type fakeSavingsRepo struct {
	accounts map[value.ID]domain.Account
	batches  map[string]value.ID
}

func (f *fakeSavingsRepo) Account(_ context.Context, id value.ID) (domain.Account, error) {
	acc, ok := f.accounts[id]
	if !ok {
		return domain.Account{}, domain.ErrAccountNotFound
	}
	return acc, nil
}

func (f *fakeSavingsRepo) EnsureAccounts(_ context.Context, accounts []domain.Account) (int, error) {
	created := 0
	for _, a := range accounts {
		if _, ok := f.accounts[a.ID]; !ok {
			f.accounts[a.ID] = a
			created++
		}
	}
	return created, nil
}

func (f *fakeSavingsRepo) RecordDeposit(_ context.Context, d domain.CollectiveDeposit) (value.ID, bool, error) {
	if id, ok := f.batches[d.Key]; ok {
		return id, true, nil
	}
	for _, l := range d.Lines {
		acc, ok := f.accounts[l.AccountID]
		if !ok {
			return value.ID{}, false, domain.ErrAccountNotFound
		}
		acc.Balance += l.Amount
		f.accounts[l.AccountID] = acc
	}
	batchID := value.NewID()
	f.batches[d.Key] = batchID
	return batchID, false, nil
}

type staticResolver struct{ unit value.ID }
type financeGuard struct{ err error }

func (g *financeGuard) Check(_ context.Context, key string, write bool) error {
	if key != "finance" {
		return app.ErrModuleNotActive
	}
	if !write && errors.Is(g.err, app.ErrModuleReadOnly) {
		return nil
	}
	return g.err
}

func (r staticResolver) Resolve(_ context.Context, subject string, id value.ID) (tenancy.Scope, error) {
	if id != r.unit {
		return tenancy.Scope{}, tenancy.ErrForbidden
	}
	return tenancy.Scope{Subject: subject, Unit: id, Write: true}, nil
}

func TestExistingSavingsHandlersStayCompatible(t *testing.T) {
	t.Parallel()
	unitID := value.NewID()
	accID := value.NewID()
	studentID := value.NewID()
	repo := &fakeSavingsRepo{
		accounts: map[value.ID]domain.Account{accID: {ID: accID, StudentID: studentID, Balance: 25000}},
		batches:  make(map[string]value.ID),
	}
	savings := financehttp.NewSavings(application.NewSavings(repo))
	savings.LocalDemo = true
	guard := &financeGuard{}
	h, err := app.NewHandler(app.HandlerIn{
		Guard: guard, Manifests: []app.Manifest{{Name: "finance", Kind: app.Daily}},
		Log:      slog.New(slog.DiscardHandler),
		Resolver: staticResolver{unit: unitID},
		Config:   config.Config{Env: config.Local, ReqTimeout: 5 * time.Second},
		Routes: []app.Routes{{
			Module: "finance",
			Title:  "Cendekia Finance API",
			Tags:   []*huma.Tag{{Name: "savings"}},
			Tenant: true,
			Register: func(api huma.API) {
				savings.Register(api)
			},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}

	call := func(method, path, body, key string) *httptest.ResponseRecorder {
		ctx := tenancy.WithSubject(t.Context(), "teacher")
		req := httptest.NewRequestWithContext(ctx, method, "/api/v1/finance"+path, bytes.NewBufferString(body))
		req.Header.Set(tenancy.Header, unitID.String())
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		if key != "" {
			req.Header.Set("Idempotency-Key", key)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return w
	}

	savings.LocalDemo = false
	if got := call(nethttp.MethodGet, "/savings/accounts/"+accID.String(), "", ""); got.Code != nethttp.StatusNotImplemented {
		t.Fatalf("unwired account detail returned %d, want 501", got.Code)
	}
	savings.LocalDemo = true
	getRes := call(nethttp.MethodGet, "/savings/accounts/"+accID.String(), "", "")
	if getRes.Code != nethttp.StatusOK {
		t.Fatalf("getSavingsAccount status = %d: %s", getRes.Code, getRes.Body.String())
	}
	var got map[string]any
	if err := json.Unmarshal(getRes.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["id"] != accID.String() || got["studentId"] != studentID.String() || got["balance"] != float64(25000) || len(got) != 3 {
		t.Fatalf("unexpected getSavingsAccount payload: %v", got)
	}

	selected := call(nethttp.MethodPost, "/savings/deposits/collective", `{"classGroupId":"`+value.NewID().String()+`","lines":[{"accountId":"`+accID.String()+`","amount":15000}]}`, "selected-class")
	if selected.Code != nethttp.StatusNotImplemented || len(repo.batches) != 0 {
		t.Fatalf("unverified class returned %d and recorded %d batches", selected.Code, len(repo.batches))
	}

	for _, tc := range []struct {
		err  error
		code string
	}{{app.ErrModuleNotActive, "module-not-active"}, {app.ErrModuleReadOnly, "module-read-only"}} {
		guard.err = tc.err
		denied := call(nethttp.MethodPost, "/savings/deposits/collective", `{"note":"Setoran Senin","lines":[{"accountId":"`+accID.String()+`","amount":15000}]}`, "key-1")
		if denied.Code != 403 || !strings.Contains(denied.Body.String(), "https://cendekia.app/problems/"+tc.code) || len(repo.batches) != 0 {
			t.Fatalf("denied deposit: %d %s", denied.Code, denied.Body.String())
		}
	}
	if res := call("GET", "/savings/accounts/"+accID.String(), "", ""); res.Code != 200 {
		t.Fatal(res.Code)
	}
	guard.err = nil
	depRes := call(nethttp.MethodPost, "/savings/deposits/collective", `{"note":"Setoran Senin","lines":[{"accountId":"`+accID.String()+`","amount":15000}]}`, "key-1")
	if depRes.Code != nethttp.StatusCreated {
		t.Fatalf("createCollectiveDeposit status = %d: %s", depRes.Code, depRes.Body.String())
	}
	var dep map[string]any
	if err := json.Unmarshal(depRes.Body.Bytes(), &dep); err != nil {
		t.Fatal(err)
	}
	if dep["total"] != float64(15000) || dep["count"] != float64(1) {
		t.Fatalf("unexpected createCollectiveDeposit payload: %v", dep)
	}

	retry := call(nethttp.MethodPost, "/savings/deposits/collective", `{"note":"Setoran Senin","lines":[{"accountId":"`+accID.String()+`","amount":15000}]}`, "key-1")
	if retry.Code != depRes.Code || retry.Header().Get("Idempotent-Replayed") != "true" || retry.Body.String() != depRes.Body.String() {
		t.Fatal("retry must return the original deposit and mark it as replayed")
	}

	afterRes := call(nethttp.MethodGet, "/savings/accounts/"+accID.String(), "", "")
	if afterRes.Code != nethttp.StatusOK {
		t.Fatalf("getSavingsAccount after deposit status = %d: %s", afterRes.Code, afterRes.Body.String())
	}
	if err := json.Unmarshal(afterRes.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["balance"] != float64(40000) {
		t.Fatalf("balance after deposit = %v, want 40000", got["balance"])
	}
}

func (staticResolver) ResolveFoundation(context.Context, string, value.ID) (tenancy.Scope, error) {
	return tenancy.Scope{}, tenancy.ErrForbidden
}
