package http

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/domain"
)

// InvoiceSummary is an invoice in a list.
type InvoiceSummary struct {
	ID             value.ID   `json:"id" format:"uuid" maxLength:"36"`
	Number         string     `json:"number" maxLength:"30" pattern:"^CDK-[0-9]{4}-[0-9]{4,}$" example:"CDK-2027-0001"`
	FoundationID   value.ID   `json:"foundationId" format:"uuid" maxLength:"36"`
	FoundationName string     `json:"foundationName" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	AgreementID    value.ID   `json:"agreementId" format:"uuid" maxLength:"36"`
	Reference      string     `json:"reference" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"Reference of the agreement."`
	PlanName       string     `json:"planName" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	FromMonth      value.Date `json:"fromMonth" format:"date" maxLength:"10" doc:"First day of the first month."`
	ToMonth        value.Date `json:"toMonth" format:"date" maxLength:"10" doc:"First day of the last month."`
	IssuedOn       value.Date `json:"issuedOn" format:"date" maxLength:"10"`
	DueOn          value.Date `json:"dueOn" format:"date" maxLength:"10"`
	Total          int64      `json:"total" minimum:"1" maximum:"9007199254740991" doc:"Rupiah."`
	Paid           int64      `json:"paid" minimum:"0" maximum:"9007199254740991" doc:"Rupiah received so far."`
	State          string     `json:"state" enum:"open,partial,overdue,paid,cancelled"`
}

func (InvoiceSummary) SchemaDescription() string {
	return "An invoice of Cendekia to a foundation. Its amounts never change after issue."
}

type InvoicePage struct {
	Items      []InvoiceSummary `json:"items" maxItems:"200" nullable:"false"`
	NextCursor *string          `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[A-Za-z0-9_-]+$"`
}

func (InvoicePage) SchemaDescription() string { return "Invoices, newest first." }

// InvoiceLine is one amount with the counts it comes from.
type InvoiceLine struct {
	Kind         string      `json:"kind" enum:"usage,floor,onboarding"`
	UnitID       *value.ID   `json:"unitId,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
	UnitName     string      `json:"unitName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Month        *value.Date `json:"month,omitempty" format:"date" maxLength:"10" nullable:"false"`
	Days         int32       `json:"days,omitempty" minimum:"0" maximum:"31" doc:"Days of the month the agreement covers."`
	StudentDays  int64       `json:"studentDays,omitempty" minimum:"0" maximum:"9007199254740991" doc:"Active students added up over those days."`
	Rate         int64       `json:"rate,omitempty" minimum:"0" maximum:"100000000" doc:"Rupiah per student and month."`
	MultiplierBP int32       `json:"multiplierBp,omitempty" minimum:"0" maximum:"100000" doc:"Term multiplier; 10000 is 1.0."`
	Amount       int64       `json:"amount" minimum:"0" maximum:"9007199254740991"`
}

func (InvoiceLine) SchemaDescription() string {
	return "Usage of a unit in a month, the difference up to its floor, or the onboarding fee."
}

type InvoicePayment struct {
	ID            value.ID   `json:"id" format:"uuid" maxLength:"36"`
	Amount        int64      `json:"amount" minimum:"-9007199254740991" maximum:"9007199254740991" doc:"Negative for a reversal."`
	ReceivedOn    value.Date `json:"receivedOn" format:"date" maxLength:"10"`
	BankReference string     `json:"bankReference" maxLength:"100" pattern:"^[A-Za-z0-9./_-]+( [A-Za-z0-9./_-]+)*$"`
	Reverses      *value.ID  `json:"reverses,omitempty" format:"uuid" maxLength:"36" nullable:"false" doc:"The payment this row takes back."`
	Reason        *string    `json:"reason,omitempty" maxLength:"500" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
	RecordedAt    time.Time  `json:"recordedAt" format:"date-time" maxLength:"35"`
}

func (InvoicePayment) SchemaDescription() string { return "A transfer that arrived, or its reversal." }

// InvoicePreview is what an invoice would hold.
type InvoicePreview struct {
	FoundationName string        `json:"foundationName" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Reference      string        `json:"reference" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	PlanName       string        `json:"planName" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Total          int64         `json:"total" minimum:"0" maximum:"9007199254740991"`
	Lines          []InvoiceLine `json:"lines" maxItems:"10000" nullable:"false"`
}

func (InvoicePreview) SchemaDescription() string {
	return "The lines and total of an invoice that is not issued yet."
}

type Invoice struct {
	InvoiceSummary
	Lines        []InvoiceLine    `json:"lines" maxItems:"10000" nullable:"false"`
	Payments     []InvoicePayment `json:"payments" maxItems:"1000" nullable:"false"`
	CancelledAt  *time.Time       `json:"cancelledAt,omitempty" format:"date-time" maxLength:"35" nullable:"false"`
	CancelReason *string          `json:"cancelReason,omitempty" maxLength:"500" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
}

func (Invoice) SchemaDescription() string { return "An invoice with its lines and payments." }

type IssueInvoice struct {
	AgreementID value.ID   `json:"agreementId" format:"uuid" maxLength:"36"`
	FromMonth   value.Date `json:"fromMonth" format:"date" maxLength:"10" doc:"First day of the first month."`
	ToMonth     value.Date `json:"toMonth" format:"date" maxLength:"10" doc:"First day of the last month."`
	DueOn       value.Date `json:"dueOn" format:"date" maxLength:"10" doc:"At most 90 days from today."`
	Total       int64      `json:"total" minimum:"0" maximum:"9007199254740991" doc:"The total of the preview; usage-changed when it differs."`
}

func (IssueInvoice) SchemaDescription() string { return "The preview a person accepted." }

type RecordInvoicePayment struct {
	Amount        int64      `json:"amount" minimum:"1" maximum:"9007199254740991" doc:"Rupiah that arrived."`
	ReceivedOn    value.Date `json:"receivedOn" format:"date" maxLength:"10"`
	BankReference string     `json:"bankReference" minLength:"3" maxLength:"100" pattern:"^[A-Za-z0-9./_-]+( [A-Za-z0-9./_-]+)*$" doc:"Reference on the bank statement."`
}

func (RecordInvoicePayment) SchemaDescription() string { return "A transfer that arrived." }

type InvoiceReason struct {
	Reason string `json:"reason" minLength:"10" maxLength:"500" pattern:"^[^\\x00-\\x1f]*$" doc:"Without personal data."`
}

func (InvoiceReason) SchemaDescription() string { return "Why it is taken back." }

func invoiceSummary(i domain.Invoice) InvoiceSummary {
	return InvoiceSummary{
		ID: i.ID, Number: i.Number, FoundationID: i.FoundationID, FoundationName: i.FoundationName, AgreementID: i.AgreementID, Reference: i.Reference,
		PlanName: i.PlanName, FromMonth: i.FromMonth, ToMonth: i.ToMonth, IssuedOn: i.IssuedOn, DueOn: i.DueOn, Total: int64(i.Total), Paid: int64(i.Paid), State: i.State,
	}
}

func invoiceLines(lines []domain.InvoiceLine) []InvoiceLine {
	out := make([]InvoiceLine, len(lines))
	for i, l := range lines {
		out[i] = InvoiceLine{
			Kind: l.Kind, UnitID: l.Unit, UnitName: l.UnitName, Month: l.Month, Days: l.Days, StudentDays: l.StudentDays,
			Rate: int64(l.Rate), MultiplierBP: l.MultiplierBP, Amount: int64(l.Amount),
		}
	}
	return out
}

func invoiceBody(i domain.Invoice) Invoice {
	out := Invoice{InvoiceSummary: invoiceSummary(i), Lines: invoiceLines(i.Lines), Payments: make([]InvoicePayment, len(i.Payments)), CancelledAt: i.CancelledAt, CancelReason: i.CancelReason}
	for n, p := range i.Payments {
		out.Payments[n] = InvoicePayment{ID: p.ID, Amount: int64(p.Amount), ReceivedOn: p.ReceivedOn, BankReference: p.BankReference, Reverses: p.Reverses, Reason: p.Reason, RecordedAt: p.RecordedAt}
	}
	return out
}
