package domain

import (
	"errors"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var (
	ErrOff         = errors.New("operations-off")
	ErrState       = errors.New("operations-state")
	ErrForbidden   = errors.New("procurement-forbidden")
	ErrStaff       = errors.New("operations-staff")
	ErrOwn         = errors.New("own-request")
	ErrPolicy      = errors.New("purchase-policy")
	ErrTotal       = errors.New("purchase-total")
	ErrQuotes      = errors.New("purchase-quotes")
	ErrDelivery    = errors.New("purchase-delivery")
	ErrEvidence    = errors.New("evidence-used")
	ErrCode        = errors.New("goods-code")
	ErrQuantity    = errors.New("goods-quantity")
	ErrEmployee    = errors.New("goods-staff")
	ErrSource      = errors.New("goods-source")
	ErrInvalid     = errors.New("operations-fields")
	ErrMissing     = errors.New("not-found")
	ErrUnavailable = errors.New("service-unavailable")
	ErrKey         = errors.New("idempotency-conflict")
	ErrBusy        = errors.New("operations-busy")
)

// Both identities matter when duties change or a staff member has two logins.
type Actor struct {
	Account value.ID
	Staff   value.ID
}

func (a Actor) same(b Actor) bool { return a.Account == b.Account || a.Staff == b.Staff }

func blank(s string) bool { return strings.TrimSpace(s) == "" }

const MaxTotal value.Rupiah = 1_000_000_000_000

func (r PurchaseRules) Validate() error {
	if blank(r.Reference) {
		return ErrInvalid
	}
	for _, limit := range []*value.Rupiah{r.FoundationAbove, r.CompareAbove} {
		if limit != nil && (*limit <= 0 || *limit > MaxTotal) {
			return ErrTotal
		}
	}
	return nil
}

type Purchase struct {
	SchoolPurchase
	Maker     Actor
	Reviewer  Actor
	Corrector Actor
}

func Submit(request PurchaseRequest, rules *PurchaseRules, by Actor, today value.Date) (Purchase, error) {
	if rules == nil {
		return Purchase{}, ErrPolicy
	}
	if blank(request.Reason) || blank(request.Budget) || len(request.Lines) == 0 {
		return Purchase{}, ErrInvalid
	}
	var sum value.Rupiah
	for _, line := range request.Lines {
		if blank(line.Item) || line.Quantity <= 0 || line.UnitAmount <= 0 || line.UnitAmount > (MaxTotal-sum)/value.Rupiah(line.Quantity) {
			return Purchase{}, ErrTotal
		}
		sum += value.Rupiah(line.Quantity) * line.UnitAmount
	}
	return Purchase{Maker: by, SchoolPurchase: SchoolPurchase{
		Request: request, Total: sum, Policy: *rules, SubmittedOn: today, Requester: ProcurementStaff{ID: by.Staff},
		NeedsFoundation: rules.FoundationAbove != nil && sum > *rules.FoundationAbove,
		NeedsComparison: rules.CompareAbove != nil && sum > *rules.CompareAbove,
		State:           "pending", Deliveries: []PurchaseDelivery{}, Corrections: []PurchaseReview{},
	}}, nil
}

func (p *Purchase) Decide(by Actor, d PurchaseDecision) error {
	if p.State != "pending" {
		return ErrState
	}
	if p.Maker.same(by) {
		return ErrOwn
	}
	if !d.Approve && blank(d.Reason) {
		return ErrInvalid
	}
	p.Decision = &d
	p.Reviewer = by
	p.PrincipalID = &by.Staff
	switch {
	case !d.Approve:
		p.State = "rejected"
	case p.NeedsFoundation:
		p.State = "foundation"
	default:
		p.State = "approved"
	}
	return nil
}

func (p *Purchase) RecordFoundation(by Actor, d FoundationDecision) error {
	if p.State != "foundation" {
		return ErrState
	}
	if p.Maker.same(by) || p.Reviewer.same(by) {
		return ErrOwn
	}
	if blank(d.Reference) {
		return ErrInvalid
	}
	p.Foundation = &d
	p.State = "approved"
	if !d.Approve {
		p.State = "rejected"
	}
	return nil
}
