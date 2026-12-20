package domain

import (
	"errors"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var (
	// ErrUnknownSeries means the series code is not in the registry.
	ErrUnknownSeries = errors.New("setting: unknown series")
	// ErrSeriesNotFound means no series of the unit has that ID or code.
	ErrSeriesNotFound = errors.New("number series not found")
	// ErrSeriesInUse means the change would alter numbers that were already issued (FR-020).
	ErrSeriesInUse = errors.New("number series in use")
	// ErrAuditUnavailable means a change was refused because it could not be written to the audit trail.
	ErrAuditUnavailable = errors.New("audit trail unavailable")
	// ErrStaleVersion means the series changed since the caller read it.
	ErrStaleVersion = errors.New("number series version is stale")
)

// SeriesDef is a series an owner module registered at start-up; a unit's own row starts from these defaults.
type SeriesDef struct {
	Code, Title, DefaultFormat string
	DefaultReset               Reset
}

// Series is one unit's number series.
type Series struct {
	ID         value.ID
	Code       string
	Title      string
	Format     string
	Reset      Reset
	StartAt    int64
	Version    int32
	NextNumber string // what the next caller would get today, for display
}

// SeriesChange holds the fields an operator changed; nil leaves a field as it is.
type SeriesChange struct {
	Format  *string
	Reset   *Reset
	StartAt *int64
}

// Issued is one committed number.
type Issued struct {
	Seq      int64
	Number   string
	Period   string
	IssuedOn value.Date
	IssuedAt time.Time
}
