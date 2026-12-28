package domain

import (
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func date(_ testing.TB, s string) value.Date {
	d, err := value.ParseDate(s)
	if err != nil {
		panic(err)
	}
	return d
}

// AC-027: after a locked Friday the next school day is Saturday on the default week.
func TestNextSchoolDay(t *testing.T) {
	for _, tc := range []struct {
		locked, want string
		week         []int32
	}{
		{"2027-01-15", "2027-01-16", nil},                    // Friday to Saturday
		{"2027-01-16", "2027-01-18", nil},                    // Saturday to Monday
		{"2027-01-15", "2027-01-18", []int32{1, 2, 3, 4, 5}}, // Friday to Monday on a five-day week
		{"2027-01-18", "2027-01-20", []int32{1, 3, 5}},       // Monday to Wednesday
		{"2027-01-17", "2027-01-18", nil},                    // Sunday locked to Monday
	} {
		if got := NextSchoolDay(date(t, tc.locked), tc.week); got != date(t, tc.want) {
			t.Errorf("after %s on %v: %s, want %s", tc.locked, tc.week, got, tc.want)
		}
	}
}

// AC-029, AC-030: counts total up and every denomination must be allowed once.
func TestCountedTotal(t *testing.T) {
	allowed := []Denomination{{100000, "note"}, {50000, "note"}, {20000, "note"}, {10000, "note"}, {5000, "note"}, {1000, "note"}, {1000, "coin"}}
	count := func(v value.Rupiah, form string, q int32) DenominationCount {
		return DenominationCount{Denomination{v, form}, q}
	}
	total, err := CountedTotal([]DenominationCount{count(100000, "note", 1), count(50000, "note", 1), count(20000, "note", 1), count(10000, "note", 1), count(5000, "note", 1)}, allowed)
	if err != nil || total != 185000 {
		t.Fatalf("total %d %v", total, err)
	}
	var unknown DenominationError
	if _, err = CountedTotal([]DenominationCount{count(5000, "note", 1), count(75000, "note", 1)}, allowed); !errors.As(err, &unknown) || unknown.Index != 1 || !errors.Is(err, ErrDenomination) {
		t.Fatalf("unknown denomination: %v", err)
	}
	if _, err = CountedTotal([]DenominationCount{count(1000, "note", 1), count(1000, "note", 2)}, allowed); !errors.Is(err, ErrCashInvalid) {
		t.Fatalf("repeated denomination: %v", err)
	}
	if total, err = CountedTotal([]DenominationCount{count(1000, "note", 1), count(1000, "coin", 2)}, allowed); err != nil || total != 3000 {
		t.Fatalf("note and coin of one value: %d %v", total, err)
	}
	for _, bad := range [][]DenominationCount{nil, {count(5000, "note", -1)}, {count(5000, "note", 100_001)}} {
		if _, err = CountedTotal(bad, allowed); !errors.Is(err, ErrCashInvalid) {
			t.Errorf("%v accepted: %v", bad, err)
		}
	}
}

// FR-024: a difference needs a note of ten characters.
func TestCheckLock(t *testing.T) {
	for _, tc := range []struct {
		d    DayClose
		note string
		want error
	}{
		{DayClose{Status: "counted", Expected: 5000, Counted: 5000}, "", nil},
		{DayClose{Status: "counted", Expected: 5000, Counted: 0}, "", ErrNoteRequired},
		{DayClose{Status: "counted", Expected: 5000, Counted: 0}, "kurang", ErrNoteRequired},
		{DayClose{Status: "counted", Expected: 5000, Counted: 0}, "Uang kembalian hilang", nil},
		{DayClose{Status: "counted", Blind: true, Expected: 5000, Counted: 5000}, "", ErrNoteRequired},
		{DayClose{Status: "counted", Blind: true, Expected: 5000, Counted: 0}, "", ErrNoteRequired},
		{DayClose{Status: "counted", Blind: true, Expected: 5000, Counted: 5000}, "kurang", ErrNoteRequired},
		{DayClose{Status: "counted", Blind: true, Expected: 5000, Counted: 5000}, "Uang kembalian hilang", nil},
		{DayClose{Status: "counted", Blind: true, Expected: 5000, Counted: 0}, "Uang kembalian hilang", nil},
		{DayClose{Status: "locked"}, "", ErrDayClosed},
		{DayClose{Status: "locked", Blind: true}, "", ErrDayClosed},
	} {
		if err := tc.d.CheckLock(tc.note); !errors.Is(err, tc.want) {
			t.Errorf("%+v %q: %v, want %v", tc.d, tc.note, err, tc.want)
		}
	}
}

func TestCloseKind(t *testing.T) {
	for _, tc := range []struct {
		source string
		inflow bool
		want   string
		err    error
	}{
		{"finance.handover", true, "handover_in", nil},
		{"finance.shortage_settlement", true, "shortage_settlement_in", nil},
		{"finance.cash_transfer", true, "bank_to_safe", nil},
		{"finance.cash_transfer", false, "safe_to_bank", nil},
		{"finance.deposit_correction", true, "deposit_correction_in", nil},
		{"finance.deposit_correction", false, "deposit_correction_out", nil},
		{"finance.withdrawal", false, "withdrawal_out", nil},
		{"finance.payout", false, "purpose_payment_out", nil},
		{"finance.savings_payout", false, "payout_out", nil},
		{"finance.savings_payout", true, "", ErrUnmappedSource},
		{"finance.withdrawal", true, "", ErrUnmappedSource},
		{"finance.payout", true, "", ErrUnmappedSource},
		{"finance.unknown", false, "", ErrUnmappedSource},
	} {
		got, err := CloseKind(tc.source, tc.inflow)
		if !errors.Is(err, tc.err) || got != tc.want {
			t.Errorf("CloseKind(%q, %v) = (%q, %v), want (%q, %v)", tc.source, tc.inflow, got, err, tc.want, tc.err)
		}
	}
}
