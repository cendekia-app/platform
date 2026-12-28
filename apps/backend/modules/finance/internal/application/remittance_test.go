package application_test

import (
	"testing"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestEducationCost(t *testing.T) {
	today, _ := value.ParseDate("2026-10-01")
	for _, test := range []struct {
		channel     string
		gross, cost value.Rupiah
		want        bool
	}{
		{"qris", 100000, 0, true}, {"qris", 100000, 600, false}, {"qris", 100001, 600, false}, {"qris", 150000, 900, true}, {"qris", 150000, 901, false}, {"va", 150000, 4000, true}, {"va", 150000, -1, false}, {"other", 100000, 0, false}} {
		p := domain.RemittedPayment{Gross: test.gross, Cost: test.cost}
		if p.AcceptCost(test.channel, today) != test.want || p.AcceptCost("qris", today.AddDays(-1)) {
			t.Fatal(test)
		}
	}
}
func TestRemittanceBalance(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		gross := rapid.Int64Range(2, 100000000).Draw(t, "gross")
		cost := rapid.Int64Range(0, gross-2).Draw(t, "charge")
		refund := rapid.Int64Range(1, gross-cost-1).Draw(t, "refund")
		r := domain.Remittance{ID: value.NewID(), Payments: []domain.RemittedPayment{{Payment: value.NewID(), Gross: value.Rupiah(gross), Cost: value.Rupiah(cost)}}, Refunds: []domain.WithheldRefund{{Refund: value.NewID(), Amount: value.Rupiah(refund)}}, Net: value.Rupiah(gross - cost - refund)}
		out, issue := r.Totals()
		if issue != "" || out.Cost+out.Withheld+r.Net != out.Gross {
			t.Fatal(issue)
		}
		r.Net++
		if _, issue = r.Totals(); issue != "net" {
			t.Fatal("accepted an unbalanced credit")
		}
		r.Refunds = append(r.Refunds, r.Refunds[0])
		if _, issue = r.Totals(); issue != "refund" {
			t.Fatal("reused refund")
		}
		r.Payments = append(r.Payments, r.Payments[0])
		if _, issue = r.Totals(); issue != "payment" {
			t.Fatal("reused payment")
		}
	})
}

func TestReconciliationNeedsEvidence(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		gross := value.Rupiah(rapid.Int64Range(0, 9007199254740991).Draw(t, "gross"))
		cost := value.Rupiah(rapid.Int64Range(0, int64(gross)).Draw(t, "cost"))
		returns := value.Rupiah(rapid.Int64Range(0, int64(gross-cost)).Draw(t, "returned"))
		net := gross - cost - returns
		for _, step := range []struct {
			full  bool
			count int32
			bank  value.Rupiah
			want  string
		}{{true, 0, net, "matched"}, {false, 0, net, "incomplete"}, {true, 2, net, "review"}, {true, 0, net + 1, "review"}, {true, 0, net - 1, "review"}} {
			if got := domain.GatewayStatus(step.full, step.count, gross, cost, returns, step.bank); got != step.want {
				t.Fatalf("check %v, got %s", step, got)
			}
		}
	})
}
