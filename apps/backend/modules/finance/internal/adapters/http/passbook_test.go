package http_test

import (
	"strings"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	financehttp "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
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
