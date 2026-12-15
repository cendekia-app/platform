// Package application holds roster's use cases, one file per area. A use case
// takes domain values, applies the domain rules and persists through the ports
// declared here, which module.go binds to the adapters. It imports no HTTP or
// database package, so it is unit tested with in-memory fakes.
package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"
)

// SchoolYearStore persists school years and their semesters in the caller's
// unit. Tests use an in-memory fake.
type SchoolYearStore interface {
	// Years returns every school year of the unit with its semesters, newest
	// start first. A unit has one year a year, so the list stays short.
	Years(ctx context.Context) ([]domain.SchoolYear, error)
	// Write runs fn in one transaction that holds the unit's school-year lock,
	// so two writers never check overlap or the active year against the same
	// stale state. fn's error rolls the transaction back.
	Write(ctx context.Context, fn func(SchoolYearWriter) error) error
}

// SchoolYearWriter is the store inside SchoolYearStore.Write.
type SchoolYearWriter interface {
	// Years is SchoolYearStore.Years, read after the lock.
	Years(ctx context.Context) ([]domain.SchoolYear, error)
	// Insert stores a new year and both semesters.
	Insert(ctx context.Context, y domain.SchoolYear) error
	// UpdateYear stores the year's dates, status and version, if the stored
	// version is still previous.
	UpdateYear(ctx context.Context, y domain.SchoolYear, previous int32) error
	// UpdateSemester stores one semester's dates and version, if the stored
	// version is still previous.
	UpdateSemester(ctx context.Context, s domain.Semester, previous int32) error
	// Replay returns the school year an earlier request with key created, as
	// that request returned it, not as it stands now. found is false for a new
	// key; ErrIdempotencyKeyReused means the key belongs to a different request.
	Replay(ctx context.Context, key string, request []byte) (created domain.SchoolYear, found bool, err error)
	// Remember records that key created y, keeping y as the response to replay.
	Remember(ctx context.Context, key string, request []byte, y domain.SchoolYear) error
}
