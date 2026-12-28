package domain

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var (
	ErrInvoicesOff         = errors.New("billing: invoices are off for a unit")
	ErrInvoiceNotFound     = errors.New("billing: invoice not found")
	ErrAgreementUnknown    = errors.New("billing: agreement not found")
	ErrMonthOpen           = errors.New("billing: month has not ended")
	ErrMonthOutside        = errors.New("billing: month lies outside the agreement")
	ErrMonthBilled         = errors.New("billing: month is already billed")
	ErrUsageChanged        = errors.New("billing: usage changed since the preview")
	ErrNothingToBill       = errors.New("billing: nothing to bill")
	ErrInvoiceTooLarge     = errors.New("billing: amount too large")
	ErrInvoicePaid         = errors.New("billing: invoice has a payment")
	ErrInvoiceCancelled    = errors.New("billing: invoice is cancelled")
	ErrPaymentExceedsDue   = errors.New("billing: payment exceeds what is due")
	ErrPaymentNotFound     = errors.New("billing: payment not found")
	ErrPaymentReversed     = errors.New("billing: payment is already reversed")
	ErrInvoicesUnavailable = errors.New("billing: invoices need the other modules")
)

// Invoice states (BR-004), worked out from the dates and payments and never stored.
const (
	InvoiceOpen      = "open"
	InvoicePartial   = "partial"
	InvoiceOverdue   = "overdue"
	InvoicePaid      = "paid"
	InvoiceCancelled = "cancelled"
)

const (
	maxDueDays        = 90
	maxInvoiceMonths  = 24
	minBankRefLength  = 3
	maxBankRefLength  = 100
	maxPaymentAgeDays = 731
)

// Invoice is a bill of Cendekia to a foundation. Its lines and total never change once issued.
type Invoice struct {
	ID             value.ID
	Number         string
	FoundationID   value.ID
	FoundationName string
	AgreementID    value.ID
	Reference      string
	PlanName       string
	Units          []value.ID
	FromMonth      value.Date
	ToMonth        value.Date
	IssuedOn       value.Date
	DueOn          value.Date
	Total          value.Rupiah
	Paid           value.Rupiah
	State          string
	CreatedAt      time.Time
	CancelledAt    *time.Time
	CancelReason   *string
	Lines          []InvoiceLine
	Onboarded      bool // whether an earlier invoice carried the onboarding fee when the lines were priced
	Payments       []InvoicePayment
}

// InvoicePayment is one transfer, or the reversal of one with a negative amount.
type InvoicePayment struct {
	ID            value.ID
	Amount        value.Rupiah
	ReceivedOn    value.Date
	BankReference string
	Reverses      *value.ID
	Reason        *string
	RecordedAt    time.Time
}

type InvoicePage struct {
	Items      []Invoice
	NextCursor string
}

// FieldError says which field of a request is wrong.
type FieldError struct{ Field, Message string }

func (e FieldError) Error() string { return "billing: invalid " + e.Field }

// CheckMonths refuses a range that is not made of whole, ended months of the agreement (FR-003).
func CheckMonths(first, last value.Date, agreement Days, today value.Date) error {
	switch {
	case first != DayOne(first) || last != DayOne(last) || last.Before(first):
		return FieldError{"to", "Pilih bulan akhir yang tidak mendahului bulan awal"}
	case len(Months(first, last)) > maxInvoiceMonths:
		return FieldError{"to", "Pilih paling banyak 24 bulan"}
	case MonthEnd(first).Before(agreement.From) || last.After(agreement.To):
		return ErrMonthOutside
	case !MonthEnd(last).Before(today):
		return ErrMonthOpen
	}
	return nil
}

// CheckDue refuses a due day before the day of issue or more than 90 days after it (BR-005).
func CheckDue(due, today value.Date) error {
	if due.Before(today) || due.After(today.AddDays(maxDueDays)) {
		return FieldError{"dueOn", "Pilih tanggal hari ini sampai 90 hari ke depan"}
	}
	return nil
}

// CheckPayment refuses an impossible transfer and tidies its bank reference.
func CheckPayment(amount value.Rupiah, on value.Date, reference string, today value.Date) (string, error) {
	reference = strings.TrimSpace(reference)
	switch {
	case amount <= 0 || amount > maxAmount:
		return "", FieldError{"amount", "Isi jumlah lebih dari Rp0"}
	case on.After(today) || on.Before(today.AddDays(-maxPaymentAgeDays)):
		return "", FieldError{"receivedOn", "Isi tanggal uang diterima, tidak boleh lewat hari ini"}
	case len(reference) < minBankRefLength || len(reference) > maxBankRefLength || !bankReferencePattern.MatchString(reference):
		return "", FieldError{"bankReference", "Isi nomor referensi dari mutasi bank"}
	}
	return reference, nil
}

// CheckReason refuses a reason that is too short to explain anything.
func CheckReason(reason string) (string, error) {
	reason = strings.TrimSpace(reason)
	if n := utf8.RuneCountInString(reason); n < MinReasonLength || n > MaxReasonLength {
		return "", FieldError{"reason", "Tulis alasan 10 sampai 500 karakter"}
	}
	return reason, nil
}
