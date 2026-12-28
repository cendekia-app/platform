package application

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

const (
	// FeeCountPending protects a cash count from direct and indirect disclosure.
	FeeCountPending FeeError = "fee-count-pending"
	// FeeHandoverOpen refuses a second handover of cash that is still waiting to be counted.
	FeeHandoverOpen FeeError = "fee-handover-open"
	// FeePaymentHeld means the money of a corrected payment on the bill still has to be recorded again.
	FeePaymentHeld FeeError = "fee-payment-held"
	// FeeCreditLeavesMoney means the pupil would owe less than the corrected payment that still has to be recorded again.
	FeeCreditLeavesMoney FeeError = "fee-credit-leaves-money"
	// FeeCashMoved means the money of a wrong record already left the desk that took it.
	FeeCashMoved FeeError = "fee-cash-moved"
	// FeeCashEmpty refuses a handover from a desk that holds nothing.
	FeeCashEmpty FeeError = "fee-cash-empty"
)

// FeeCashPocket is where fee or contribution money is held.
type FeeCashPocket struct {
	ID            value.ID      `json:"id" maxLength:"36" format:"uuid"`
	Stream        string        `json:"stream" maxLength:"13" enum:"fees,contributions"`
	Kind          string        `json:"kind" maxLength:"5" enum:"staff,safe,bank"`
	HolderStaffID *value.ID     `json:"holderStaffId,omitempty" nullable:"false" maxLength:"36" format:"uuid"`
	BankAccountID *value.ID     `json:"bankAccountId,omitempty" nullable:"false" maxLength:"36" format:"uuid"`
	Label         string        `json:"label" minLength:"1" maxLength:"150" pattern:"^[^\\x00-\\x1f\\x7f]*$" doc:"The staff member, the safe or the bank account."`
	Balance       *value.Rupiah `json:"balance,omitempty" nullable:"false" minimum:"0" maximum:"1000000000000" format:"int64" doc:"Left out while the reader still has to count this cash."`
}

// FeeCashList is every place the caller may see.
type FeeCashList struct {
	Items []FeeCashPocket `json:"items" minItems:"0" maxItems:"500"`
}

type FeeHandoverQuery struct {
	Limit  int32  `query:"limit" minimum:"1" maximum:"200" default:"50"`
	Cursor string `query:"cursor" minLength:"16" maxLength:"512" pattern:"^[A-Za-z0-9_.-]+$"`
	Status string `query:"status" maxLength:"13" enum:"open,disputed,settled,settled_short,returned"`
}

type FeeHandoverCreate struct {
	Stream string `json:"stream" maxLength:"13" enum:"fees,contributions"`
}

type FeeHandoverCount struct {
	CountedAmount value.Rupiah `json:"countedAmount" minimum:"0" maximum:"1000000000000" format:"int64"`
}

type FeeHandoverResolve struct {
	Outcome string `json:"outcome" maxLength:"16" enum:"accept_counted,return_to_holder"`
	Note    string `json:"note" minLength:"10" maxLength:"500" pattern:"^[^\\x00-\\x1f\\x7f]*$"`
}

// FeeHandover is one desk's cash on its way to the safe.
type FeeHandover struct {
	CountExcluded  bool          `json:"countExcluded,omitempty" doc:"This staff member has already seen the expected amount."`
	ID             value.ID      `json:"id" maxLength:"36" format:"uuid"`
	Stream         string        `json:"stream" maxLength:"13" enum:"fees,contributions"`
	HolderStaffID  value.ID      `json:"holderStaffId" maxLength:"36" format:"uuid"`
	HolderName     string        `json:"holderName" maxLength:"150" pattern:"^[^\\x00-\\x1f\\x7f]*$"`
	BusinessDate   string        `json:"businessDate" maxLength:"10" format:"date"`
	Status         string        `json:"status" maxLength:"13" enum:"open,disputed,settled,settled_short,returned"`
	ExpectedAmount *value.Rupiah `json:"expectedAmount,omitempty" nullable:"false" minimum:"1" maximum:"1000000000000" format:"int64" doc:"Left out while the reader still has to count this cash."`
	CountedAmount  *value.Rupiah `json:"countedAmount,omitempty" nullable:"false" minimum:"0" maximum:"1000000000000" format:"int64"`
	CountedBy      *value.ID     `json:"countedBy,omitempty" nullable:"false" maxLength:"36" format:"uuid"`
	Note           *string       `json:"note,omitempty" nullable:"false" maxLength:"500" pattern:"^[^\\x00-\\x1f\\x7f]*$"`
	CreatedAt      time.Time     `json:"createdAt" format:"date-time"`
	ClosedAt       *time.Time    `json:"closedAt,omitempty" nullable:"false" format:"date-time"`
	Version        int32         `json:"version" minimum:"1" maximum:"2147483647" format:"int32"`
}

type FeeHandoverPage struct {
	Items      []FeeHandover `json:"items" minItems:"0" maxItems:"200"`
	NextCursor *string       `json:"nextCursor,omitempty" nullable:"false" minLength:"16" maxLength:"512" pattern:"^[A-Za-z0-9_.-]+$"`
}

type FeeDepositQuery struct {
	Limit  int32  `query:"limit" minimum:"1" maximum:"200" default:"50"`
	Cursor string `query:"cursor" minLength:"16" maxLength:"512" pattern:"^[A-Za-z0-9_.-]+$"`
}

type FeeDepositCreate struct {
	Stream        string       `json:"stream" maxLength:"13" enum:"fees,contributions"`
	BankAccountID value.ID     `json:"bankAccountId" maxLength:"36" format:"uuid"`
	Amount        value.Rupiah `json:"amount" minimum:"1" maximum:"1000000000000" format:"int64"`
	Reference     string       `json:"reference" minLength:"1" maxLength:"40" pattern:"^[A-Za-z0-9_./-]+$" doc:"The number on the bank's deposit slip."`
}

// FeeDeposit is safe cash paid into the school's bank account.
type FeeDeposit struct {
	ID            value.ID     `json:"id" maxLength:"36" format:"uuid"`
	Stream        string       `json:"stream" maxLength:"13" enum:"fees,contributions"`
	BankAccountID value.ID     `json:"bankAccountId" maxLength:"36" format:"uuid"`
	Amount        value.Rupiah `json:"amount" minimum:"1" maximum:"1000000000000" format:"int64"`
	Reference     string       `json:"reference" maxLength:"40" pattern:"^[A-Za-z0-9_./-]+$"`
	BusinessDate  string       `json:"businessDate" maxLength:"10" format:"date"`
	RecordedAt    time.Time    `json:"recordedAt" format:"date-time"`
}

type FeeDepositPage struct {
	Items      []FeeDeposit `json:"items" minItems:"0" maxItems:"200"`
	NextCursor *string      `json:"nextCursor,omitempty" nullable:"false" minLength:"16" maxLength:"512" pattern:"^[A-Za-z0-9_.-]+$"`
}

func (h FeeHandover) pending() bool { return h.Status == "open" || h.Status == "disputed" }

func (h FeeHandover) check(staff value.ID, version int32) error {
	if staff == h.HolderStaffID {
		return FeeMaker
	}
	if version != h.Version {
		return FeeVersion
	}
	if !h.pending() {
		return FeeConflict
	}
	return nil
}

// Count compares someone else's count with what the desk recorded. A match settles; anything else moves no money.
func (h *FeeHandover) Count(staff value.ID, version int32, amount value.Rupiah) error {
	if err := h.check(staff, version); err != nil {
		return err
	}
	if h.CountExcluded {
		return FeeMaker
	}
	h.CountedAmount, h.CountedBy = &amount, &staff
	h.Version++
	h.Status = "disputed"
	if amount == *h.ExpectedAmount {
		h.Status = "settled"
	}
	return nil
}

// Resolve ends a handover that did not match. Accepting takes the smaller counted amount into the safe and leaves the rest
// on the holder, so the person who counted it cannot also accept it. More cash than recorded is a payment nobody wrote
// down: it goes back to the holder to be recorded.
func (h *FeeHandover) Resolve(staff value.ID, version int32, in FeeHandoverResolve) error {
	if err := h.check(staff, version); err != nil {
		return err
	}
	note := strings.TrimSpace(in.Note)
	if n := utf8.RuneCountInString(note); n < 10 || n > 500 {
		return FeeInvalid
	}
	switch in.Outcome {
	case "return_to_holder":
		h.Status = "returned"
	case "accept_counted":
		if h.Status != "disputed" || *h.CountedAmount < 1 || *h.CountedAmount >= *h.ExpectedAmount {
			return FeeConflict
		}
		if *h.CountedBy == staff {
			return FeeMaker
		}
		h.Status = "settled_short"
	default:
		return FeeInvalid
	}
	h.Note = &note
	h.Version++
	return nil
}

// Blind hides the recorded amount from everyone but the holder until the count is over. The one who decides a difference
// sees it once somebody has counted.
func (h FeeHandover) Blind(staff value.ID, decides bool) FeeHandover {
	if staff == h.HolderStaffID || !h.pending() || h.Status == "disputed" && decides {
		return h
	}
	h.ExpectedAmount = nil
	return h
}
