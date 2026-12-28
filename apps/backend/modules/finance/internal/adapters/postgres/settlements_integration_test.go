//go:build integration

package postgres_test

import (
	"encoding/json"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

func providerEvidence(n a.ProviderCredit) a.ProviderReport {
	return a.ProviderReport{Binding: n.Merchant.ID, Bank: n.Merchant.Bank, Currency: "IDR", Day: value.DayOf(n.PaidAt),
		Batches: []a.ProviderBatch{{Remittance: domain.Remittance{ID: value.NewID(), Payments: []domain.RemittedPayment{{Payment: n.Payment, Gross: n.Amount, Cost: 4000}}, Net: n.Amount - 4000}, Reference: "TRIAL-1829"}}}
}
func (f *feeFixture) retryReport(t *testing.T, r a.ProviderReport, key string) a.GatewayReportResult {
	t.Helper()
	c := f.maker
	c.Key, c.Report = key, &r
	var res a.GatewayReportResult
	f.call(t, c, "retryGatewayReconciliation", value.ID{}, 0, a.GatewayReportRequest{Day: r.Day.String()}, &res, nil)
	return res
}
func (f *feeFixture) settlements(t *testing.T) []a.GatewaySettlement {
	t.Helper()
	c := f.checker
	c.Operation, c.Permission, c.Read, c.Input = "listGatewaySettlements", "finance.gateway_settlement.read", true, a.GatewayHistoryQuery{Limit: 50}
	raw, err := f.repo.ExecuteFee(f.ctx, c)
	var page a.GatewaySettlementPage
	if err != nil || json.Unmarshal(raw, &page) != nil {
		t.Fatal("history", err)
	}
	return page.Items
}
func (f *feeFixture) approveExcess(t *testing.T, id value.ID) a.CollectionRefund {
	t.Helper()
	var q a.CollectionRefund
	f.call(t, f.maker, "createCollectionRefund", value.ID{}, 0, a.CollectionRefundCreate{CaptureID: id, Reason: "excess", Amount: 20000}, &q, nil)
	f.call(t, f.checker, "decideCollectionRefund", q.ID, q.Version, a.FeeDecision{Decision: "approve", DecisionReason: "evidence_confirmed"}, &q, nil)
	return q
}
func TestNetBankMatch(t *testing.T) {
	for _, order := range []string{"bank", "provider"} {
		t.Run(order, func(t *testing.T) {
			f, n, id := excessFixture(t)
			q := f.approveExcess(t, id)
			r := providerEvidence(n)
			result := a.RefundResult{Request: q.ID, Payment: n.Payment, Refund: value.NewID(), Status: "completed", Amount: q.Amount}
			r.Refunds = []a.RefundResult{result}
			b := &r.Batches[0]
			b.Refunds = []domain.WithheldRefund{{Refund: result.Refund, Amount: q.Amount}}
			b.Net -= q.Amount
			bank := func() {
				f.call(t, f.maker, "importFeeStatement", value.ID{}, 0, statementInput(n.Merchant.Bank, "trial1829", b.Net), nil, nil)
			}
			if order == "bank" {
				bank()
			}
			first := f.retryReport(t, r, "sync")
			if first.Exceptions != 0 || first.Refunds != 1 || first.Settlements != 1 {
				t.Fatal(first)
			}
			if order == "provider" {
				if items := f.settlements(t); len(items) != 1 || items[0].Status != "waiting" {
					t.Fatal("missing credit")
				}
				bank()
			}
			if f.retryReport(t, r, "sync") != first || f.retryReport(t, r, "refresh") != first {
				t.Fatal("replay")
			}
			history := f.settlements(t)
			lines := f.queue(t, "claimed")
			if len(history) != 1 || history[0].Status != "matched" || history[0].LineID == nil || len(lines) != 1 || *history[0].LineID != lines[0].ID {
				t.Fatal("bank line not matched")
			}
			for kind, want := range map[string]int64{"fee_clearing": 0, "fee_gateway_suspense": 0, "fee_refund_payable": 0, "fee_gateway_expense": 4000, "fee_bank": 146003} {
				var got int64
				if err := f.owner.QueryRow(f.ctx, "SELECT balance FROM finance.ledger_account WHERE kind=$1", kind).Scan(&got); err != nil || got != want {
					t.Fatal(kind, got, err)
				}
			}
			f.call(t, f.maker, "createCollectionRefund", value.ID{}, 0, a.CollectionRefundCreate{CaptureID: id, Reason: "excess", Amount: 1}, nil, a.FeeError("refund-unavailable"))
			r.Batches[0].ID = value.NewID()
			r.Batches[0].Reference = "OTHER-2539"
			if f.retryReport(t, r, "duplicate").Exceptions == 0 {
				t.Fatal("settled twice")
			}
		})
	}
}
func TestProviderRefundEvidence(t *testing.T) {
	f, n, id := excessFixture(t)
	q := f.approveExcess(t, id)
	r := providerEvidence(n)
	r.Batches = nil
	x := a.RefundResult{Request: q.ID, Payment: n.Payment, Refund: value.NewID(), Amount: q.Amount, Status: "failed"}
	for _, field := range []string{"amount", "payment", "status", "request"} {
		y := x
		y.Refund = value.NewID()
		switch field {
		case "amount":
			y.Amount++
		case "payment":
			y.Payment = value.NewID()
		case "status":
			y.Status = "pending"
		case "request":
			y.Request = value.NewID()
		}
		r.Refunds = []a.RefundResult{y}
		if f.retryReport(t, r, "").Exceptions != 1 {
			t.Fatal(field)
		}
		f.call(t, f.maker, "createCollectionRefund", value.ID{}, 0, a.CollectionRefundCreate{CaptureID: id, Reason: "excess", Amount: 1}, nil, a.FeeError("refund-unavailable"))
	}
	r.Refunds = []a.RefundResult{x}
	if f.retryReport(t, r, "").Exceptions != 0 {
		t.Fatal("failed confirmation")
	}
	f.approveExcess(t, id)
	x.Status = "completed"
	r.Refunds = []a.RefundResult{x}
	if f.retryReport(t, r, "").Exceptions != 1 {
		t.Fatal("contradictory confirmation")
	}
}
func TestUnverifiedBatch(t *testing.T) {
	f, n, _ := excessFixture(t)
	for _, reason := range []string{"payment", "gross", "refund", "net", "fee", "bank"} {
		r := providerEvidence(n)
		b := &r.Batches[0]
		switch reason {
		case "payment":
			b.Payments[0].Payment = value.NewID()
		case "gross":
			b.Payments[0].Gross++
			b.Net++
		case "refund":
			b.Refunds = []domain.WithheldRefund{{Refund: value.NewID(), Amount: 1}}
			b.Net--
		case "net":
			b.Net++
		case "fee":
			b.Payments[0].Cost = -1
		case "bank":
			f.call(t, f.maker, "importFeeStatement", value.ID{}, 0, statementInput(n.Merchant.Bank, b.Reference, b.Net-1), nil, nil)
		}
		if f.retryReport(t, r, "").Exceptions != 1 {
			t.Fatal(reason)
		}
	}
	if len(f.queue(t, "claimed")) != 0 {
		t.Fatal("wrong amount claimed")
	}
	for _, item := range f.settlements(t) {
		if item.Status == "matched" {
			t.Fatal("unproved settlement")
		}
	}
}

func TestContradictoryReport(t *testing.T) {
	f, n, id := excessFixture(t)
	q := f.approveExcess(t, id)
	r := providerEvidence(n)
	x := a.RefundResult{Request: q.ID, Payment: n.Payment, Amount: q.Amount, Refund: value.NewID(), Status: "completed"}
	y := x
	y.Status = "failed"
	r.Refunds = []a.RefundResult{x, y}
	f.call(t, f.maker, "importFeeStatement", value.ID{}, 0, statementInput(n.Merchant.Bank, r.Batches[0].Reference, r.Batches[0].Net), nil, nil)
	other := r.Batches[0]
	other.ID = value.NewID()
	other.Reference = "ANOTHER"
	r.Batches = append(r.Batches, other)
	f.retryReport(t, r, "")
	if len(f.queue(t, "claimed")) != 0 {
		t.Error("contradictory provider report posted")
	}
	var confirmed int
	if err := f.owner.QueryRow(f.ctx, "SELECT count(*) FROM finance.gateway_refund").Scan(&confirmed); err != nil || confirmed != 0 {
		t.Fatal("ambiguous refund booked", err)
	}
}

func TestConcurrentProviderSettlement(t *testing.T) {
	f, n, id := excessFixture(t)
	q := f.approveExcess(t, id)
	r := providerEvidence(n)
	x := a.RefundResult{Request: q.ID, Payment: n.Payment, Refund: value.NewID(), Amount: q.Amount, Status: "completed"}
	r.Refunds = []a.RefundResult{x}
	b := &r.Batches[0]
	b.Refunds = []domain.WithheldRefund{{Refund: x.Refund, Amount: x.Amount}}
	b.Net -= q.Amount
	f.call(t, f.maker, "importFeeStatement", value.ID{}, 0, statementInput(n.Merchant.Bank, b.Reference, b.Net), nil, nil)
	start := make(chan struct{})
	done := make(chan error, 2)
	for range 2 {
		go func() {
			c := f.maker
			c.Operation, c.Permission = "retryGatewayReconciliation", "finance.gateway_reconciliation.retry"
			c.Key, c.Input, c.Report = value.NewID().String(), a.GatewayReportRequest{Day: r.Day.String()}, &r
			<-start
			_, err := f.repo.ExecuteFee(f.ctx, c)
			done <- err
		}()
	}
	close(start)
	for range 2 {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	if got := f.settlements(t); len(got) != 1 || got[0].Status != "matched" || len(f.queue(t, "claimed")) != 1 {
		t.Fatal("concurrent delivery must claim one credit")
	}
	for kind, want := range map[string]int64{"fee_clearing": 0, "fee_refund_payable": 0, "fee_gateway_suspense": 0, "fee_bank": int64(b.Net), "fee_gateway_expense": 4000} {
		var got int64
		if err := f.owner.QueryRow(f.ctx, "SELECT balance FROM finance.ledger_account WHERE kind=$1", kind).Scan(&got); err != nil || got != want {
			t.Fatalf("%s balance %d want %d: %v", kind, got, want, err)
		}
	}
}
