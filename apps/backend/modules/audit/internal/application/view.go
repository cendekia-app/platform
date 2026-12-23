package application

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var (
	// ErrPeriod means a period ends before it starts.
	ErrPeriod = errors.New("audit: period ends before it starts")
	// ErrCursor means a page marker names no record the caller may read.
	ErrCursor = errors.New("audit: unknown page cursor")
	// ErrMissing means the caller may read no such entry.
	ErrMissing = errors.New("audit: entry not found")
	// ErrUnlogged means the read could not be logged, so nothing may be shown (FR-011).
	ErrUnlogged = errors.New("audit: read not logged")
)

// Filter narrows a list of entries or reads. Zero fields do not narrow.
type Filter struct {
	From, Until        *time.Time // Until is exclusive
	Actor              string
	Action, TargetType string
	Target, Cursor     *value.ID
	Limit              int32
}

// Period sets the filter to whole school days, both ends included.
func (f *Filter) Period(from, to string) error {
	if from != "" {
		day, err := value.ParseDate(from)
		if err != nil {
			return ErrPeriod
		}
		start := day.MidnightUTC().Add(-jakartaOffset)
		f.From = &start
	}
	if to != "" {
		day, err := value.ParseDate(to)
		if err != nil {
			return ErrPeriod
		}
		end := day.AddDays(1).MidnightUTC().Add(-jakartaOffset)
		f.Until = &end
	}
	if f.From != nil && f.Until != nil && !f.From.Before(*f.Until) {
		return ErrPeriod
	}
	return nil
}

// jakartaOffset is how far school days (Asia/Jakarta, no daylight saving) run ahead of UTC.
const jakartaOffset = 7 * time.Hour

// Entry is one stored audit entry as a viewer reads it.
type Entry struct {
	ID, Unit                       value.ID
	Seq                            int64
	OccurredAt                     time.Time
	Kind, Subject, Role, IP, Agent string
	Action, TargetType             string
	Target                         value.ID
	Changes                        json.RawMessage
	Note, Hash                     string
}

// SensitiveRead is one logged read as a principal sees it.
type SensitiveRead struct {
	ID                             value.ID
	OccurredAt                     time.Time
	Kind, Subject, Role, IP        string
	Operation, Purpose, TargetType string
	TargetCount                    int32
	Targets                        []value.ID
}

// Break is one mismatch the nightly verification found in a chain.
type Break struct {
	ID, Unit   value.ID
	Kind       string
	Seq        *int64
	Day        value.Date
	DetectedAt time.Time
	Resolved   bool
}

// Status is the health of one unit's chain. Verified and Digest are nil until the nightly jobs have run.
type Status struct {
	Count    int64
	Verified *time.Time
	Digest   *value.Date
	Breaks   []Break // unresolved, newest first
}
