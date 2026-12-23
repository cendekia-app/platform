package application

import (
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

const FeeAllocationInvalid FeeError = "allocation-invalid"

func ValidateFeeAllocations(total value.Rupiah, pupils []FeePaymentSessionPupil, rows map[value.ID]FeeInvoice) error {
	if total < 1 || total > 100000000 || len(pupils) == 0 || len(pupils) > 6 {
		return FeeAllocationInvalid
	}
	seen := map[value.ID]bool{}
	students := map[value.ID]bool{}
	for _, p := range pupils {
		if !p.validShare(total) || students[p.StudentID] {
			return FeeAllocationInvalid
		}
		students[p.StudentID] = true
		total -= p.Amount
		if e := p.checkInvoices(rows, seen); e != nil {
			return e
		}
	}
	if total != 0 || len(seen) > 24 {
		return FeeAllocationInvalid
	}
	return nil
}
func (p FeePaymentSessionPupil) validShare(total value.Rupiah) bool {
	return !(p.StudentID == (value.ID{}) || p.Amount <= 0 || p.Amount > total || len(p.Allocations) < 1 || len(p.Allocations) > 12)
}
func (p FeePaymentSessionPupil) checkInvoices(rows map[value.ID]FeeInvoice, seen map[value.ID]bool) error {
	left := p.Amount
	for _, line := range p.Allocations {
		i, ok := rows[line.FeeInvoiceID]
		if !ok || seen[line.FeeInvoiceID] || line.Amount < 1 || line.Amount > left || line.Amount > i.Balance || i.StudentID != p.StudentID {
			return FeeAllocationInvalid
		}
		seen[line.FeeInvoiceID] = true
		left -= line.Amount
	}
	if left != 0 {
		return FeeAllocationInvalid
	}
	return nil
}
func RupiahWords(amount value.Rupiah) string {
	if amount < 1 || amount > 100000000 {
		return ""
	}
	return strings.Join(strings.Fields(inWords(amount)), " ") + " rupiah"
}
func inWords(n value.Rupiah) string {
	if n < 12 {
		return [...]string{"", "satu", "dua", "tiga", "empat", "lima", "enam", "tujuh", "delapan", "sembilan", "sepuluh", "sebelas"}[n]
	}
	if n < 20 {
		return inWords(n-10) + " belas"
	}
	for _, scale := range []struct {
		n     value.Rupiah
		label string
	}{{1000000, "juta"}, {1000, "ribu"}, {100, "ratus"}, {10, "puluh"}} {
		if n < scale.n {
			continue
		}
		prefix := inWords(n/scale.n) + " " + scale.label
		if n/scale.n == 1 && (scale.n == 100 || scale.n == 1000) {
			prefix = "se" + scale.label
		}
		return prefix + " " + inWords(n%scale.n)
	}
	return ""
}
