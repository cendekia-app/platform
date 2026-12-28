package domain

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Day close refusals are stable problem names from spec 0012.
var (
	ErrDayFuture        = errors.New("day-close-in-future")
	ErrDayClosed        = errors.New("day-already-closed")
	ErrDayOrder         = errors.New("day-close-out-of-order")
	ErrHandoversPending = errors.New("handovers-pending")
	ErrNoteRequired     = errors.New("difference-note-required")
	ErrDenomination     = errors.New("denomination-unknown")
	ErrUnmappedSource   = errors.New("safe movement has no day close line")
)

// MaxCash bounds every counted or expected total (the API's Rupiah maximum).
const MaxCash value.Rupiah = 1_000_000_000_000

// Denomination is one note or coin of the unit's cash_denominations setting.
type Denomination struct {
	Value value.Rupiah
	Form  string
}

// DenominationCount is how many of one denomination were counted.
type DenominationCount struct {
	Denomination
	Quantity int32
}

// DenominationError names the first count the unit does not accept.
type DenominationError struct{ Index int }

func (e DenominationError) Error() string {
	return fmt.Sprintf("denominations[%d]: %s", e.Index, ErrDenomination)
}

func (DenominationError) Unwrap() error { return ErrDenomination }

// CountedTotal checks counts against the unit's denominations and sums them (FR-021).
func CountedTotal(counts []DenominationCount, allowed []Denomination) (value.Rupiah, error) {
	if len(counts) == 0 || len(counts) > 30 {
		return 0, ErrCashInvalid
	}
	var total value.Rupiah
	seen := make(map[Denomination]bool, len(counts))
	for i, c := range counts {
		if !slices.Contains(allowed, c.Denomination) {
			return 0, DenominationError{Index: i}
		}
		if seen[c.Denomination] || c.Quantity < 0 || c.Quantity > 100_000 {
			return 0, ErrCashInvalid
		}
		seen[c.Denomination] = true
		total += c.Value * value.Rupiah(c.Quantity)
		if total > MaxCash {
			return 0, ErrCashInvalid
		}
	}
	return total, nil
}

// CloseLine is one BR-011 line item.
type CloseLine struct {
	Kind   string
	Amount value.Rupiah
	Count  int32
}

// CloseKind names the BR-011 line a journal on the safe belongs to. Sources of
// later stories join this table in the same change that posts them; an
// unlisted source is refused so the lines can never fall out of step with the
// expected amount.
func CloseKind(source string, inflow bool) (string, error) {
	if source == "finance.cash_transfer" {
		if inflow {
			return "bank_to_safe", nil
		}
		return "safe_to_bank", nil
	}
	if source == "finance.deposit_correction" {
		if inflow {
			return "deposit_correction_in", nil
		}
		return "deposit_correction_out", nil
	}
	if source == "finance.shortage_settlement" && inflow {
		return "shortage_settlement_in", nil
	}
	if source == "finance.handover" && inflow {
		return "handover_in", nil
	}
	if source == "finance.withdrawal" && !inflow {
		return "withdrawal_out", nil
	}
	if source == "finance.payout" && !inflow {
		return "purpose_payment_out", nil
	}
	if source == "finance.savings_payout" && !inflow {
		return "payout_out", nil
	}
	return "", fmt.Errorf("%w: %s", ErrUnmappedSource, source)
}

// DayClose is one business date's count, with the movements it reconciles.
type DayClose struct {
	Blind                      bool
	Recounters                 []value.ID
	ID, CreatedBy, LockedBy    value.ID
	Date                       value.Date
	Status                     string
	Opening, Expected, Counted value.Rupiah
	Lines                      []CloseLine
	Denominations              []DenominationCount
	Streams                    []StreamClose
	Attempts, Version          int32
	Note, Report               string
	Created                    time.Time
	Locked                     *time.Time
	Custody                    []CustodyHeld
	Mark                       int64
}

// CustodyHeld is a staff custody balance recorded at lock (AC-034). A zero
// Amount is withheld: the reader still has to count that staff member's handover.
type CustodyHeld struct {
	Account, Staff value.ID
	Amount         value.Rupiah
}

// Difference is counted minus expected: negative is a shortage.
func (d DayClose) Difference() value.Rupiah { return d.Counted - d.Expected }

// CheckLock refuses a lock that needs a note it lacks (FR-024). A caller who
// has not recounted is blind to the difference, so a note is required for them
// whatever it is: the refusal never reveals that the difference is zero.
func (d DayClose) CheckLock(note string) error {
	if d.Status != "counted" {
		return ErrDayClosed
	}
	differs := d.Difference() != 0 || slices.ContainsFunc(d.Streams, func(s StreamClose) bool { return s.Difference() != 0 })
	if (d.Blind || differs) && len([]rune(note)) < 10 {
		return ErrNoteRequired
	}
	return nil
}

// BusinessDay is the unit's posting calendar position (FR-018).
type BusinessDay struct {
	Today, Posting value.Date
	TodayLocked    bool
	OldestUnlocked *value.Date
	// Streams are the kinds of money besides savings the safe has held.
	Streams []string
}

// DefaultSchoolWeek is Monday to Saturday, the default of finance.school_week.
var DefaultSchoolWeek = []int32{1, 2, 3, 4, 5, 6}

// NextSchoolDay is the first school day after locked, by ISO weekday (1 is Monday).
func NextSchoolDay(locked value.Date, week []int32) value.Date {
	if len(week) == 0 {
		week = DefaultSchoolWeek
	}
	for i := 1; i <= 7; i++ {
		day := locked.AddDays(i)
		iso := int(day.Weekday())
		if iso == 0 {
			iso = 7
		}
		if slices.ContainsFunc(week, func(w int32) bool { return int(w) == iso }) {
			return day
		}
	}
	return locked.AddDays(1)
}
