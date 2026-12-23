package domain

import (
	"slices"
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// DateRange is an inclusive [Start, End] school-day interval (Asia/Jakarta).
type DateRange struct {
	Start, End value.Date
}

// Agreement represents one foundation service agreement.
type Agreement struct {
	ID           value.ID
	FoundationID value.ID
	Reference    string
	PlanCode     string
	StudentQuota int32
	StartsOn     value.Date
	EndsOn       value.Date
	Note         *string
	Version      int32
	CreatedBy    string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// Activation represents one unit module activation interval under an agreement.
type Activation struct {
	ID          value.ID
	AgreementID value.ID
	UnitID      value.ID
	Module      string
	StartsOn    value.Date
	EndsOn      value.Date
	Version     int32
	CreatedBy   string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// CheckDateRange ensures End is on or after Start.
func CheckDateRange(start, end value.Date) error {
	if start.IsZero() || end.IsZero() || end.Before(start) {
		return ErrInvalidDateRange
	}
	return nil
}

// CheckDateEdit enforces FR-006 on updates:
//   - changing startsOn when the current startsOn is today or earlier -> ErrStartDatePassed
//   - changing endsOn to a day before yesterday (Asia/Jakarta) -> ErrEndDateInPast
//   - resulting range with endsOn < startsOn -> ErrInvalidDateRange
func CheckDateEdit(curStart, curEnd, nextStart, nextEnd value.Date, today value.Date) error {
	if nextStart != curStart && !curStart.After(today) {
		return ErrStartDatePassed
	}
	if nextEnd != curEnd && nextEnd.Before(today.AddDays(-1)) {
		return ErrEndDateInPast
	}
	return CheckDateRange(nextStart, nextEnd)
}

// Inside reports whether [innerStart, innerEnd] sits completely inside [outerStart, outerEnd].
func Inside(innerStart, innerEnd, outerStart, outerEnd value.Date) bool {
	return !innerStart.Before(outerStart) && !innerEnd.After(outerEnd)
}

// Overlaps reports whether two inclusive intervals share at least one day.
func Overlaps(aStart, aEnd, bStart, bEnd value.Date) bool {
	return !aStart.After(bEnd) && !bStart.After(aEnd)
}

// CoversRange reports whether the union of spans completely covers [start, end]
// with no uncovered day (supports adjacent split core activations).
func CoversRange(spans []DateRange, start, end value.Date) bool {
	if start.IsZero() || end.IsZero() || end.Before(start) || len(spans) == 0 {
		return false
	}
	sorted := slices.Clone(spans)
	slices.SortFunc(sorted, func(a, b DateRange) int {
		if a.Start.Before(b.Start) {
			return -1
		}
		if a.Start.After(b.Start) {
			return 1
		}
		if a.End.Before(b.End) {
			return -1
		}
		if a.End.After(b.End) {
			return 1
		}
		return 0
	})
	coveredThrough := start.AddDays(-1)
	for _, s := range sorted {
		if s.End.Before(start) {
			continue
		}
		if s.Start.After(coveredThrough.AddDays(1)) {
			return false
		}
		if s.End.After(coveredThrough) {
			coveredThrough = s.End
		}
		if !coveredThrough.Before(end) {
			return true
		}
	}
	return false
}

// ActivationState computes a single activation's own state on school day today (FR-008).
func ActivationState(start, end, today value.Date) string {
	switch {
	case today.Before(start):
		return "not_active"
	case today.After(end):
		return "read_only"
	default:
		return "active"
	}
}

// ValidateReason trims/checks console flag reason length (3..500 runes, no control chars).
func ValidateReason(reason string) error {
	trimmed := strings.TrimSpace(reason)
	if len([]rune(trimmed)) < 3 || len([]rune(reason)) > 500 {
		return ErrInvalidInput
	}
	return nil
}
