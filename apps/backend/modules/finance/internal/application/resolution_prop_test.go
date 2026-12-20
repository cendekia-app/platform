package application_test

import (
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

func TestResolveConservesCash(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		expected := value.Rupiah(rapid.Int64Range(0, 1_000_000_000_000).Draw(t, "expected"))
		counted := value.Rupiah(rapid.Int64Range(0, 1_000_000_000_000).Draw(t, "counted"))
		if counted == expected {
			return
		}
		h := domain.Handover{State: "disputed", Expected: expected, Counts: []domain.CashCount{{Amount: counted}}}
		if err := h.Apply(domain.CashActor{}, domain.HandoverCommand{Action: "resolve"}, 0, time.Time{}); err != nil {
			t.Fatal(err)
		}
		d := h.Difference()
		if counted+d != expected || h.Closed == nil || (d > 0) != (h.State == "closed_short") || (d < 0) != (h.State == "closed_over") {
			t.Fatal("unbalanced resolution")
		}
		if d > 0 {
			amount := value.Rupiah(rapid.Int64Range(1, int64(d)).Draw(t, "paid"))
			diff := domain.CashDifference{Kind: "shortage", Outstanding: d, Version: 1}
			if err := diff.Settle(amount, 1); err != nil || counted+amount+diff.Outstanding != expected {
				t.Fatal("unbalanced settlement")
			}
		}
	})
}
