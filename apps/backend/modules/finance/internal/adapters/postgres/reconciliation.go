package postgres

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

// LatestReconciliation only reads counts, within a single resolved unit.
func (r *SavingsRepository) LatestReconciliation(ctx context.Context) (domain.Reconciliation, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || scope.Unit == (value.ID{}) || len(scope.Units) > 0 {
		return domain.Reconciliation{}, domain.ErrForbidden
	}
	var v domain.Reconciliation
	err := db.InTenantBatch(ctx, r.pool, func(b *pgx.Batch) {
		b.Queue(`SELECT run_id,started_at,finished_at,status,journals_checked,accounts_checked,postings_checked,difference_count
 FROM ledger_reconciliation ORDER BY started_at DESC,id DESC LIMIT 1`).QueryRow(func(row pgx.Row) error {
			err := row.Scan(&v.RunID, &v.StartedAt, &v.FinishedAt, &v.Status, &v.Journals, &v.Accounts, &v.Postings, &v.Count)
			if errors.Is(err, pgx.ErrNoRows) {
				v.Status = "never_run"
				return nil
			}
			if err != nil {
				return fmt.Errorf("scan latest reconciliation: %w", err)
			}
			return nil
		})
	})
	if err != nil {
		return v, fmt.Errorf("latest reconciliation: %w", err)
	}
	return v, nil
}

const runFilter = ` FROM finance.ledger_reconciliation WHERE ($1::uuid IS NULL OR unit_id=$1) AND ($2::text='' OR status=$2)`

func runCursor(id value.ID, unit, status string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(id.String() + "/" + unit + "/" + status))
}

// ReconciliationRuns validates the anchor against immutable rows and audits even empty pages.
func (r *SavingsRepository) ReconciliationRuns(ctx context.Context, unit, status string, limit int32, cursor string) ([]domain.Reconciliation, *string, error) {
	if tenancy.HasTenantOrigin(ctx) {
		return nil, nil, domain.ErrForbidden
	}
	if r.Console.Pool == nil || r.Audit == nil {
		return nil, nil, domain.ErrUnavailable
	}
	if limit < 1 || limit > 200 {
		return nil, nil, domain.ErrCursor
	}
	var filter *value.ID
	if unit != "" {
		id, err := value.ParseID(unit)
		if err != nil {
			return nil, nil, domain.ErrCursor
		}
		filter = &id
	}
	var items []domain.Reconciliation
	var next *string
	err := db.InConsoleTx(ctx, r.Console.Pool, func(tx pgx.Tx) error {
		anchor, id, err := resolveAnchor(ctx, tx, cursor, unit, status, filter)
		if err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT id,unit_id,started_at,finished_at,status,journals_checked,accounts_checked,postings_checked,difference_count,failure_reason,differences`+runFilter+
			` AND ($3::timestamptz IS NULL OR (started_at,id)<($3,$4)) ORDER BY started_at DESC,id DESC LIMIT $5`, filter, status, anchor, id, limit+1)
		if err != nil {
			return fmt.Errorf("list runs: %w", err)
		}
		items, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Reconciliation, error) {
			var v domain.Reconciliation
			return v, row.Scan(&v.ID, &v.UnitID, &v.StartedAt, &v.FinishedAt, &v.Status, &v.Journals, &v.Accounts, &v.Postings, &v.Count, &v.Failure, &v.Differences)
		})
		if err != nil {
			return fmt.Errorf("read runs: %w", err)
		}
		if len(items) > int(limit) {
			items = items[:limit]
			token := runCursor(items[limit-1].ID, unit, status)
			next = &token
		}
		if err := r.checkDifferences(ctx, tx, items); err != nil {
			return err
		}
		if err := r.Audit.Record(ctx, tx, audit.Entry{Action: "finance.reconciliation_run.read", TargetType: "finance.reconciliation_run", TargetID: value.NewID(), Note: fmt.Sprintf("unitId=%s status=%s cursor=%s", unit, status, cursor)}); err != nil {
			return fmt.Errorf("audit reconciliation page: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, nil, fmt.Errorf("console reconciliation: %w", err)
	}
	return items, next, nil
}

func resolveAnchor(ctx context.Context, tx pgx.Tx, cursor, unit, status string, filter *value.ID) (*time.Time, value.ID, error) {
	var anchor *time.Time
	var id value.ID
	if cursor != "" {
		raw, err := base64.RawURLEncoding.Strict().DecodeString(cursor)
		if err != nil || len(raw) < 36 {
			return nil, id, domain.ErrCursor
		}
		id, err = value.ParseID(string(raw[:36]))
		if err != nil || cursor != runCursor(id, unit, status) {
			return nil, id, domain.ErrCursor
		}
		err = tx.QueryRow(ctx, "SELECT started_at"+runFilter+" AND id=$3", filter, status, id).Scan(&anchor)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, id, domain.ErrCursor
		}
		if err != nil {
			return nil, id, fmt.Errorf("find reconciliation anchor: %w", err)
		}
	}
	return anchor, id, nil
}

func (r *SavingsRepository) checkDifferences(ctx context.Context, tx pgx.Tx, items []domain.Reconciliation) error {
	for _, v := range items {
		count := 0
		for i, d := range v.Differences {
			if _, err := ledger.ExactSum(d.Actual, -d.Expected); err != nil {
				v.Differences[i].AmountOutOfRange = true
				count++
			}
		}
		if count > 0 {
			entry := audit.Entry{Action: "finance.reconciliation_run.read", TargetType: "finance.reconciliation_run", TargetID: v.ID, Note: fmt.Sprintf("unitId=%s amountOutOfRange=%d", v.UnitID, count)}
			if err := r.Audit.Record(ctx, tx, entry); err != nil {
				return fmt.Errorf("audit out-of-range differences: %w", err)
			}
		}
	}
	return nil
}
