package http

import (
	"context"
	"testing"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

type recorder struct{ people.Service }

func (recorder) Staff(context.Context, value.ID, value.Date) (people.StaffInfo, error) {
	return people.StaffInfo{FullName: "Petugas A"}, nil
}

func TestSavingsMovementDetails(t *testing.T) {
	t.Parallel()
	h := &Savings{reads: &application.AccountReads{People: recorder{}, Details: func(context.Context, ledger.Movement) (value.ID, string, string, error) {
		return value.NewID(), "TAB-1", "teller", nil
	}}}
	m := ledger.Movement{PostingID: value.NewID(), JournalID: value.NewID(), Source: ledger.SourceReversal, Change: -5000, BalanceAfter: 10000}
	got, err := h.movement(t.Context(), m)
	if err != nil || got.Kind != "correction_reversal" || got.Amount != -5000 || got.BalanceAfter != 10000 || got.Channel == nil || *got.Channel != "teller" || got.ReceiptNumber == nil || *got.ReceiptNumber != "TAB-1" || got.RecordedByName == nil || *got.RecordedByName != "Petugas A" {
		t.Fatalf("incomplete movement: %v", err)
	}
}

func TestMovementBalancePreserved(t *testing.T) {
	t.Parallel()
	h := &Savings{reads: &application.AccountReads{}}
	rapid.Check(t, func(t *rapid.T) {
		var sum value.Rupiah
		for _, amount := range rapid.SliceOfN(rapid.Int64Range(1, 100_000_000), 1, 30).Draw(t, "deposits") {
			for _, source := range []ledger.Source{ledger.SourceTellerDeposit, ledger.SourceReversal} {
				delta := value.Rupiah(amount)
				if source == ledger.SourceReversal {
					delta = -delta
				}
				row, err := h.movement(t.Context(), ledger.Movement{Source: source, Change: delta, BalanceAfter: sum + delta})
				if err != nil || value.Rupiah(row.Amount) != delta || value.Rupiah(row.BalanceAfter) != sum+delta {
					t.Fatalf("movement %v: %v", source, err)
				}
				sum += value.Rupiah(row.Amount)
			}
			if sum != 0 {
				t.Fatalf("reversal left %d", sum)
			}
		}
	})
}

func TestUnknownMovement(t *testing.T) {
	t.Parallel()
	h := &Savings{reads: &application.AccountReads{}}
	got, err := h.movement(t.Context(), ledger.Movement{Source: "future", Change: 100, BalanceAfter: 500})
	if err != nil || got.Kind != "other" || got.Amount != 100 || got.BalanceAfter != 500 {
		t.Fatalf("fallback movement %q: %v", got.Kind, err)
	}
}
