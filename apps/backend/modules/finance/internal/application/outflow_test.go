package application_test

import (
	"testing"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

func TestOutflowSequence(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		student, cash, payable := value.NewID(), value.NewID(), value.NewID()
		balances := map[value.ID]value.Rupiah{student: 0, cash: 0, payable: 0}
		for range rapid.IntRange(5, 100).Draw(t, "steps") {
			n := value.Rupiah(rapid.Int64Range(1, 100000000).Draw(t, "amount"))
			kind := rapid.SampledFrom([]string{"deposit", "deduction", "withdrawal", "purpose_payment"}).Draw(t, "kind")
			if kind == "deposit" {
				balances[student] += n
				balances[cash] += n
				continue
			}
			from, to := student, cash
			if kind == "purpose_payment" {
				from = payable
			} else if !rapid.Bool().Draw(t, "approved") {
				continue
			}
			if kind == "deduction" {
				to = payable
			}
			j, err := domain.Outflow(kind, value.NewID(), value.NewID(), from, to, value.Date{}, n)
			if err != nil || ledger.Validate(j) != nil {
				t.Fatal(j, err)
			}
			if balances[from] < n || to == cash && balances[cash] < n {
				continue
			}
			for _, p := range j.Postings {
				if p.Account == cash {
					balances[p.Account] += p.Amount
				} else {
					balances[p.Account] -= p.Amount
				}
				if balances[p.Account] < 0 {
					t.Fatal(balances)
				}
			}
			if balances[student]+balances[payable] != balances[cash] {
				t.Fatal(balances)
			}
		}
	})
}
