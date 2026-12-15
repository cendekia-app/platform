// Package postgres is roster's PostgreSQL adapter: it implements the
// application ports with the SQL in queries.sql under row-level security.
package postgres

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"
)

// SchoolYearStore is the PostgreSQL application.SchoolYearStore.
type SchoolYearStore struct{ pool *pgxpool.Pool }

var _ application.SchoolYearStore = (*SchoolYearStore)(nil)

// NewSchoolYearStore returns a SchoolYearStore backed by roster's pool.
func NewSchoolYearStore(pool *pgxpool.Pool) *SchoolYearStore { return &SchoolYearStore{pool: pool} }

// Years implements application.SchoolYearStore.
func (s *SchoolYearStore) Years(ctx context.Context) ([]domain.SchoolYear, error) {
	var years []domain.SchoolYear
	err := s.inTx(ctx, func(q *Queries, unit value.ID) error {
		var err error
		years, err = readYears(ctx, q, unit)
		return err
	})
	return years, err
}

// Write implements application.SchoolYearStore: one transaction holding the
// unit's school-year advisory lock.
func (s *SchoolYearStore) Write(ctx context.Context, fn func(application.SchoolYearWriter) error) error {
	return s.inTx(ctx, func(q *Queries, unit value.ID) error {
		if err := q.LockSchoolYears(ctx, "roster.school_year:"+unit.String()); err != nil {
			return fmt.Errorf("lock school years: %w", err)
		}
		return fn(&writer{q: q, unit: unit})
	})
}

// inTx runs fn in a transaction scoped to the request's unit and commits when
// fn succeeds.
func (s *SchoolYearStore) inTx(ctx context.Context, fn func(*Queries, value.ID) error) error {
	scope, ok := tenancy.From(ctx)
	if !ok {
		return db.ErrNoUnit
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("roster: begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }() // a no-op after Commit
	if err := db.ScopeTx(ctx, tx); err != nil {
		return err
	}
	if err := fn(New(tx), scope.Unit); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("roster: commit: %w", mapError(err))
	}
	return nil
}

// writer is application.SchoolYearWriter inside one locked transaction.
type writer struct {
	q    *Queries
	unit value.ID
}

func (w *writer) Years(ctx context.Context) ([]domain.SchoolYear, error) {
	return readYears(ctx, w.q, w.unit)
}

func (w *writer) Insert(ctx context.Context, y domain.SchoolYear) error {
	err := w.q.InsertSchoolYear(ctx, InsertSchoolYearParams{
		ID: y.ID, Name: y.Name, StartsOn: date(y.Period.Start), EndsOn: date(y.Period.End),
		Status: string(y.Status), Version: y.Version,
	})
	if err != nil {
		return fmt.Errorf("insert school year: %w", mapError(err))
	}
	for _, sem := range y.Semesters {
		err := w.q.InsertSemester(ctx, InsertSemesterParams{
			ID: sem.ID, SchoolYearID: y.ID, Number: int16(sem.Number), //nolint:gosec // 1 or 2, checked by the domain
			StartsOn: date(sem.Period.Start), EndsOn: date(sem.Period.End), Version: sem.Version,
		})
		if err != nil {
			return fmt.Errorf("insert semester: %w", mapError(err))
		}
	}
	return nil
}

func (w *writer) UpdateYear(ctx context.Context, y domain.SchoolYear, previous int32) error {
	n, err := w.q.UpdateSchoolYear(ctx, UpdateSchoolYearParams{
		ID: y.ID, StartsOn: date(y.Period.Start), EndsOn: date(y.Period.End),
		Status: string(y.Status), Version: y.Version, Previous: previous,
	})
	if err != nil {
		return fmt.Errorf("update school year: %w", mapError(err))
	}
	if n == 0 {
		return domain.ErrVersionMismatch
	}
	return nil
}

func (w *writer) UpdateSemester(ctx context.Context, sem domain.Semester, previous int32) error {
	n, err := w.q.UpdateSemester(ctx, UpdateSemesterParams{
		ID: sem.ID, StartsOn: date(sem.Period.Start), EndsOn: date(sem.Period.End),
		Version: sem.Version, Previous: previous,
	})
	if err != nil {
		return fmt.Errorf("update semester: %w", mapError(err))
	}
	if n == 0 {
		return domain.ErrVersionMismatch
	}
	return nil
}

// created is the stored response of a create request.
type created struct {
	SchoolYearID value.ID `json:"schoolYearId"`
}

func (w *writer) Replay(ctx context.Context, key string, request []byte) (value.ID, bool, error) {
	row, err := w.q.FindKey(ctx, key)
	if errors.Is(err, pgx.ErrNoRows) {
		return value.ID{}, false, nil
	}
	if err != nil {
		return value.ID{}, false, fmt.Errorf("find idempotency key: %w", err)
	}
	hash := sha256.Sum256(request)
	if !bytes.Equal(row.RequestHash, hash[:]) {
		return value.ID{}, false, domain.ErrIdempotencyKeyReused
	}
	var c created
	if err := json.Unmarshal(row.Response, &c); err != nil {
		return value.ID{}, false, fmt.Errorf("read idempotency response: %w", err)
	}
	return c.SchoolYearID, true, nil
}

func (w *writer) Remember(ctx context.Context, key string, request []byte, id value.ID) error {
	hash := sha256.Sum256(request)
	response, err := json.Marshal(created{SchoolYearID: id})
	if err != nil {
		return fmt.Errorf("idempotency response: %w", err)
	}
	if err := w.q.SaveKey(ctx, SaveKeyParams{Key: key, RequestHash: hash[:], StatusCode: 201, Response: response}); err != nil {
		return fmt.Errorf("save idempotency key: %w", err)
	}
	return nil
}

// readYears reads the unit's years, one row per semester, newest year first.
func readYears(ctx context.Context, q *Queries, unit value.ID) ([]domain.SchoolYear, error) {
	rows, err := q.SchoolYears(ctx, unit)
	if err != nil {
		return nil, fmt.Errorf("read school years: %w", err)
	}
	years := make([]domain.SchoolYear, 0, len(rows)/2)
	for _, r := range rows {
		if len(years) == 0 || years[len(years)-1].ID != r.ID {
			years = append(years, domain.SchoolYear{
				ID: r.ID, Name: r.Name, Status: domain.Status(r.Status), Version: r.Version,
				Period: domain.Period{Start: day(r.StartsOn), End: day(r.EndsOn)},
			})
		}
		if r.Number != 1 && r.Number != 2 {
			return nil, fmt.Errorf("read school years: semester number %d", r.Number)
		}
		years[len(years)-1].Semesters[r.Number-1] = domain.Semester{
			ID: r.SemesterID, Number: int32(r.Number), Version: r.SemesterVersion,
			Period: domain.Period{Start: day(r.SemesterStartsOn), End: day(r.SemesterEndsOn)},
		}
	}
	return years, nil
}

func date(d domain.Day) pgtype.Date { return pgtype.Date{Time: d.Time(), Valid: true} }

func day(d pgtype.Date) domain.Day { return domain.DayFromTime(d.Time) }

// mapError turns the constraints that back the domain rules into their errors,
// for a writer that slips past the use case's check.
func mapError(err error) error {
	var pg *pgconn.PgError
	if !errors.As(err, &pg) || pg.Code != "23505" {
		return err
	}
	switch pg.ConstraintName {
	case "school_year_one_active":
		return domain.ErrActiveYearExists
	case "school_year_unit_id_name_key":
		return domain.ErrSchoolYearOverlap
	}
	return err
}
