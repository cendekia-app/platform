//go:build e2e

package live

import (
	"bytes"
	"encoding/json"
	"net/http"

	"github.com/cendekia-app/platform/apps/backend/adapters/collectiontest"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

// This provider exists only in the loopback browser stack. The fixture sends
// signed bytes through the same HTTP middleware as an external delivery.
func collectionFixture(s seeder, d *testpg.Database, school school, gateway *collectiontest.Client) http.Handler {
	s.t.Helper()
	unit := school.units[0]
	ledger := s.create(school.accounts["principal"], unit, "/finance/savings/bank-accounts", `{"label":"Pembayaran daring","bankName":"Bank Uji","accountNumberLast4":"9371"}`)
	var bank value.ID
	if err := d.Owner.QueryRow(s.t.Context(), "SELECT id FROM finance.bank_account WHERE unit_id=$1 AND ledger_account_id=$2", unit, ledger).Scan(&bank); err != nil {
		s.t.Fatal(err)
	}
	gateway.Register(unit, school.foundation, bank)
	mux := http.NewServeMux()
	mux.Handle("/", s.api)
	mux.HandleFunc("POST /api/_live/credit", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Order  value.ID
			Amount value.Rupiah
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&in) != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		now := value.SystemClock{}.Now()
		binding, body, sig, err := gateway.Credit(in.Order, value.NewID(), value.NewID(), in.Amount, now, now)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, "/api/v1/finance/gateway-webhooks/"+binding.String(), bytes.NewReader(body))
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Webhook-Signature", sig)
		s.api.ServeHTTP(w, req)
	})
	return mux
}
