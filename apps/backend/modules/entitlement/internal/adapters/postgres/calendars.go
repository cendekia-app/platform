// Package postgres stores activation calendars and quota checks under RLS.
package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/flag"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement/internal/domain"
)

type ActiveUnit struct {
	Unit, Foundation value.ID
}

func ActiveUnits(ctx context.Context, pool db.ConsolePool, module string, on value.Date) ([]ActiveUnit, error) {
	var units []ActiveUnit
	err := db.InConsoleBatch(tenancy.WithConsole(ctx), pool.Pool, func(b *pgx.Batch) {
		b.Queue(`SELECT DISTINCT a.unit_id,g.foundation_id
 FROM entitlement.activation a JOIN entitlement.agreement g ON g.id=a.agreement_id
 WHERE a.module=$1 AND $2 BETWEEN a.starts_on AND a.ends_on
 AND a.starts_on>=g.starts_on AND a.ends_on<=g.ends_on ORDER BY a.unit_id`, module, on).Query(func(rows pgx.Rows) error {
			var err error
			units, err = pgx.CollectRows(rows, pgx.RowToStructByPos[ActiveUnit])
			return db.Doing("read active units", err)
		})
	})
	return units, db.Doing("list active units", err)
}

type Store struct {
	pool  *pgxpool.Pool
	flags *flag.Store
}

func New(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

// WithFlags attaches the shared flag.Store for unit flag listings.
func (s *Store) WithFlags(f *flag.Store) { s.flags = f }

func (s *Store) Load(ctx context.Context) ([]application.Activation, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || scope.Unit == (value.ID{}) {
		return nil, tenancy.ErrForbidden
	}
	var result []application.Activation
	load := func(conn db.Batcher) error {
		return db.InTenantBatch(tenancy.With(ctx, scope), conn, func(b *pgx.Batch) {
			b.Queue(`SELECT a.id, g.id, g.foundation_id, a.module, a.starts_on, a.ends_on, g.student_quota
FROM activation a JOIN agreement g ON g.id=a.agreement_id
WHERE a.unit_id = tenancy.current_unit()
 AND a.starts_on >= g.starts_on AND a.ends_on <= g.ends_on`).Query(func(rows pgx.Rows) error {
				var err error
				result, err = pgx.CollectRows(rows, pgx.RowToStructByPos[application.Activation])
				if err != nil {
					return fmt.Errorf("load activation calendar: %w", err)
				}
				return nil
			})
		})
	}
	if scope.Write {
		err := load(s.pool)
		return result, err
	}
	// Bind current_unit only inside a transaction that PostgreSQL forbids from writing.
	err := pgx.BeginTxFunc(ctx, s.pool, pgx.TxOptions{AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		scope.Write = true
		return load(tx)
	})
	if err != nil {
		return nil, fmt.Errorf("read activation calendar: %w", err)
	}
	return result, nil
}

func (s *Store) Record(ctx context.Context, id value.ID, active, adding int32, allowed bool) error {
	return db.InTenantBatch(ctx, s.pool, func(b *pgx.Batch) {
		b.Queue(`INSERT INTO quota_check(id,agreement_id,active_count,adding,allowed) VALUES ($1,$2,$3,$4,$5)`, value.NewID(), id, active, adding, allowed)
	})
}

func (s *Store) Cap(ctx context.Context, foundation value.ID, on value.Date) (int32, error) {
	var limit int32
	err := db.InTenantBatch(ctx, s.pool, func(b *pgx.Batch) {
		b.Queue(`SELECT student_quota FROM agreement WHERE foundation_id=$1 AND $2 BETWEEN starts_on AND ends_on`, foundation, on).QueryRow(func(row pgx.Row) error {
			if err := row.Scan(&limit); err != nil {
				return fmt.Errorf("read student cap: %w", err)
			}
			return nil
		})
	})
	return limit, err
}

// CurrentAgreement returns today's agreement covering the unit's foundation
// together with the unit's most recent quota check, or domain.ErrNoAgreement.
func (s *Store) CurrentAgreement(ctx context.Context, on value.Date) (application.CurrentAgreementView, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || scope.Unit == (value.ID{}) {
		return application.CurrentAgreementView{}, tenancy.ErrForbidden
	}
	var view application.CurrentAgreementView
	var found bool
	read := func(conn db.Batcher) error {
		return db.InTenantBatch(tenancy.With(ctx, scope), conn, func(b *pgx.Batch) {
			b.Queue(`
				SELECT id, reference, plan_code, starts_on, ends_on, student_quota
				FROM agreement
				WHERE ($1::uuid IS NULL OR foundation_id = $1::uuid)
				  AND $2::date BETWEEN starts_on AND ends_on
				ORDER BY starts_on DESC, id ASC
				LIMIT 1`, nullableID(scope.Foundation), on).QueryRow(func(row pgx.Row) error {
				err := row.Scan(&view.AgreementID, &view.Reference, &view.PlanCode, &view.StartsOn, &view.EndsOn, &view.StudentQuota)
				if errors.Is(err, pgx.ErrNoRows) {
					return nil
				}
				if err != nil {
					return fmt.Errorf("read current agreement: %w", err)
				}
				found = true
				return nil
			})
			b.Queue(`
				SELECT active_count, checked_at
				FROM quota_check
				WHERE unit_id = $1
				ORDER BY checked_at DESC, id DESC
				LIMIT 1`, scope.Unit).QueryRow(func(row pgx.Row) error {
				err := row.Scan(&view.ActiveCount, &view.CountedAt)
				if errors.Is(err, pgx.ErrNoRows) {
					return nil
				}
				if err != nil {
					return fmt.Errorf("read latest quota check: %w", err)
				}
				view.CountedAt = view.CountedAt.UTC()
				view.HasCheck = true
				return nil
			})
		})
	}
	var err error
	if scope.Write {
		err = read(s.pool)
	} else {
		err = pgx.BeginTxFunc(ctx, s.pool, pgx.TxOptions{AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
			scope.Write = true
			return read(tx)
		})
	}
	if err != nil {
		return application.CurrentAgreementView{}, fmt.Errorf("read current agreement: %w", err)
	}
	if !found {
		return application.CurrentAgreementView{}, domain.ErrNoAgreement
	}
	return view, nil
}

// EffectiveFlags evaluates declared client flags for unit through the shared flag.Store.
func (s *Store) EffectiveFlags(ctx context.Context, unit value.ID, defs []flag.Definition) (map[string]bool, error) {
	if s.flags == nil {
		return nil, domain.ErrUnavailable
	}
	return s.flags.EffectiveForUnit(ctx, unit, defs)
}

func nullableID(id value.ID) any {
	if id == (value.ID{}) {
		return nil
	}
	return id
}

// Seed installs the synthetic agreement once. A rerun never extends an expired grant.
func (s *Store) Seed(ctx context.Context, foundation, unit value.ID, allow func(context.Context, pgx.Tx, string, value.ID, value.Date) error) error {
	start, err := value.ParseDate("2026-12-15")
	if err != nil {
		return err
	}
	keys := []string{"core", "finance"}
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := db.InConsoleBatch(ctx, tx, func(*pgx.Batch) {}); err != nil {
			return err
		}
		for _, key := range keys {
			if err := allow(ctx, tx, key, unit, start); err != nil {
				return err
			}
		}
		return db.InConsoleBatch(ctx, tx, func(b *pgx.Batch) {
			b.Queue(`INSERT INTO agreement(id,foundation_id,reference,plan_code,student_quota,starts_on,ends_on,created_by)
SELECT $1,$2,'PKS/CDK/2026/001','core_finance',1000,'2026-12-15','2027-12-14','seeder'
WHERE NOT EXISTS (SELECT 1 FROM agreement WHERE foundation_id=$2 AND ends_on>='2026-12-15' AND starts_on<='2027-12-14')
ON CONFLICT (foundation_id, starts_on) DO NOTHING`, value.NewID(), foundation)
			b.Queue(`SELECT EXISTS(SELECT 1 FROM agreement WHERE foundation_id=$1 AND starts_on='2026-12-15' AND created_by='seeder')`, foundation).QueryRow(func(row pgx.Row) error {
				var seeded bool
				if err := row.Scan(&seeded); err != nil {
					return fmt.Errorf("verify seed agreement: %w", err)
				}
				if !seeded {
					return errors.New("seed agreement conflicts with existing agreement")
				}
				return nil
			})
			for _, key := range keys {
				b.Queue(`INSERT INTO activation(id,agreement_id,unit_id,module,starts_on,ends_on,created_by)
SELECT $1,id,$2,$3,starts_on,ends_on,'seeder' FROM agreement
WHERE foundation_id=$4 AND starts_on='2026-12-15' AND created_by='seeder'
ON CONFLICT (unit_id,module,starts_on) DO NOTHING`, value.NewID(), unit, key, foundation)
			}
		})
	})
	if err != nil {
		return fmt.Errorf("seed activations: %w", err)
	}
	return nil
}
