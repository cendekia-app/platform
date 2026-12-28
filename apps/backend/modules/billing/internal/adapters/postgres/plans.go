package postgres

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/domain"
)

// Plans is the PostgreSQL implementation of application.PlanRepository.
type Plans struct {
	pool    *pgxpool.Pool
	console db.ConsolePool
	audit   audit.Service
}

var _ application.PlanRepository = (*Plans)(nil)

func NewPlans(pool *pgxpool.Pool, console db.ConsolePool, auditSvc audit.Service) *Plans {
	return &Plans{pool: pool, console: console, audit: auditSvc}
}

const selectPlanCols = `id, code, name, term, rate_per_student_month, term_multiplier_bp, unit_floor_month, onboarding_fee, active, published, version`

func scanPlan(row pgx.Row) (domain.Plan, error) {
	var p domain.Plan
	err := row.Scan(
		&p.ID, &p.Code, &p.Name, &p.Term,
		&p.RatePerStudentMonth, &p.TermMultiplierBP,
		&p.UnitFloorMonth, &p.OnboardingFee, &p.Active, &p.Published, &p.Version,
	)
	if err != nil {
		return domain.Plan{}, fmt.Errorf("scan plan: %w", err)
	}
	return p, nil
}

func (r *Plans) ListPlans(ctx context.Context, cursor string, limit int) (domain.PlanPage, error) {
	var afterCode string
	if cursor != "" {
		raw, err := base64.RawURLEncoding.DecodeString(cursor)
		if err != nil || len(raw) == 0 {
			return domain.PlanPage{}, domain.ErrInvalidCursor
		}
		afterCode = string(raw)
	}
	items := make([]domain.Plan, 0, limit)
	err := inConsoleBatch(ctx, r.console, func(b *pgx.Batch) {
		var q *pgx.QueuedQuery
		if afterCode == "" {
			q = b.Queue(`SELECT `+selectPlanCols+` FROM billing.plan ORDER BY code ASC LIMIT $1`, limit+1)
		} else {
			q = b.Queue(`SELECT `+selectPlanCols+` FROM billing.plan WHERE code > $1 ORDER BY code ASC LIMIT $2`, afterCode, limit+1)
		}
		q.Query(func(rows pgx.Rows) error {
			for rows.Next() {
				p, err := scanPlan(rows)
				if err != nil {
					return err
				}
				items = append(items, p)
			}
			return rows.Err()
		})
	})
	if err != nil {
		return domain.PlanPage{}, fmt.Errorf("list plans: %w", err)
	}
	var nextCursor string
	if len(items) > limit {
		items = items[:limit]
		nextCursor = base64.RawURLEncoding.EncodeToString([]byte(items[limit-1].Code))
	}
	return domain.PlanPage{Items: items, NextCursor: nextCursor}, nil
}

func (r *Plans) GetPlanByID(ctx context.Context, id value.ID) (domain.Plan, error) {
	var p domain.Plan
	var err error
	query := func(b *pgx.Batch) {
		b.Queue(`SELECT `+selectPlanCols+` FROM billing.plan WHERE id = $1`, id).QueryRow(func(row pgx.Row) error {
			var scanErr error
			p, scanErr = scanPlan(row)
			return scanErr
		})
	}
	if tenancy.IsConsole(ctx) {
		err = inConsoleBatch(ctx, r.console, query)
	} else {
		err = db.InTenantBatch(ctx, r.pool, query)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Plan{}, domain.ErrPlanNotFound
	}
	if err != nil {
		return domain.Plan{}, fmt.Errorf("get plan by id: %w", err)
	}
	return p, nil
}

func (r *Plans) GetPlanByCode(ctx context.Context, code string) (domain.Plan, error) {
	var p domain.Plan
	var err error
	query := func(b *pgx.Batch) {
		b.Queue(`SELECT `+selectPlanCols+` FROM billing.plan WHERE code = $1`, code).QueryRow(func(row pgx.Row) error {
			var scanErr error
			p, scanErr = scanPlan(row)
			return scanErr
		})
	}
	switch {
	case tenancy.IsConsole(ctx):
		err = inConsoleBatch(ctx, r.console, query)
	case func() bool { _, ok := tenancy.From(ctx); return ok }():
		err = db.InTenantBatch(ctx, r.pool, query)
	default:
		p, err = scanPlan(r.pool.QueryRow(ctx, `SELECT `+selectPlanCols+` FROM billing.plan WHERE code = $1`, code))
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Plan{}, domain.ErrPlanNotFound
	}
	if err != nil {
		return domain.Plan{}, fmt.Errorf("get plan by code: %w", err)
	}
	return p, nil
}

const insertPlanSQL = `
INSERT INTO billing.plan (
	id, code, name, term, rate_per_student_month, term_multiplier_bp,
	unit_floor_month, onboarding_fee, active, published, version, created_by, created_at, updated_at
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $13)`

func (r *Plans) CreatePlan(ctx context.Context, plan domain.Plan, createdBy string, now time.Time, rec domain.AuditRecord) (domain.Plan, error) {
	err := inConsoleTx(ctx, r.console, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, insertPlanSQL,
			plan.ID, plan.Code, plan.Name, plan.Term,
			int64(plan.RatePerStudentMonth), plan.TermMultiplierBP,
			int64(plan.UnitFloorMonth), int64(plan.OnboardingFee),
			plan.Active, plan.Published, plan.Version, createdBy, now,
		)
		if err != nil {
			var pe *pgconn.PgError
			if errors.As(err, &pe) && pe.Code == "23505" {
				return domain.ErrPlanExists
			}
			return fmt.Errorf("insert plan: %w", err)
		}
		return recordPlatformAudit(ctx, tx, r.audit, rec)
	})
	if err != nil {
		return domain.Plan{}, err
	}
	return plan, nil
}

const updatePlanSQL = `
UPDATE billing.plan
SET name = $1, active = $2, term = $3, rate_per_student_month = $4,
    term_multiplier_bp = $5, unit_floor_month = $6, onboarding_fee = $7,
    version = $8, updated_at = $9, published = $10
WHERE id = $11 AND version = $12`

func (r *Plans) UpdatePlan(ctx context.Context, id value.ID, expectedVersion int32, next domain.Plan, now time.Time, rec domain.AuditRecord) (domain.Plan, error) {
	err := inConsoleTx(ctx, r.console, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, updatePlanSQL,
			next.Name, next.Active, next.Term,
			int64(next.RatePerStudentMonth), next.TermMultiplierBP,
			int64(next.UnitFloorMonth), int64(next.OnboardingFee),
			next.Version, now, next.Published, id, expectedVersion,
		)
		if err != nil {
			return fmt.Errorf("update plan: %w", err)
		}
		if tag.RowsAffected() == 0 {
			var curVersion int32
			if err := tx.QueryRow(ctx, `SELECT version FROM billing.plan WHERE id = $1`, id).Scan(&curVersion); err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return domain.ErrPlanNotFound
				}
				return fmt.Errorf("check plan version: %w", err)
			}
			return domain.VersionConflictError{CurrentVersion: curVersion}
		}
		return recordPlatformAudit(ctx, tx, r.audit, rec)
	})
	if err != nil {
		return domain.Plan{}, err
	}
	return next, nil
}

func recordPlatformAudit(ctx context.Context, tx pgx.Tx, svc audit.Service, rec domain.AuditRecord) error {
	if svc == nil {
		return nil
	}
	changes := make([]audit.Change, 0, len(rec.Changes))
	for _, c := range rec.Changes {
		var oldRaw, newRaw json.RawMessage
		if c.Old != nil {
			b, err := json.Marshal(c.Old)
			if err != nil {
				return fmt.Errorf("marshal audit old %s: %w", c.Field, err)
			}
			oldRaw = b
		}
		if c.New != nil {
			b, err := json.Marshal(c.New)
			if err != nil {
				return fmt.Errorf("marshal audit new %s: %w", c.Field, err)
			}
			newRaw = b
		}
		changes = append(changes, audit.Change{Field: c.Field, Old: oldRaw, New: newRaw})
	}
	if err := svc.Record(ctx, tx, audit.Entry{
		Unit:       nil, // nil writes to audit.PlatformChain (FR-026)
		Action:     rec.Action,
		TargetType: rec.TargetType,
		TargetID:   rec.TargetID,
		Changes:    changes,
	}); err != nil {
		return fmt.Errorf("record platform audit: %w", err)
	}
	return nil
}
