package domain

import (
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var (
	ErrCircle         = errors.New("hr: circular reporting line")
	ErrPeriodConflict = errors.New("hr: overlapping periods")
)

const Superior = "superior"

type Credential struct {
	ID, Staff, SuperiorID value.ID
	Kind, LastFour        string
	StartsOn, EndsOn      value.Date
	Version               int32
	Sealed                []byte
	KeyVersion            int16
}

func (c Credential) Active(on value.Date) bool {
	return !on.Before(c.StartsOn) && (c.EndsOn.IsZero() || !on.After(c.EndsOn))
}

// SameLine reports whether old is the stored form of this reporting line, with the same superior.
func (c Credential) SameLine(old Credential) bool {
	return old.Staff == c.Staff && old.Kind == c.Kind && old.StartsOn == c.StartsOn && old.SuperiorID == c.SuperiorID
}

// Check follows each superior only through days shared by every edge so far.
// Existing lines have already passed this check under the same school lock.
func (c Credential) Check(rows []Credential) error {
	if c.StartsOn.IsZero() || (!c.EndsOn.IsZero() && c.EndsOn.Before(c.StartsOn)) {
		return &FieldError{Field: "endsOn", Message: "Tanggal selesai mendahului tanggal mulai"}
	}
	lines := map[value.ID][]Credential{}
	for _, r := range rows {
		if r.ID == c.ID || r.Kind != c.Kind {
			continue
		}
		if r.Staff == c.Staff && (r.Active(c.StartsOn) || c.Active(r.StartsOn)) {
			return ErrPeriodConflict
		}
		lines[r.Staff] = append(lines[r.Staff], r)
	}
	if c.Kind == Superior && reaches(lines, c.SuperiorID, c.Staff, c.StartsOn, c.EndsOn) {
		return ErrCircle
	}
	return nil
}

func reaches(lines map[value.ID][]Credential, from, to value.ID, first, last value.Date) bool {
	if from == to {
		return true
	}
	for _, r := range lines[from] {
		start, end := first, last
		if r.StartsOn.After(start) {
			start = r.StartsOn
		}
		if end.IsZero() || (!r.EndsOn.IsZero() && r.EndsOn.Before(end)) {
			end = r.EndsOn
		}
		if (end.IsZero() || !end.Before(start)) && reaches(lines, r.SuperiorID, to, start, end) {
			return true
		}
	}
	return false
}
