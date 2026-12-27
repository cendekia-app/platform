package application

import (
	"testing"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestFeeAllocationBalance(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		id := value.NewID()
		student := value.NewID()
		gross := value.Rupiah(rapid.Int64Range(1, 100000000).Draw(t, "gross"))
		paid := value.Rupiah(rapid.Int64Range(0, int64(gross)).Draw(t, "paid"))
		amount := value.Rupiah(rapid.Int64Range(1, 100000000).Draw(t, "amount"))
		line := FeeAllocation{id, amount}
		rows := map[value.ID]FeeInvoice{id: {ID: id, StudentID: student, Balance: gross - paid}}
		pupil := FeePaymentSessionPupil{student, amount, []FeeAllocation{line}}
		e := ValidateFeeAllocations(amount, []FeePaymentSessionPupil{pupil}, rows)
		if (e == nil) != (paid+amount <= gross) {
			t.Fatal("allocation bounds")
		}
		if e == nil && gross-paid-amount+amount+paid != gross {
			t.Fatal("balance")
		}
		pupil.Allocations = append(pupil.Allocations, line)
		pupil.Amount *= 2
		if ValidateFeeAllocations(pupil.Amount, []FeePaymentSessionPupil{pupil}, rows) == nil {
			t.Fatal("duplicate")
		}
	})
	if RupiahWords(150003) != "seratus lima puluh ribu tiga rupiah" {
		t.Fatal(RupiahWords(150003))
	}
}
