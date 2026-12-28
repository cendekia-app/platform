package domain

import "github.com/cendekia-app/platform/apps/backend/kernel/value"

// RemittedPayment is one row on a verified provider report. Cost includes
// all documented deductions. The school never bills the cost to the pupil.
type RemittedPayment struct {
	Payment     value.ID
	Gross, Cost value.Rupiah
}

type WithheldRefund struct {
	Refund value.ID
	Amount value.Rupiah
}

type Remittance struct {
	ID       value.ID
	Payments []RemittedPayment
	Refunds  []WithheldRefund
	Net      value.Rupiah
}

type RemittanceTotals struct {
	Gross, Cost, Withheld value.Rupiah
}

// Totals caps the evidence before summing, even if the provider report is malformed.
func (r Remittance) Totals() (RemittanceTotals, string) {
	var totals RemittanceTotals
	if r.ID == (value.ID{}) || len(r.Payments) == 0 || len(r.Payments) > 500 || len(r.Refunds) > 500 {
		return totals, "payment"
	}
	seen := make(map[value.ID]bool)
	for _, p := range r.Payments {
		if p.Payment == (value.ID{}) || p.Gross < 1 || p.Gross > 100000000 || seen[p.Payment] {
			return totals, "payment"
		}
		seen[p.Payment] = true
		if p.Cost < 0 || p.Cost > p.Gross {
			return totals, "fee"
		}
		totals.Gross += p.Gross
		totals.Cost += p.Cost
	}
	return r.deductRefunds(totals)
}

func (r Remittance) deductRefunds(totals RemittanceTotals) (RemittanceTotals, string) {
	seen := make(map[value.ID]bool)
	for _, w := range r.Refunds {
		if w.Refund == (value.ID{}) || w.Amount < 1 || w.Amount > 100000000 || seen[w.Refund] {
			return totals, "refund"
		}
		seen[w.Refund] = true
		totals.Withheld += w.Amount
	}
	if r.Net < 1 || r.Net > 100000000 || r.Net != totals.Gross-totals.Cost-totals.Withheld {
		return totals, "net"
	}
	return totals, ""
}

// AcceptCost checks the approved education QRIS schedule at the payment date.
// There is no assumed rounding rule or tariff for a virtual account.
func (p RemittedPayment) AcceptCost(channel string, paid value.Date) bool {
	if p.Gross < 1 || p.Gross > 100000000 || p.Cost < 0 || p.Cost > p.Gross || paid.IsZero() {
		return false
	}
	if channel == "va" {
		return true
	}
	if channel != "qris" || paid.String() < "2026-10-01" {
		return false
	}
	if p.Gross <= 100000 {
		return p.Cost == 0
	}
	return p.Gross*60 == p.Cost*10000
}
