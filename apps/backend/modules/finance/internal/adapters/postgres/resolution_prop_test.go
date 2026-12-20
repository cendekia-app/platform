package postgres

import (
	"testing"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

func TestResolutionJournal(t *testing.T) {
	x := cashTx{actor: domain.CashActor{Staff: value.NewID()}}
	cash, safe, account := value.NewID(), value.NewID(), value.NewID()
	rapid.Check(t, func(t *rapid.T) {
		a := value.Rupiah(rapid.Int64Range(1, 1_000_000_000_000).Draw(t, "amount"))
		b := value.Rupiah(rapid.Int64Range(1, 1_000_000_000_000).Draw(t, "counted"))
		for _, pair := range [][2]value.Rupiah{{0, a}, {a, 0}, {a, b}} {
			expected, counted := pair[0], pair[1]
			if expected == counted {
				continue
			}
			h := domain.Handover{ID: value.NewID(), Cash: cash, Expected: expected, Counts: []domain.CashCount{{Amount: counted}}}
			j := x.resolutionJournal(h, safe, account)
			if err := ledger.Validate(j); err != nil {
				t.Fatal(err)
			}
			amounts := map[value.ID]value.Rupiah{}
			for _, p := range j.Postings {
				amounts[p.Account] = p.Amount
			}
			if amounts[cash] != -expected || amounts[safe] != counted || amounts[account] != expected-counted {
				t.Fatalf("wrong resolution: %+v", j)
			}
		}
	})
}
