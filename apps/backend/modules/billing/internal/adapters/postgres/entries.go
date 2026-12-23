// Package postgres persists credit movements in the caller's tenancy scope.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/domain"
)

type Entries struct{ pool *pgxpool.Pool }

func NewEntries(pool *pgxpool.Pool) *Entries { return &Entries{pool: pool} }

// A second statement in the same batch sees the winner after a concurrent
// ON CONFLICT wait, even if the INSERT's snapshot predated that commit.
const reserveSQL = `
INSERT INTO billing.credit_entry (id, wallet_id, kind, feature, tariff_id, quantity, amount, source, source_ref, created_by, created_at)
SELECT $1, w.id, 'reserve', t.feature, t.id, $2::int, t.unit_price * $2::int, $3, $4, $5, $6
FROM billing.credit_wallet w CROSS JOIN billing.credit_tariff t
WHERE t.feature = $7 AND t.effective_from <= ($6::timestamptz AT TIME ZONE 'Asia/Jakarta')::date
  AND NOT EXISTS (SELECT 1 FROM billing.credit_entry WHERE wallet_id = w.id AND kind = 'reserve'
      AND unit_id = tenancy.current_unit() AND source = $3 AND source_ref = $4)
ORDER BY t.effective_from DESC LIMIT 1
ON CONFLICT (wallet_id, kind, unit_id, source, source_ref) DO NOTHING`

const reservationSQL = `
SELECT id, feature, quantity, amount FROM billing.credit_entry
WHERE kind = 'reserve' AND source = $1 AND source_ref = $2 AND unit_id = tenancy.current_unit()`

// publishLowCreditIfCrossedSQL flips low_alerted and writes one billing.credit_low
// outbox row inside the same transaction when available drops below low_balance_alert (FR-020).
const publishLowCreditIfCrossedSQL = `
WITH crossed AS (
	UPDATE billing.credit_wallet
	SET low_alerted = true
	WHERE foundation_id = tenancy.current_foundation()
	  AND low_balance_alert > 0
	  AND (balance - reserved) < low_balance_alert
	  AND NOT low_alerted
	RETURNING foundation_id, (balance - reserved) AS available, low_balance_alert
)
INSERT INTO billing.outbox (id, name, unit_id, occurred_at, payload)
SELECT $1, 'billing.credit_low', tenancy.current_unit(), $2,
       jsonb_build_object('foundation_id', foundation_id, 'available', available, 'threshold', low_balance_alert)
FROM crossed`

func (e *Entries) Reserve(ctx context.Context, feature domain.Feature, source, ref string, quantity int32, now time.Time) (domain.Reservation, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || !scope.Write || scope.Foundation == (value.ID{}) {
		return domain.Reservation{}, tenancy.ErrForbidden
	}
	var r domain.Reservation
	var priced bool
	err := db.InTenantBatch(ctx, e.pool, func(b *pgx.Batch) {
		b.Queue(reserveSQL, value.NewID(), quantity, source, ref, scope.Subject, now, feature)
		b.Queue(publishLowCreditIfCrossedSQL, value.NewID(), now)
		b.Queue(`SELECT EXISTS (SELECT FROM billing.credit_tariff WHERE feature=$1 AND effective_from <= ($2::timestamptz AT TIME ZONE 'Asia/Jakarta')::date)`, feature, now).QueryRow(func(row pgx.Row) error { return row.Scan(&priced) })
		b.Queue(reservationSQL, source, ref).QueryRow(func(row pgx.Row) error {
			return row.Scan(&r.ID, &r.Feature, &r.Quantity, &r.Amount)
		})
	})
	var pe *pgconn.PgError
	switch {
	case err == nil:
		return r, nil
	case errors.Is(err, pgx.ErrNoRows) && !priced:
		return domain.Reservation{}, domain.ErrServiceUnavailable
	case errors.Is(err, pgx.ErrNoRows), errors.As(err, &pe) && (pe.ConstraintName == "wallet_available" || pe.Code == "22003"):
		return domain.Reservation{}, domain.ErrInsufficientCredit
	default:
		return domain.Reservation{}, fmt.Errorf("reserve credits: %w", err)
	}
}

const settleSQL = `
INSERT INTO billing.credit_entry (id, wallet_id, kind, feature, tariff_id, quantity, amount, reservation_id,
                          source, source_ref, evidence_ref, created_by, created_at)
SELECT $1, r.wallet_id, $2, r.feature, r.tariff_id, $3::int, t.unit_price * $3::int, r.id,
       'billing.settlement', r.id::text, $4, $5, $6
FROM billing.credit_entry r JOIN billing.credit_tariff t ON t.id = r.tariff_id
WHERE r.id = $7 AND r.kind = 'reserve' AND r.quantity >= $3 AND r.unit_id = tenancy.current_unit()
ON CONFLICT DO NOTHING`

const settlementSQL = `
SELECT id, reservation_id, kind, quantity, amount, evidence_ref FROM billing.credit_entry
WHERE reservation_id = $1 AND kind IN ('consume','release')`

func (e *Entries) Settle(ctx context.Context, id value.ID, kind domain.SettlementKind, quantity int32, evidence string, now time.Time) (domain.Settlement, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || !scope.Write || scope.Foundation == (value.ID{}) {
		return domain.Settlement{}, tenancy.ErrForbidden
	}
	var s domain.Settlement
	var exists bool
	err := db.InTenantBatch(ctx, e.pool, func(b *pgx.Batch) {
		b.Queue(settleSQL, value.NewID(), kind, quantity, evidence, scope.Subject, now, id)
		b.Queue(publishLowCreditIfCrossedSQL, value.NewID(), now)
		b.Queue(`SELECT EXISTS (SELECT FROM billing.credit_entry WHERE id=$1 AND kind='reserve')`, id).QueryRow(func(row pgx.Row) error { return row.Scan(&exists) })
		b.Queue(settlementSQL, id).QueryRow(func(row pgx.Row) error {
			return row.Scan(&s.ID, &s.Reservation, &s.Kind, &s.Quantity, &s.Amount, &s.EvidenceRef)
		})
	})
	if errors.Is(err, pgx.ErrNoRows) {
		if exists {
			return domain.Settlement{}, domain.ErrOverConsume
		}
		return domain.Settlement{}, domain.ErrReservationNotFound
	}
	if err != nil {
		return domain.Settlement{}, fmt.Errorf("settle credits: %w", err)
	}
	return s, nil
}
