package postgres

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/domain"
)

// Tariffs is the PostgreSQL implementation of application.TariffRepository.
type Tariffs struct {
	pool    *pgxpool.Pool
	console db.ConsolePool
	audit   audit.Service
}

var _ application.TariffRepository = (*Tariffs)(nil)

func NewTariffs(pool *pgxpool.Pool, console db.ConsolePool, auditSvc audit.Service) *Tariffs {
	return &Tariffs{pool: pool, console: console, audit: auditSvc}
}

type tariffCursor struct {
	feature       domain.Feature
	effectiveFrom value.Date
	id            value.ID
}

func encodeTariffCursor(t domain.CreditTariff) string {
	raw := fmt.Sprintf("%s|%s|%s", t.Feature, t.EffectiveFrom.String(), t.ID.String())
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

func decodeTariffCursor(s string) (tariffCursor, error) {
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return tariffCursor{}, domain.ErrInvalidCursor
	}
	parts := strings.Split(string(raw), "|")
	if len(parts) != 3 {
		return tariffCursor{}, domain.ErrInvalidCursor
	}
	feat := domain.Feature(parts[0])
	if !domain.ValidFeature(feat) {
		return tariffCursor{}, domain.ErrInvalidCursor
	}
	d, err := value.ParseDate(parts[1])
	if err != nil {
		return tariffCursor{}, domain.ErrInvalidCursor
	}
	id, err := value.ParseID(parts[2])
	if err != nil {
		return tariffCursor{}, domain.ErrInvalidCursor
	}
	return tariffCursor{feature: feat, effectiveFrom: d, id: id}, nil
}

func (r *Tariffs) ListTariffs(ctx context.Context, feature domain.Feature, cursor string, limit int) (domain.CreditTariffPage, error) {
	var cur *tariffCursor
	if cursor != "" {
		parsed, err := decodeTariffCursor(cursor)
		if err != nil {
			return domain.CreditTariffPage{}, err
		}
		cur = &parsed
	}
	items := make([]domain.CreditTariff, 0, limit)
	err := inConsoleBatch(ctx, r.console, func(b *pgx.Batch) {
		var q *pgx.QueuedQuery
		switch {
		case feature != "" && cur != nil:
			q = b.Queue(`
SELECT id, feature, unit_label, unit_price, effective_from
FROM billing.credit_tariff
WHERE feature = $1
  AND (effective_from < $2 OR (effective_from = $2 AND id < $3))
ORDER BY feature ASC, effective_from DESC, id DESC
LIMIT $4`, string(feature), cur.effectiveFrom, cur.id, limit+1)
		case feature != "":
			q = b.Queue(`
SELECT id, feature, unit_label, unit_price, effective_from
FROM billing.credit_tariff
WHERE feature = $1
ORDER BY feature ASC, effective_from DESC, id DESC
LIMIT $2`, string(feature), limit+1)
		case cur != nil:
			q = b.Queue(`
SELECT id, feature, unit_label, unit_price, effective_from
FROM billing.credit_tariff
WHERE feature > $1
   OR (feature = $1 AND effective_from < $2)
   OR (feature = $1 AND effective_from = $2 AND id < $3)
ORDER BY feature ASC, effective_from DESC, id DESC
LIMIT $4`, string(cur.feature), cur.effectiveFrom, cur.id, limit+1)
		default:
			q = b.Queue(`
SELECT id, feature, unit_label, unit_price, effective_from
FROM billing.credit_tariff
ORDER BY feature ASC, effective_from DESC, id DESC
LIMIT $1`, limit+1)
		}
		q.Query(func(rows pgx.Rows) error {
			for rows.Next() {
				var t domain.CreditTariff
				if err := rows.Scan(&t.ID, &t.Feature, &t.UnitLabel, &t.UnitPrice, &t.EffectiveFrom); err != nil {
					return fmt.Errorf("scan credit tariff: %w", err)
				}
				items = append(items, t)
			}
			if err := rows.Err(); err != nil {
				return fmt.Errorf("iterate credit tariffs: %w", err)
			}
			return nil
		})
	})
	if err != nil {
		return domain.CreditTariffPage{}, fmt.Errorf("list credit tariffs: %w", err)
	}
	var nextCursor string
	if len(items) > limit {
		items = items[:limit]
		nextCursor = encodeTariffCursor(items[limit-1])
	}
	return domain.CreditTariffPage{Items: items, NextCursor: nextCursor}, nil
}

const currentTariffsSQL = `
SELECT DISTINCT ON (feature) id, feature, unit_label, unit_price, effective_from
FROM billing.credit_tariff
WHERE effective_from <= $1
ORDER BY feature ASC, effective_from DESC, id DESC`

const nextTariffsSQL = `
SELECT DISTINCT ON (feature) id, feature, unit_label, unit_price, effective_from
FROM billing.credit_tariff
WHERE effective_from > $1
ORDER BY feature ASC, effective_from ASC, id ASC`

// ListCurrentAndNext returns each service's current tariff on today and its
// earliest upcoming tariff, inside a tenant batch (FR-004, FR-024).
func (r *Tariffs) ListCurrentAndNext(ctx context.Context, today value.Date) ([]domain.ServiceTariff, error) {
	current := make(map[domain.Feature]domain.CreditTariff, len(domain.AllFeatures))
	next := make(map[domain.Feature]domain.CreditTariff, len(domain.AllFeatures))
	err := db.InTenantBatch(ctx, r.pool, func(b *pgx.Batch) {
		b.Queue(currentTariffsSQL, today).Query(func(rows pgx.Rows) error {
			for rows.Next() {
				var t domain.CreditTariff
				if err := rows.Scan(&t.ID, &t.Feature, &t.UnitLabel, &t.UnitPrice, &t.EffectiveFrom); err != nil {
					return fmt.Errorf("scan current credit tariff: %w", err)
				}
				current[t.Feature] = t
			}
			return rows.Err()
		})
		b.Queue(nextTariffsSQL, today).Query(func(rows pgx.Rows) error {
			for rows.Next() {
				var t domain.CreditTariff
				if err := rows.Scan(&t.ID, &t.Feature, &t.UnitLabel, &t.UnitPrice, &t.EffectiveFrom); err != nil {
					return fmt.Errorf("scan next credit tariff: %w", err)
				}
				next[t.Feature] = t
			}
			return rows.Err()
		})
	})
	if err != nil {
		return nil, fmt.Errorf("list current and next credit tariffs: %w", err)
	}
	return domain.AssembleServiceTariffs(current, next), nil
}

const insertTariffSQL = `
INSERT INTO billing.credit_tariff (id, feature, unit_label, unit_price, effective_from, created_by, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)`

func (r *Tariffs) CreateTariff(ctx context.Context, tariff domain.CreditTariff, createdBy string, now time.Time, rec domain.AuditRecord) (domain.CreditTariff, error) {
	err := inConsoleTx(ctx, r.console, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, insertTariffSQL,
			tariff.ID, string(tariff.Feature), tariff.UnitLabel,
			int64(tariff.UnitPrice), tariff.EffectiveFrom, createdBy, now,
		)
		if err != nil {
			var pe *pgconn.PgError
			if errors.As(err, &pe) && pe.Code == "23505" {
				return domain.ErrTariffExists
			}
			return fmt.Errorf("insert credit tariff: %w", err)
		}
		return recordPlatformAudit(ctx, tx, r.audit, rec)
	})
	if err != nil {
		return domain.CreditTariff{}, err
	}
	return tariff, nil
}
