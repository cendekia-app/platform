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
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"
)

// SchoolYearStore is the PostgreSQL application.SchoolYearStore.
type SchoolYearStore struct {
	pool  *pgxpool.Pool
	trail audit.Service
}

var _ application.SchoolYearStore = (*SchoolYearStore)(nil)

// NewSchoolYearStore returns a SchoolYearStore backed by roster's pool.
// Writes fail without a trail.
func NewSchoolYearStore(pool *pgxpool.Pool, trail audit.Service) *SchoolYearStore {
	return &SchoolYearStore{pool: pool, trail: trail}
}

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
		return fn(&writer{q: q, unit: unit, trail: s.trail})
	})
}

func (s *SchoolYearStore) inTx(ctx context.Context, fn func(*Queries, value.ID) error) error {
	return inTx(ctx, s.pool, fn)
}

// inTx runs fn in a transaction scoped to the request's unit and commits when
// fn succeeds.
func inTx(ctx context.Context, pool *pgxpool.Pool, fn func(*Queries, value.ID) error) error {
	scope, ok := tenancy.From(ctx)
	if !ok {
		return db.ErrNoUnit
	}
	tx, err := pool.Begin(ctx)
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
	q     *Queries
	unit  value.ID
	trail audit.Service
}

func (w *writer) Years(ctx context.Context) ([]domain.SchoolYear, error) {
	return readYears(ctx, w.q, w.unit)
}

func (w *writer) Insert(ctx context.Context, y domain.SchoolYear) error {
	err := w.q.InsertSchoolYear(ctx, InsertSchoolYearParams{
		ID: y.ID, Name: y.Name, StartsOn: db.RequiredDate(y.Period.Start), EndsOn: db.RequiredDate(y.Period.End),
		Status: string(y.Status), Version: y.Version,
	})
	if err != nil {
		return fmt.Errorf("insert school year: %w", mapError(err))
	}
	for _, sem := range y.Semesters {
		err := w.q.InsertSemester(ctx, InsertSemesterParams{
			ID: sem.ID, SchoolYearID: y.ID, Number: int16(sem.Number), //nolint:gosec // 1 or 2, checked by the domain
			StartsOn: db.RequiredDate(sem.Period.Start), EndsOn: db.RequiredDate(sem.Period.End), Version: sem.Version,
		})
		if err != nil {
			return fmt.Errorf("insert semester: %w", mapError(err))
		}
	}
	return recordSetup(ctx, w.trail, w.q, "roster.school_year", "create", y.ID, nil, yearFields(y))
}

func (w *writer) UpdateYear(ctx context.Context, y domain.SchoolYear, previous int32) error {
	years, err := w.Years(ctx)
	if err != nil {
		return err
	}
	n, err := w.q.UpdateSchoolYear(ctx, UpdateSchoolYearParams{
		ID: y.ID, StartsOn: db.RequiredDate(y.Period.Start), EndsOn: db.RequiredDate(y.Period.End),
		Status: string(y.Status), Version: y.Version, Previous: previous,
	})
	if err != nil {
		return fmt.Errorf("update school year: %w", mapError(err))
	}
	i := slices.IndexFunc(years, func(old domain.SchoolYear) bool { return old.ID == y.ID })
	if n == 0 || i < 0 {
		return domain.ErrVersionMismatch
	}
	op := "update"
	if years[i].Status != y.Status {
		op = "activate"
	}
	return recordSetup(ctx, w.trail, w.q, "roster.school_year", op, y.ID, yearFields(years[i]), yearFields(y))
}

func (w *writer) UpdateSemester(ctx context.Context, sem domain.Semester, previous int32) error {
	years, err := w.Years(ctx)
	if err != nil {
		return err
	}
	// The school-year lock also serializes moves and new enrolments.
	var outside bool
	err = w.q.db.QueryRow(ctx, `SELECT EXISTS(SELECT FROM placement p JOIN enrolment e
 ON (e.unit_id,e.id)=(p.unit_id,p.enrolment_id)
 WHERE e.unit_id=tenancy.current_unit() AND e.semester_id=$1 AND p.effective_from NOT BETWEEN $2 AND $3)`, sem.ID, sem.Period.Start, sem.Period.End).Scan(&outside)
	if err != nil {
		return fmt.Errorf("check semester placements: %w", err)
	}
	if outside {
		return domain.ErrOutsideDates
	}
	n, err := w.q.UpdateSemester(ctx, UpdateSemesterParams{
		ID: sem.ID, StartsOn: db.RequiredDate(sem.Period.Start), EndsOn: db.RequiredDate(sem.Period.End),
		Version: sem.Version, Previous: previous,
	})
	if err != nil {
		return fmt.Errorf("update semester: %w", mapError(err))
	}
	if n == 0 {
		return domain.ErrVersionMismatch
	}
	for _, y := range years {
		for _, old := range y.Semesters {
			if old.ID == sem.ID {
				return recordSetup(ctx, w.trail, w.q, "roster.semester", "update", sem.ID, semesterFields(old), semesterFields(sem))
			}
		}
	}
	return domain.ErrNotFound
}

// created is the stored response of a create request: the year as that
// request returned it, so a replay answers the same even after the year has
// changed.
type created struct {
	ID        value.ID        `json:"id"`
	Name      string          `json:"name"`
	Status    string          `json:"status"`
	Version   int32           `json:"version"`
	StartsOn  value.Date      `json:"startsOn"`
	EndsOn    value.Date      `json:"endsOn"`
	Semesters [2]semesterJSON `json:"semesters"`
}

type semesterJSON struct {
	ID       value.ID   `json:"id"`
	Number   int32      `json:"number"`
	Version  int32      `json:"version"`
	StartsOn value.Date `json:"startsOn"`
	EndsOn   value.Date `json:"endsOn"`
}

func snapshot(y domain.SchoolYear) created {
	c := created{ID: y.ID, Name: y.Name, Status: string(y.Status), Version: y.Version,
		StartsOn: y.Period.Start, EndsOn: y.Period.End}
	for i, s := range y.Semesters {
		c.Semesters[i] = semesterJSON{ID: s.ID, Number: s.Number, Version: s.Version,
			StartsOn: s.Period.Start, EndsOn: s.Period.End}
	}
	return c
}

func (c created) year() (domain.SchoolYear, error) {
	period := func(start, end value.Date) (domain.Period, error) {
		s, err := domain.ParseDay(start, "startsOn")
		if err != nil {
			return domain.Period{}, err
		}
		e, err := domain.ParseDay(end, "endsOn")
		return domain.Period{Start: s, End: e}, err
	}
	y := domain.SchoolYear{ID: c.ID, Name: c.Name, Status: domain.Status(c.Status), Version: c.Version}
	var err error
	if y.Period, err = period(c.StartsOn, c.EndsOn); err != nil {
		return domain.SchoolYear{}, err
	}
	for i, s := range c.Semesters {
		y.Semesters[i] = domain.Semester{ID: s.ID, Number: s.Number, Version: s.Version}
		if y.Semesters[i].Period, err = period(s.StartsOn, s.EndsOn); err != nil {
			return domain.SchoolYear{}, err
		}
	}
	return y, nil
}

func (w *writer) Replay(ctx context.Context, key string, request []byte) (domain.SchoolYear, bool, error) {
	row, err := w.q.FindKey(ctx, key)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.SchoolYear{}, false, nil
	}
	if err != nil {
		return domain.SchoolYear{}, false, fmt.Errorf("find idempotency key: %w", err)
	}
	hash := sha256.Sum256(request)
	if !bytes.Equal(row.RequestHash, hash[:]) {
		return domain.SchoolYear{}, false, domain.ErrIdempotencyKeyReused
	}
	var c created
	if err := json.Unmarshal(row.Response, &c); err != nil {
		return domain.SchoolYear{}, false, fmt.Errorf("read idempotency response: %w", err)
	}
	y, err := c.year()
	if err != nil {
		return domain.SchoolYear{}, false, fmt.Errorf("read idempotency response: %w", err)
	}
	return y, true, nil
}

func (w *writer) Remember(ctx context.Context, key string, request []byte, y domain.SchoolYear) error {
	hash := sha256.Sum256(request)
	response, err := json.Marshal(snapshot(y))
	if err != nil {
		return fmt.Errorf("idempotency response: %w", err)
	}
	n, err := w.q.SaveKey(ctx, SaveKeyParams{Key: key, RequestHash: hash[:], StatusCode: 201, Response: response})
	if err != nil {
		return fmt.Errorf("save idempotency key: %w", err)
	}
	if n == 0 {
		// Replay found no live row under the same lock, so a live one here
		// means another writer got past the lock.
		return errors.New("save idempotency key: key is still live")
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
				Period: domain.Period{Start: db.ReadDate(r.StartsOn), End: db.ReadDate(r.EndsOn)},
			})
		}
		if r.Number != 1 && r.Number != 2 {
			return nil, fmt.Errorf("read school years: semester number %d", r.Number)
		}
		years[len(years)-1].Semesters[r.Number-1] = domain.Semester{
			ID: r.SemesterID, Number: int32(r.Number), Version: r.SemesterVersion,
			Period: domain.Period{Start: db.ReadDate(r.SemesterStartsOn), End: db.ReadDate(r.SemesterEndsOn)},
		}
	}
	return years, nil
}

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
	case "grade_level_name":
		return domain.ErrGradeLevelNameTaken
	}
	return err
}
