package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/domain"
)

// CreditReads is the PostgreSQL implementation of application.CreditReadRepository.
// Every query runs inside db.InTenantBatch and relies on RLS for foundation and
// readable-unit isolation.
type CreditReads struct {
	pool *pgxpool.Pool
}

var _ application.CreditReadRepository = (*CreditReads)(nil)

func NewCreditReads(pool *pgxpool.Pool) *CreditReads {
	return &CreditReads{pool: pool}
}

// GetTenantBalance reads the caller foundation's wallet, returning zero balance
// when no wallet exists yet (FR-021).
func (r *CreditReads) GetTenantBalance(ctx context.Context) (domain.CreditBalance, error) {
	var bal domain.CreditBalance
	err := db.InTenantBatch(ctx, r.pool, func(b *pgx.Batch) {
		b.Queue(`SELECT balance, reserved, low_balance_alert, version FROM credit_wallet`).
			QueryRow(func(row pgx.Row) error {
				return row.Scan(&bal.Balance, &bal.Reserved, &bal.LowBalanceAlert, &bal.Version)
			})
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ZeroBalance(), nil
	}
	if err != nil {
		return domain.CreditBalance{}, fmt.Errorf("get tenant credit balance: %w", err)
	}
	bal.Available = bal.Balance - bal.Reserved
	bal.Low = bal.LowBalanceAlert > 0 && bal.Available < bal.LowBalanceAlert
	return bal, nil
}

// ListTenantEntries lists credit entries newest first, then ID, with optional
// filters; RLS restricts spending rows to tenancy.readable_units() (FR-022).
func (r *CreditReads) ListTenantEntries(ctx context.Context, filter domain.CreditEntryFilter, cursor string, limit int) (domain.CreditEntryPage, error) {
	var cur *timeIDCursor
	if cursor != "" {
		parsed, err := decodeTimeIDCursor(cursor)
		if err != nil {
			return domain.CreditEntryPage{}, err
		}
		cur = &parsed
	}
	items := make([]domain.CreditEntry, 0, limit)
	err := db.InTenantBatch(ctx, r.pool, func(b *pgx.Batch) {
		var sb strings.Builder
		sb.WriteString(`
SELECT id, foundation_id, wallet_id, unit_id, kind, feature, quantity, amount, reservation_id, source, source_ref, reason, created_at
FROM credit_entry
WHERE true`)
		var args []any
		if filter.Feature != "" {
			args = append(args, string(filter.Feature))
			fmt.Fprintf(&sb, " AND feature = $%d", len(args))
		}
		if filter.Kind != "" {
			args = append(args, filter.Kind)
			fmt.Fprintf(&sb, " AND kind = $%d", len(args))
		}
		if filter.From != nil {
			args = append(args, *filter.From)
			fmt.Fprintf(&sb, " AND created_at >= ($%d::date::timestamp AT TIME ZONE 'Asia/Jakarta')", len(args))
		}
		if filter.To != nil {
			args = append(args, *filter.To)
			fmt.Fprintf(&sb, " AND created_at < (($%d::date + 1)::timestamp AT TIME ZONE 'Asia/Jakarta')", len(args))
		}
		if cur != nil {
			args = append(args, cur.ts, cur.id)
			fmt.Fprintf(&sb, " AND (created_at < $%d OR (created_at = $%d AND id < $%d))", len(args)-1, len(args)-1, len(args))
		}
		args = append(args, limit+1)
		fmt.Fprintf(&sb, " ORDER BY created_at DESC, id DESC LIMIT $%d", len(args))

		b.Queue(sb.String(), args...).Query(func(rows pgx.Rows) error {
			for rows.Next() {
				e, err := scanCreditEntry(rows)
				if err != nil {
					return err
				}
				items = append(items, e)
			}
			return rows.Err()
		})
	})
	if err != nil {
		return domain.CreditEntryPage{}, fmt.Errorf("list tenant credit entries: %w", err)
	}
	var nextCursor string
	if len(items) > limit {
		items = items[:limit]
		last := items[limit-1]
		nextCursor = encodeTimeIDCursor(last.CreatedAt, last.ID)
	}
	return domain.CreditEntryPage{Items: items, NextCursor: nextCursor}, nil
}

const tenantUsageSQL = `
SELECT feature, unit_id, COALESCE(SUM(quantity), 0)::bigint AS quantity, COALESCE(SUM(amount), 0)::bigint AS amount
FROM credit_entry
WHERE kind = 'consume'
  AND created_at >= ($1::date::timestamp AT TIME ZONE 'Asia/Jakarta')
  AND created_at < ($2::date::timestamp AT TIME ZONE 'Asia/Jakarta')
GROUP BY feature, unit_id
ORDER BY feature ASC, unit_id ASC`

// ListTenantUsage aggregates consumed credits per service and readable unit
// within [from, to) in Asia/Jakarta (FR-023, AC-012, AC-016).
func (r *CreditReads) ListTenantUsage(ctx context.Context, from, to value.Date) ([]domain.UsageRow, error) {
	var rows []domain.UsageRow
	err := db.InTenantBatch(ctx, r.pool, func(b *pgx.Batch) {
		b.Queue(tenantUsageSQL, from, to).Query(func(pgRows pgx.Rows) error {
			for pgRows.Next() {
				var row domain.UsageRow
				if err := pgRows.Scan(&row.Feature, &row.UnitID, &row.Quantity, &row.Amount); err != nil {
					return fmt.Errorf("scan credit usage: %w", err)
				}
				rows = append(rows, row)
			}
			return pgRows.Err()
		})
	})
	if err != nil {
		return nil, fmt.Errorf("list tenant credit usage: %w", err)
	}
	return rows, nil
}
