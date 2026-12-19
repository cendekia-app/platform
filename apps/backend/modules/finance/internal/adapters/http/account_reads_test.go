package http

import (
	"context"
	"testing"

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
