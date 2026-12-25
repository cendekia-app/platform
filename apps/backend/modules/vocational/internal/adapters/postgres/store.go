// Package postgres keeps internships and competency tests under the scope of the request.
package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	a "github.com/cendekia-app/platform/apps/backend/modules/vocational/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/vocational/internal/domain"
)

// Trail records a write in the caller's transaction.
type Trail interface {
	Record(ctx context.Context, tx pgx.Tx, e audit.Entry) error
}

type Store struct {
	Pool  *pgxpool.Pool
	Audit Trail
}

type session struct {
	Store
	tx db.TenantTx
}

func (s Store) Within(ctx context.Context, fn func(a.Session) error) error {
	return db.InTenantTx(ctx, s.Pool, "vocational transaction", func(tx db.TenantTx) error { return fn(session{s, tx}) })
}

func (s session) Record(ctx context.Context, c a.Change) error {
	if s.Audit == nil {
		return d.ErrUnavailable
	}
	changes, err := audit.NewValues(c.Fields)
	if err != nil {
		return db.Doing("audit vocational", err)
	}
	return db.Doing("audit vocational", s.Audit.Record(ctx, s.tx, audit.Entry{Action: c.Action, TargetType: c.Target, TargetID: c.ID, Changes: changes}))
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

// stale answers the version a row has now, after a write that met no row.
func stale(version int32, err error) error {
	if err != nil {
		return err
	}
	return &d.VersionError{Current: version}
}

const partners = `SELECT id,name,kind,address,contact,agreement,agreement_until,archived,version FROM vocational.partner WHERE unit_id=tenancy.current_unit()`

func (s session) Partners(ctx context.Context) ([]d.Partner, error) {
	return db.List(ctx, s.tx, "read partners", partners+` ORDER BY archived,lower(name),id`, nil, pgx.RowToStructByPos[d.Partner])
}

func (s session) Partner(ctx context.Context, id value.ID) (d.Partner, error) {
	return one(db.List(ctx, s.tx, "read partner", partners+` AND id=$1`, []any{id}, pgx.RowToStructByPos[d.Partner]))
}

func (s session) SavePartner(ctx context.Context, p d.Partner) error {
	sql := `UPDATE vocational.partner SET name=$2,kind=$3,address=$4,contact=$5,agreement=$6,agreement_until=$7,archived=$8,version=$9 WHERE unit_id=tenancy.current_unit() AND id=$1 AND version=$9-1`
	if p.Version == 1 {
		sql = `INSERT INTO vocational.partner(id,name,kind,address,contact,agreement,agreement_until,archived,version) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)`
	}
	n, err := s.tx.Run(ctx, "save partner", sql, p.ID, p.Name, p.Kind, p.Address, p.Contact, p.Agreement, p.AgreementUntil, p.Archived, p.Version)
	if err != nil || n > 0 {
		return refused(err, "partner_name", d.ErrNameTaken)
	}
	now, err := s.Partner(ctx, p.ID)
	return stale(now.Version, err)
}

const vacancies = `SELECT id,partner_id,title,description,how,until,closed,version FROM vocational.vacancy WHERE unit_id=tenancy.current_unit()`

func (s session) Vacancies(ctx context.Context) ([]d.Vacancy, error) {
	return db.List(ctx, s.tx, "read vacancies", vacancies+` ORDER BY closed,until DESC,id LIMIT 500`, nil, pgx.RowToStructByPos[d.Vacancy])
}

func (s session) Vacancy(ctx context.Context, id value.ID) (d.Vacancy, error) {
	return one(db.List(ctx, s.tx, "read vacancy", vacancies+` AND id=$1`, []any{id}, pgx.RowToStructByPos[d.Vacancy]))
}

func (s session) SaveVacancy(ctx context.Context, v d.Vacancy) error {
	sql, args := `UPDATE vocational.vacancy SET title=$2,description=$3,how=$4,until=$5,closed=$6,version=$7 WHERE unit_id=tenancy.current_unit() AND id=$1 AND version=$7-1`,
		[]any{v.ID, v.Title, v.Description, v.How, v.Until, v.Closed, v.Version}
	if v.Version == 1 {
		sql, args = `INSERT INTO vocational.vacancy(id,title,description,how,until,closed,version,partner_id) VALUES($1,$2,$3,$4,$5,$6,$7,$8)`, append(args, v.Partner)
	}
	n, err := s.tx.Run(ctx, "save vacancy", sql, args...)
	if err != nil || n > 0 {
		return refused(err, "vacancy_title", d.ErrNameTaken)
	}
	now, err := s.Vacancy(ctx, v.ID)
	return stale(now.Version, err)
}
