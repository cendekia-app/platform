package domain

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Cash refusals are stable problem names from spec 0012.
var (
	ErrNotCleared   = errors.New("savings-not-cleared")
	ErrCashMissing  = errors.New("not-found")
	ErrNothing      = errors.New("nothing-to-hand-over")
	ErrAlreadyOpen  = errors.New("handover-already-open")
	ErrNotStaffCash = errors.New("custody-account-not-staff")
	ErrNotDisputed  = errors.New("handover-not-disputed")
	ErrNotShortage  = errors.New("not-a-shortage")
	ErrOverpayment  = errors.New("settlement-exceeds-shortage")
	ErrNotCountable = errors.New("handover-not-countable")
	ErrSelfCount    = errors.New("same-person-refused")
	ErrWindow       = errors.New("correction-window-closed")
	ErrWrongLine    = errors.New("deposit-not-in-handover")
	ErrUnchanged    = errors.New("correction-unchanged")
	ErrNotOpen      = errors.New("handover-not-open")
	ErrCashShort    = errors.New("insufficient-cash")
	ErrCashInvalid  = errors.New("validation-failed")
	// ErrCustodyDisabled means finance.cash_custody is off for the unit.
	ErrCustodyDisabled = errors.New("cash-custody-disabled")
)

// CashActor contains only roles established for the current unit.
type CashActor struct {
	Teller                                 bool
	Staff                                  value.ID
	Treasurer, Principal, Board, Collector bool
}

type CashCount struct {
	Amount value.Rupiah
	Staff  value.ID
	At     time.Time
}

type CorrectionLine struct {
	ID      value.ID
	Receipt string
	Amount  value.Rupiah
}

type Handover struct {
	HolderName                string
	RecountWindowClosed       bool
	CorrectionLines           []CorrectionLine
	ClassNames                []string
	ID, Cash, Holder, Creator value.ID
	DifferenceID              *value.ID
	On                        value.Date
	State                     string
	Expected                  value.Rupiah
	Counts                    []CashCount
	Corrections, Version      int32
	Created                   time.Time
	Closed                    *time.Time
}

// HandoverCommand represents one submission, count, correction or cancellation.
type HandoverCommand struct {
	Action, Key, Note string
	ID, Cash, Line    value.ID
	Version           int32
	Amount            value.Rupiah
}

// MustCount reports whether a may still count or recount h, so h's expected
// amount must not be disclosed to a (spec 0012 FR-007, BR-002).
func (h Handover) MustCount(a CashActor) bool {
	if !a.Treasurer && !a.Principal {
		return false
	}
	if a.Staff == h.Holder || a.Staff == h.Creator {
		return false
	}
	if h.State == "open" {
		return true
	}
	if h.State != "disputed" || h.RecountWindowClosed {
		return false
	}
	for i, c := range h.Counts {
		if i > 0 && c.Staff == a.Staff {
			return false
		}
	}
	return true
}

// VisibleAmounts enforces the blind count for every caller, including the holder.
func (h Handover) VisibleAmounts(a CashActor) (expected, difference *value.Rupiah) {
	if h.State == "open" || (!a.Principal && !a.Treasurer && h.Holder != a.Staff) || h.MustCount(a) {
		return nil, nil
	}
	if len(h.Counts) > 0 {
		difference = new(h.Counts[len(h.Counts)-1].Amount - h.Expected)
	}
	return &h.Expected, difference
}

func (h Handover) Check(a CashActor, c HandoverCommand, on value.Date) error {
	if c.Version != h.Version {
		return ErrStaleVersion
	}
	switch c.Action {
	case "resolve":
		if a.Staff == h.Holder || a.Staff == h.Creator {
			return ErrSelfCount
		}
		if !a.Treasurer && !a.Principal {
			return ErrForbidden
		}
		if h.State != "disputed" || len(h.Counts) == 0 || h.Difference() == 0 {
			return ErrNotDisputed
		}
		if n := utf8.RuneCountInString(strings.TrimSpace(c.Note)); n < 10 || n > 200 {
			return ErrCashInvalid
		}
		return nil
	case "cancel":
		return h.checkCancel(a)
	case "count":
		return h.checkCount(a, c, on)
	case "correct":
		return h.checkCorrect(a, c, on)
	default:
		return ErrCashInvalid
	}
}

// Apply changes the expectation only by the pending line's delta. Deposits
// made after submission are excluded from both this count and its transfer.
func (h *Handover) Apply(a CashActor, c HandoverCommand, old value.Rupiah, at time.Time) error {
	switch c.Action {
	case "resolve":
		if len(h.Counts) == 0 || h.Difference() == 0 {
			return ErrNotDisputed
		}
		h.State = "closed_short"
		if h.Difference() < 0 {
			h.State = "closed_over"
		}
		h.Version++
		h.Closed = &at
		h.DifferenceID = new(value.NewID())
		return nil
	case "cancel":
		h.State = "cancelled"
	case "count":
		h.Counts = append(h.Counts, CashCount{Amount: c.Amount, Staff: a.Staff, At: at})
	case "correct":
		if c.Amount == old {
			return ErrUnchanged
		}
		if old > h.Expected {
			return ErrCashShort
		}
		h.Expected += c.Amount - old
		h.Corrections++
	default:
		return ErrCashInvalid
	}
	h.Version++
	if c.Action == "cancel" {
		return nil
	}
	h.State = "disputed"
	if len(h.Counts) > 0 && h.Counts[len(h.Counts)-1].Amount == h.Expected {
		h.State = "closed"
		h.Closed = &at
	}
	return nil
}

func (h Handover) checkCount(a CashActor, c HandoverCommand, on value.Date) error {
	if a.Staff == h.Holder || a.Staff == h.Creator {
		return ErrSelfCount
	}
	if !a.Treasurer && !a.Principal {
		return ErrForbidden
	}
	if h.State != "open" && h.State != "disputed" {
		return ErrNotCountable
	}
	if h.State == "disputed" && on != h.On {
		return ErrWindow
	}
	if c.Amount < 0 || c.Amount > 1_000_000_000_000 {
		return ErrCashInvalid
	}
	return nil
}

// checkCancel lets the creator, the holder or a treasurer cancel an open handover.
func (h Handover) checkCancel(a CashActor) error {
	if a.Staff != h.Creator && a.Staff != h.Holder && !a.Treasurer {
		return ErrForbidden
	}
	if h.State != "open" {
		return ErrNotOpen
	}
	return nil
}

func (h Handover) checkCorrect(a CashActor, c HandoverCommand, on value.Date) error {
	if a.Staff != h.Holder {
		return ErrForbidden
	}
	if h.State != "disputed" || on != h.On {
		return ErrWindow
	}
	n := utf8.RuneCountInString(strings.TrimSpace(c.Note))
	if c.Amount < 0 || c.Amount > MaxLineAmount || n < 10 || n > 200 {
		return ErrCashInvalid
	}
	return nil
}

// CorrectionDelta limits the net change across repeated edits to the original slip.
func CorrectionDelta(original, old, next value.Rupiah) (value.Rupiah, error) {
	if next < 0 || next > original {
		return 0, ErrCashInvalid
	}
	if old == next {
		return 0, ErrUnchanged
	}
	return next - old, nil
}
