//go:build e2e

package live

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/cendekia-app/platform/apps/backend/adapters/collectiontest"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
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
		payment := value.NewID()
		binding, body, sig, err := gateway.Credit(in.Order, value.NewID(), payment, in.Amount, now, now)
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
		w.Header().Set("X-Live-Payment", payment.String())
		s.api.ServeHTTP(w, req)
	})
	mux.HandleFunc("POST /api/_live/settlement", settlementFixture(gateway, unit))
	mux.HandleFunc("POST /api/_live/reconcile", func(w http.ResponseWriter, r *http.Request) {
		pool, err := db.OpenPool(r.Context(), d.ReconcileURL, "finance", 2)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		defer pool.Close()
		// Only the job's clock advances, so staff can still import the original
		// day's statement in the same session.
		morning := value.Today(value.SystemClock{}).AddDays(1).MidnightUTC().Add(time.Hour)
		if err := finance.ReconcileFees(r.Context(), pool, value.FixedClock{T: morning}, slog.New(slog.DiscardHandler)); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	return mux
}

// Only the loopback merchant can supply a report. Staff submit a day through
// the real API and cannot choose the fees, the refund result or the bank.
func settlementFixture(gateway *collectiontest.Client, unit value.ID) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Request, Payment, First value.ID
			Cost, Amount            value.Rupiah
			Reference               string
		}
		m, ok := gateway.Merchant(unit)
		if !ok || json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&in) != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		id := value.NewID()
		batch := finance.Remittance{
			ID: value.NewID(), Net: in.Amount - 2*in.Cost,
			Payments: []finance.RemittedPayment{{Payment: in.Payment, Gross: in.Amount, Cost: in.Cost}, {Payment: in.First, Gross: in.Amount, Cost: in.Cost}},
			Refunds:  []finance.WithheldRefund{{Refund: id, Amount: in.Amount}},
		}
		err := gateway.Publish(finance.ProviderReport{
			Binding: m.ID, Bank: m.Bank, Day: value.Today(value.SystemClock{}), Currency: "IDR",
			Refunds: []finance.RefundResult{{Request: in.Request, Payment: in.Payment, Refund: id, Amount: in.Amount, Status: "completed"}},
			Batches: []finance.ProviderBatch{{Remittance: batch, Reference: in.Reference}},
		})
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
