package application

import (
	"context"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/domain"
)

const (
	permInvoiceIssue   = "billing.subscription_close.create"
	permInvoiceCancel  = "billing.subscription_invoice.cancel"
	permInvoicePayment = "billing.subscription_receipt.create"
	invoiceTarget      = "billing.invoice"
)

// Contract is what billing needs to know of an agreement: who pays, by which plan, and which days each unit was covered.
type Contract struct {
	Foundation     value.ID
	FoundationName string
	Reference      string
	Plan           string
	Period         domain.Days
	Units          []CoveredUnit
}

type CoveredUnit struct {
	ID     value.ID
	Name   string
	Active []domain.Days
}

// Meter answers from the modules that own the facts.
type Meter interface {
	Contract(ctx context.Context, agreement value.ID) (Contract, error)
	// StudentDays adds up the active days of a unit's students for each period.
	StudentDays(ctx context.Context, unit value.ID, periods []domain.Days) ([]int64, error)
	// Open refuses a unit that has invoices switched off.
	Open(ctx context.Context, unit value.ID) error
}

// InvoiceFilter narrows a list. A zero field asks for everything.
type InvoiceFilter struct {
	State      string
	Foundation *value.ID
	Cursor     string
	Limit      int
	Today      value.Date
}

// Payment is one transfer to add, or a reversal of the payment it names.
type Payment struct {
	domain.InvoicePayment
	Invoice    value.ID
	RecordedBy string
	Key        string
}

// InvoiceStore keeps invoices. Reads follow the scope of ctx: the console sees all, a school its own.
type InvoiceStore interface {
	List(ctx context.Context, f InvoiceFilter) (domain.InvoicePage, error)
	Get(ctx context.Context, id value.ID, today value.Date) (domain.Invoice, error)
	// History tells which months an agreement has on invoices, and whether the onboarding fee is on one of them.
	History(ctx context.Context, agreement value.ID) (billed []value.Date, onboarded bool, err error)
	// Issued finds the invoice a request already made. The same key for other months is refused.
	Issued(ctx context.Context, r InvoiceRequest, by, key string) (value.ID, bool, error)
	// Issue saves the invoice under the next number of the year, or answers like Issued.
	Issue(ctx context.Context, in domain.Invoice, by, key string, rec domain.AuditRecord) (value.ID, error)
	Cancel(ctx context.Context, id value.ID, reason, by string, now time.Time, rec domain.AuditRecord) error
	Pay(ctx context.Context, p Payment, rec domain.AuditRecord) error
	Reverse(ctx context.Context, p Payment, rec domain.AuditRecord) error
}

// Invoices bills foundations for the months their units used (spec 0051).
type Invoices struct {
	Store InvoiceStore
	Plans *Plans
	Meter Meter
	Clock value.Clock
}

// InvoiceRequest names what to bill.
type InvoiceRequest struct {
	Agreement value.ID
	From, To  value.Date
}

// IssueRequest is a preview the person accepted.
type IssueRequest struct {
	InvoiceRequest
	DueOn value.Date
	Total value.Rupiah
	Key   string
}

func (s *Invoices) List(ctx context.Context, f InvoiceFilter) (domain.InvoicePage, error) {
	f.Limit, f.Today = clampLimit(f.Limit), value.Today(s.Clock)
	return s.Store.List(ctx, f)
}

func (s *Invoices) Get(ctx context.Context, id value.ID) (domain.Invoice, error) {
	return s.Store.Get(ctx, id, value.Today(s.Clock))
}

// Preview prices the months without saving anything (FR-001).
func (s *Invoices) Preview(ctx context.Context, r InvoiceRequest) (domain.Invoice, error) {
	contract, err := s.Meter.Contract(ctx, r.Agreement)
	if err != nil {
		return domain.Invoice{}, err
	}
	today := value.Today(s.Clock)
	if err := domain.CheckMonths(r.From, r.To, contract.Period, today); err != nil {
		return domain.Invoice{}, err
	}
	billed, onboarded, err := s.Store.History(ctx, r.Agreement)
	if err != nil {
		return domain.Invoice{}, err
	}
	for _, month := range billed {
		if !month.Before(r.From) && !month.After(r.To) {
			return domain.Invoice{}, domain.ErrMonthBilled
		}
	}
	plan, err := s.Plans.ByCode(ctx, contract.Plan)
	if err != nil {
		return domain.Invoice{}, err
	}
	out := domain.Invoice{
		FoundationID: contract.Foundation, FoundationName: contract.FoundationName, AgreementID: r.Agreement,
		Reference: contract.Reference, PlanName: plan.Name, FromMonth: r.From, ToMonth: r.To, IssuedOn: today, Onboarded: onboarded,
	}
	var usage []domain.Usage
	for _, unit := range contract.Units {
		used, err := s.usage(ctx, unit, domain.Months(r.From, r.To))
		if err != nil {
			return domain.Invoice{}, err
		}
		if len(used) > 0 {
			out.Units, usage = append(out.Units, unit.ID), append(usage, used...)
		}
	}
	out.Lines, out.Total, err = domain.Price(plan, usage, !onboarded && len(usage) > 0)
	return out, err
}

// usage counts the student days of a unit in each month that has a covered day.
func (s *Invoices) usage(ctx context.Context, unit CoveredUnit, months []value.Date) ([]domain.Usage, error) {
	var out []domain.Usage
	var periods []domain.Days
	var owner []int // the entry of out each period belongs to
	for _, month := range months {
		covered := domain.Within(unit.Active, month)
		if len(covered) == 0 {
			continue
		}
		for range covered {
			owner = append(owner, len(out))
		}
		periods = append(periods, covered...)
		out = append(out, domain.Usage{Unit: unit.ID, UnitName: unit.Name, Month: month, Days: domain.CountDays(covered)})
	}
	if len(out) == 0 {
		return nil, nil
	}
	if err := s.Meter.Open(ctx, unit.ID); err != nil {
		return nil, err
	}
	days, err := s.Meter.StudentDays(ctx, unit.ID, periods)
	if err != nil {
		return nil, err
	}
	for i, n := range days {
		out[owner[i]].StudentDays += n
	}
	return out, nil
}

// Issue saves the invoice the person saw. Counts that changed since the preview are refused (FR-004).
func (s *Invoices) Issue(ctx context.Context, r IssueRequest) (domain.Invoice, error) {
	if id, found, err := s.Store.Issued(ctx, r.InvoiceRequest, actorSubject(ctx), r.Key); err != nil {
		return domain.Invoice{}, err
	} else if found {
		return s.Get(ctx, id)
	}
	if err := domain.CheckDue(r.DueOn, value.Today(s.Clock)); err != nil {
		return domain.Invoice{}, err
	}
	in, err := s.Preview(ctx, r.InvoiceRequest)
	if err != nil {
		return domain.Invoice{}, err
	}
	switch {
	case in.Total != r.Total:
		return domain.Invoice{}, domain.ErrUsageChanged
	case in.Total == 0:
		return domain.Invoice{}, domain.ErrNothingToBill
	}
	in.ID, in.DueOn, in.CreatedAt = value.NewID(), r.DueOn, s.Clock.Now()
	id, err := s.Store.Issue(ctx, in, actorSubject(ctx), r.Key, record(permInvoiceIssue, in.ID,
		domain.AuditChange{Field: "agreementId", New: in.AgreementID.String()},
		domain.AuditChange{Field: "months", New: in.FromMonth.String() + "/" + in.ToMonth.String()},
		domain.AuditChange{Field: "dueOn", New: in.DueOn.String()},
		domain.AuditChange{Field: "total", New: int64(in.Total)}))
	if err != nil {
		return domain.Invoice{}, err
	}
	return s.Get(ctx, id)
}

// Cancel withdraws a wrong invoice that has no payment (FR-007).
func (s *Invoices) Cancel(ctx context.Context, id value.ID, reason string) (domain.Invoice, error) {
	reason, err := domain.CheckReason(reason)
	if err != nil {
		return domain.Invoice{}, err
	}
	err = s.Store.Cancel(ctx, id, reason, actorSubject(ctx), s.Clock.Now(), record(permInvoiceCancel, id, domain.AuditChange{Field: "reason", New: reason}))
	if err != nil {
		return domain.Invoice{}, err
	}
	return s.Get(ctx, id)
}

// Pay records a transfer that arrived (FR-005).
func (s *Invoices) Pay(ctx context.Context, invoice value.ID, amount value.Rupiah, on value.Date, reference, key string) (domain.Invoice, error) {
	reference, err := domain.CheckPayment(amount, on, reference, value.Today(s.Clock))
	if err != nil {
		return domain.Invoice{}, err
	}
	p := Payment{
		InvoicePayment: domain.InvoicePayment{ID: value.NewID(), Amount: amount, ReceivedOn: on, BankReference: reference, RecordedAt: s.Clock.Now()},
		Invoice:        invoice, RecordedBy: actorSubject(ctx), Key: key,
	}
	err = s.Store.Pay(ctx, p, record(permInvoicePayment, invoice,
		domain.AuditChange{Field: "payment", New: int64(amount)},
		domain.AuditChange{Field: "bankReference", New: reference},
		domain.AuditChange{Field: "receivedOn", New: on.String()}))
	if err != nil {
		return domain.Invoice{}, err
	}
	return s.Get(ctx, invoice)
}

// Reverse takes back a payment that was recorded by mistake (FR-006).
func (s *Invoices) Reverse(ctx context.Context, invoice, payment value.ID, reason, key string) (domain.Invoice, error) {
	reason, err := domain.CheckReason(reason)
	if err != nil {
		return domain.Invoice{}, err
	}
	p := Payment{
		InvoicePayment: domain.InvoicePayment{ID: value.NewID(), Reverses: &payment, Reason: &reason, RecordedAt: s.Clock.Now()},
		Invoice:        invoice, RecordedBy: actorSubject(ctx), Key: key,
	}
	err = s.Store.Reverse(ctx, p, record(permInvoicePayment, invoice,
		domain.AuditChange{Field: "reversedPayment", New: payment.String()}, domain.AuditChange{Field: "reason", New: reason}))
	if err != nil {
		return domain.Invoice{}, err
	}
	return s.Get(ctx, invoice)
}

func record(permission string, invoice value.ID, changes ...domain.AuditChange) domain.AuditRecord {
	return domain.AuditRecord{Action: permission, TargetType: invoiceTarget, TargetID: invoice, Changes: changes}
}
