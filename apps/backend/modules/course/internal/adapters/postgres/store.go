// Package postgres keeps courses under the scope of the request.
package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	a "github.com/cendekia-app/platform/apps/backend/modules/course/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/course/internal/domain"
)

// Trail records a write in the caller's transaction.
type Trail interface {
	Record(ctx context.Context, tx pgx.Tx, e audit.Entry) error
}

// Numbers gives the next number of a school's series in the caller's transaction.
type Numbers interface {
	NextNumber(ctx context.Context, tx pgx.Tx, series string, on value.Date) (string, error)
}

type Store struct {
	Pool    *pgxpool.Pool
	Audit   Trail
	Numbers Numbers
	Series  string // of certificates
}

type session struct {
	Store
	tx db.TenantTx
}

func (s Store) Within(ctx context.Context, fn func(a.Session) error) error {
	return db.InTenantTx(ctx, s.Pool, "course transaction", func(tx db.TenantTx) error { return fn(session{s, tx}) })
}

func (s session) Record(ctx context.Context, c a.Change) error {
	if s.Audit == nil {
		return d.ErrUnavailable
	}
	changes, err := audit.NewValues(c.Fields)
	if err != nil {
		return db.Doing("audit course", err)
	}
	return db.Doing("audit course", s.Audit.Record(ctx, s.tx, audit.Entry{Action: c.Action, TargetType: c.Target, TargetID: c.ID, Changes: changes}))
}

// one returns the only row, or ErrNotFound.
func one[T any](rows []T, err error) (T, error) {
	var none T
	if err != nil {
		return none, err
	}
	if len(rows) == 0 {
		return none, d.ErrNotFound
	}
	return rows[0], nil
}

// refused names what a unique index stands for.
func refused(err error, index string, means error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.ConstraintName == index {
		return means
	}
	return err
}

// hold lets one transaction at a time work on what key names.
func (s session) hold(ctx context.Context, key string, id value.ID) error {
	_, err := s.tx.Run(ctx, "hold "+key, `SELECT pg_advisory_xact_lock(hashtextextended('course.'||$1||':'||tenancy.current_unit()::text||':'||$2::text,0))`, key, id.String())
	return err
}

func (s session) Accreditation(ctx context.Context) (d.Accreditation, error) {
	out, err := one(db.List(ctx, s.tx, "read accreditation", `SELECT number,valid_until,version FROM course.accreditation WHERE unit_id=tenancy.current_unit()`, nil, pgx.RowToStructByPos[d.Accreditation]))
	if errors.Is(err, d.ErrNotFound) {
		return out, nil
	}
	return out, err
}

func (s session) SaveAccreditation(ctx context.Context, x d.Accreditation, by value.ID, at time.Time) error {
	n, err := s.tx.Run(ctx, "save accreditation", `INSERT INTO course.accreditation AS a(number,valid_until,version,set_by,set_at) VALUES($1,$2,$3,$4,$5)
 ON CONFLICT (unit_id) DO UPDATE SET number=$1,valid_until=$2,version=$3,set_by=$4,set_at=$5 WHERE a.version=$3-1`, x.Number, x.Until, x.Version, by, at)
	if err != nil || n > 0 {
		return err
	}
	now, err := s.Accreditation(ctx)
	if err != nil {
		return err
	}
	return &d.VersionError{Current: now.Version}
}

const programmes = `SELECT id,name,kind,materials,pass,share,credits,archived,version FROM course.programme WHERE unit_id=tenancy.current_unit()`

func (s session) Programmes(ctx context.Context) ([]d.Programme, error) {
	return db.List(ctx, s.tx, "read programmes", programmes+` ORDER BY archived,lower(name),id`, nil, pgx.RowToStructByPos[d.Programme])
}

func (s session) Programme(ctx context.Context, id value.ID) (d.Programme, error) {
	return one(db.List(ctx, s.tx, "read programme", programmes+` AND id=$1`, []any{id}, pgx.RowToStructByPos[d.Programme]))
}

func (s session) SaveProgramme(ctx context.Context, p d.Programme) error {
	sql := `UPDATE course.programme SET name=$2,kind=$3,materials=$4,pass=$5,share=$6,credits=$7,archived=$8,version=$9 WHERE unit_id=tenancy.current_unit() AND id=$1 AND version=$9-1`
	if p.Version == 1 {
		sql = `INSERT INTO course.programme(id,name,kind,materials,pass,share,credits,archived,version) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)`
	}
	n, err := s.tx.Run(ctx, "save programme", sql, p.ID, p.Name, p.Kind, p.Materials, p.Pass, p.Share, p.Credits, p.Archived, p.Version)
	if err != nil || n > 0 {
		return refused(err, "programme_name", d.ErrNameTaken)
	}
	now, err := s.Programme(ctx, p.ID)
	if err != nil {
		return err
	}
	return &d.VersionError{Current: now.Version}
}

func (s session) HoldProgramme(ctx context.Context, id value.ID) error {
	return s.hold(ctx, "programme", id)
}
