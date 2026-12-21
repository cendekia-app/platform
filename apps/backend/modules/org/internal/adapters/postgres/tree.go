// Package postgres is org's PostgreSQL adapter: it runs console tree writes
// inside db.InConsoleBatch.
package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/org/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/org/internal/domain"
)

// ConsoleRepository is the PostgreSQL application.ConsoleRepository.
type ConsoleRepository struct {
	pool *pgxpool.Pool
}

var _ application.ConsoleRepository = (*ConsoleRepository)(nil)

// NewConsoleRepository returns a ConsoleRepository backed by org's pool.
func NewConsoleRepository(pool *pgxpool.Pool) *ConsoleRepository {
	return &ConsoleRepository{pool: pool}
}

// retryOnNoRows re-runs the scoped batch with a fresh statement snapshot if a
// concurrent INSERT ... ON CONFLICT DO NOTHING lost a race before commit.
func retryOnNoRows(fn func() error) error {
	for range 3 {
		err := fn()
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
	}
	return fn()
}

// EnsureFoundation implements application.ConsoleRepository.
func (r *ConsoleRepository) EnsureFoundation(ctx context.Context, f domain.Foundation) (domain.Foundation, bool, error) {
	var row EnsureFoundationRow
	err := retryOnNoRows(func() error {
		return db.InConsoleBatch(ctx, r.pool, func(b *pgx.Batch) {
			b.Queue(ensureFoundation, f.ID, f.Name).QueryRow(func(r pgx.Row) error {
				return r.Scan(&row.ID, &row.Name, &row.Created)
			})
		})
	})
	if err != nil {
		return domain.Foundation{}, false, fmt.Errorf("ensure foundation: %w", err)
	}
	return domain.Foundation{ID: row.ID, Name: row.Name}, row.Created, nil
}

// EnsureInstitution implements application.ConsoleRepository.
func (r *ConsoleRepository) EnsureInstitution(ctx context.Context, inst domain.Institution) (domain.Institution, bool, error) {
	var row EnsureInstitutionRow
	err := retryOnNoRows(func() error {
		return db.InConsoleBatch(ctx, r.pool, func(b *pgx.Batch) {
			b.Queue(ensureInstitution, inst.ID, inst.FoundationID, inst.Name).QueryRow(func(r pgx.Row) error {
				return r.Scan(&row.ID, &row.FoundationID, &row.Name, &row.Created)
			})
		})
	})
	if err != nil {
		return domain.Institution{}, false, fmt.Errorf("ensure institution: %w", err)
	}
	return domain.Institution{ID: row.ID, FoundationID: row.FoundationID, Name: row.Name}, row.Created, nil
}

// EnsureUnit implements application.ConsoleRepository.
func (r *ConsoleRepository) EnsureUnit(ctx context.Context, u domain.Unit) (domain.Unit, bool, error) {
	var row EnsureUnitRow
	npsn := pgtype.Text{String: u.NPSN, Valid: u.NPSN != ""}
	err := retryOnNoRows(func() error {
		return db.InConsoleBatch(ctx, r.pool, func(b *pgx.Batch) {
			b.Queue(ensureUnit, u.ID, u.InstitutionID, u.Name, u.Level, npsn, pgtype.Text{String: u.Regency, Valid: u.Regency != ""}).QueryRow(func(r pgx.Row) error {
				return r.Scan(&row.ID, &row.InstitutionID, &row.Name, &row.Level, &row.Npsn, &row.Created)
			})
		})
	})
	if err != nil {
		return domain.Unit{}, false, fmt.Errorf("ensure unit: %w", err)
	}
	return domain.Unit{
		ID:            row.ID,
		InstitutionID: row.InstitutionID,
		Name:          row.Name,
		Level:         row.Level,
		NPSN:          row.Npsn.String,
	}, row.Created, nil
}

func (r *ConsoleRepository) FoundationOf(ctx context.Context, unit value.ID) (value.ID, error) {
	var id value.ID
	err := db.InConsoleBatch(ctx, r.pool, func(b *pgx.Batch) {
		b.Queue("SELECT i.foundation_id FROM org.unit u JOIN org.institution i ON i.id=u.institution_id WHERE u.id=$1", unit).QueryRow(func(row pgx.Row) error { return row.Scan(&id) })
	})
	if err != nil {
		return value.ID{}, fmt.Errorf("resolve unit foundation: %w", err)
	}
	return id, nil
}

// CheckTarget exposes only a membership decision to the console caller.
func (*ConsoleRepository) CheckTarget(ctx context.Context, tx pgx.Tx, f value.ID, u *value.ID) (bool, error) {
	if !tenancy.IsConsole(ctx) {
		return false, db.ErrNoConsole
	}
	var ok bool
	err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT FROM org.foundation f WHERE f.id=$1
 AND ($2::uuid IS NULL OR EXISTS(SELECT FROM org.unit u JOIN org.institution i ON i.id=u.institution_id
 WHERE u.id=$2 AND i.foundation_id=f.id)))`, f, u).Scan(&ok)
	if err != nil {
		return false, fmt.Errorf("check console target: %w", err)
	}
	return ok, nil
}

func (*ConsoleRepository) UnitExists(ctx context.Context, tx pgx.Tx, id value.ID) (bool, error) {
	if !tenancy.IsConsole(ctx) {
		return false, db.ErrNoConsole
	}
	var ok bool
	if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT FROM org.unit WHERE id=$1)", id).Scan(&ok); err != nil {
		return false, fmt.Errorf("check console unit: %w", err)
	}
	return ok, nil
}
