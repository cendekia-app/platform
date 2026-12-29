package http_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	financehttp "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

func TestPassbookRange(t *testing.T) {
	h := financehttp.NewSavings(nil)
	h.Documents = &application.Documents{}
	api := documentAPI(t, h)
	r := api.Get("/savings/accounts/"+value.NewID().String()+"/passbook?from=2027-01-01&to=2028-01-02", "Accept: application/pdf")
	if r.Code != 422 || !strings.Contains(r.Body.String(), "/range-too-long") {
		t.Fatal(r.Code, r.Body)
	}
}

type fullPassbook struct {
	application.ReadStore
	org.Service
}

func (fullPassbook) FindAccounts(_ context.Context, q application.AccountFilter) ([]application.AccountView, error) {
	return []application.AccountView{{Account: domain.Account{ID: q.ID, StudentID: value.NewID()}}}, nil
}
func (fullPassbook) Letterhead(context.Context, value.ID) (org.Letterhead, error) {
	return org.Letterhead{}, nil
}
func (fullPassbook) Statement(context.Context, value.ID, value.Date, value.Date) (value.Rupiah, []ledger.Movement, error) {
	return 0, nil, domain.ErrPassbookRows
}

type unrestricted struct{ cardPolicy }

func (unrestricted) Filter(context.Context, string, value.Date) (access.Filter, error) {
	return access.Filter{All: true}, nil
}

type passbookRoster struct{ roster.Service }

func (passbookRoster) ClassGroupsOf(context.Context, []value.ID, value.Date) (map[value.ID]value.ID, error) {
	return nil, nil
}

func TestPassbookRowLimit(t *testing.T) {
	h := financehttp.NewSavings(nil)
	store := fullPassbook{}
	h.Documents = &application.Documents{Statements: store, Org: store, Reads: &application.AccountReads{Store: store, Clock: value.SystemClock{}, Access: &unrestricted{}, Audit: &readLog{}, People: namesOnly{}, Roster: passbookRoster{}}}
	r := documentAPI(t, h).Get("/savings/accounts/"+value.NewID().String()+"/passbook?from=2027-01-01&to=2027-12-31", "Accept: application/pdf")
	var problem app.ProblemDetails
	if err := json.Unmarshal(r.Body.Bytes(), &problem); err != nil {
		t.Fatal(err)
	}
	if r.Code != 422 || problem.Status != 422 || problem.Type != "https://cendekia.app/problems/range-too-long" || problem.Title != "Lebih dari 1.000 transaksi. Pilih rentang tanggal yang lebih pendek." {
		t.Fatal(r.Code, r.Body)
	}
}
