package domain

import (
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func (p *Purchase) Award(o PurchaseOrder) error {
	if p.State != "approved" {
		return ErrState
	}
	if blank(o.Reference) || blank(o.Reason) || o.SIPLah != "" && blank(o.SIPLah) || o.ARKAS != "" && blank(o.ARKAS) {
		return ErrInvalid
	}
	if len(o.Quotes) == 0 || p.NeedsComparison && len(o.Quotes) < 2 {
		return ErrQuotes
	}
	if err := o.validateQuotes(); err != nil {
		return err
	}
	if o.Quotes[0].Amount > p.Total {
		return ErrTotal
	}
	p.Order = &o
	p.State = "ordered"
	return nil
}

func (o PurchaseOrder) validateQuotes() error {
	seen := map[string]bool{}
	for _, q := range o.Quotes {
		supplier := strings.ToLower(strings.Join(strings.Fields(q.Supplier), " "))
		if supplier == "" || seen[supplier] || q.Amount <= 0 || q.Amount > MaxTotal {
			return ErrQuotes
		}
		seen[supplier] = true
	}
	return nil
}

func (p Purchase) Accepted(line int32) int32 {
	var n int32
	for _, r := range p.Deliveries {
		if r.Line == line {
			n += r.Accepted
		}
	}
	return n
}

func (p *Purchase) Receive(d PurchaseDelivery) error {
	if p.State != "ordered" {
		return ErrState
	}
	if err := p.validateReceipt(d); err != nil {
		return err
	}
	p.Deliveries = append(p.Deliveries, d)
	for i, line := range p.Request.Lines {
		if p.Accepted(int32(i+1)) < line.Quantity {
			return nil
		}
	}
	p.State = "received"
	return nil
}

func (p Purchase) validateReceipt(d PurchaseDelivery) error {
	if d.Line <= 0 || int(d.Line) > len(p.Request.Lines) || d.Accepted < 0 || d.Damaged < 0 || d.Missing < 0 || blank(d.Reference) || len(p.Deliveries) >= 10000 {
		return ErrDelivery
	}
	n := int64(d.Accepted) + int64(d.Damaged) + int64(d.Missing)
	if n == 0 || n > int64(p.Request.Lines[d.Line-1].Quantity-p.Accepted(d.Line)) {
		return ErrDelivery
	}
	for _, old := range p.Deliveries {
		if old.Line == d.Line && strings.EqualFold(strings.TrimSpace(old.Reference), strings.TrimSpace(d.Reference)) {
			return ErrEvidence
		}
	}
	return nil
}

func (p *Purchase) Bill(invoice PurchaseInvoice) error {
	if p.State != "received" {
		return ErrState
	}
	if blank(invoice.Reference) || invoice.Amount != p.Order.Quotes[0].Amount {
		return ErrTotal
	}
	p.Invoice = &invoice
	p.State = "invoiced"
	return nil
}

func (p *Purchase) Pay(payment PurchasePayment, today value.Date) error {
	if p.State != "invoiced" {
		return ErrState
	}
	if blank(payment.Reference) || payment.PaidOn.Before(p.SubmittedOn) || payment.PaidOn.After(today) {
		return ErrInvalid
	}
	p.Payment = &payment
	p.State = "paid"
	return nil
}

// ReceiptClaim is the new unit-wide reservation to insert with this payment.
// A reviewed date correction keeps the original reservation on the reversed row.
func (p Purchase) ReceiptClaim() string {
	if p.Payment == nil {
		return ""
	}
	key := p.Payment.receiptKey()
	if len(p.Corrections) == 0 {
		return key
	}
	last := p.Corrections[len(p.Corrections)-1]
	if last.Decision == nil || !last.Decision.Approve || last.Payment.receiptKey() != key {
		return key
	}
	for _, prior := range p.Corrections {
		if prior.Payment.PaidOn == p.Payment.PaidOn && prior.Payment.receiptKey() == key {
			return key
		}
	}
	return ""
}

func (p PurchasePayment) receiptKey() string {
	return strings.ToUpper(strings.TrimSpace(p.Reference))
}

func (p *Purchase) Correct(by Actor, c PurchaseCorrection) error {
	if p.State != "paid" || len(p.Corrections) >= 10000 {
		return ErrState
	}
	if blank(c.Reason) {
		return ErrInvalid
	}
	p.Corrections = append(p.Corrections, PurchaseReview{Payment: *p.Payment, Reason: c.Reason, MakerID: by.Staff})
	p.Corrector = by
	p.State = "correcting"
	return nil
}

func (p *Purchase) Review(by Actor, d PurchaseDecision) error {
	if p.State != "correcting" {
		return ErrState
	}
	if by.same(p.Corrector) || by.same(p.Maker) {
		return ErrOwn
	}
	if !d.Approve && blank(d.Reason) {
		return ErrInvalid
	}
	p.Corrections[len(p.Corrections)-1].Decision = &d
	p.State = "paid"
	if d.Approve {
		p.Payment = nil
		p.State = "invoiced"
	}
	return nil
}
