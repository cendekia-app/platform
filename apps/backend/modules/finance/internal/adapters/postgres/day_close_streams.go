package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

// safeStreams totals the safe's fee and contribution money through a date. A
// stream the safe never held is absent.
func safeStreams(ctx context.Context, tx pgx.Tx, on value.Date) ([]domain.StreamClose, error) {
	rows, err := tx.Query(ctx, `SELECT CASE a.kind WHEN 'fee_cash' THEN 'fees' ELSE 'contributions' END,
 coalesce(sum(p.amount) FILTER (WHERE p.posted_on<$1),0)::bigint,sum(p.amount)::bigint
 FROM ledger_account a JOIN ledger_posting p ON (p.unit_id,p.account_id)=(a.unit_id,a.id)
 WHERE a.kind IN ('fee_cash','contribution_cash') AND a.holder_kind='safe' AND p.posted_on<=$1 GROUP BY a.kind ORDER BY 1 DESC`, on)
	if err != nil {
		return nil, fmt.Errorf("sum safe streams: %w", err)
	}
	streams, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (domain.StreamClose, error) {
		var s domain.StreamClose
		if err := r.Scan(&s.Stream, &s.Opening, &s.Expected); err != nil {
			return s, fmt.Errorf("scan safe stream: %w", err)
		}
		_, err := ledger.ExactSum(s.Expected, -s.Opening)
		return s, err
	})
	if err != nil {
		return nil, fmt.Errorf("sum safe streams: %w", err)
	}
	return streams, nil
}

// exactStreams refuses amounts that JSON numbers cannot carry exactly.
func exactStreams(streams []domain.StreamClose) error {
	for _, s := range streams {
		if _, err := ledger.ExactSum(s.Counted, -s.Expected); err != nil {
			return err
		}
	}
	return nil
}

// countStreams matches the treasurer's counts with what the ledger expects.
func (x *cashTx) countStreams(ctx context.Context, d *domain.DayClose, counts []domain.StreamCount) error {
	held, err := safeStreams(ctx, x.Tx, d.Date)
	if err != nil {
		return err
	}
	d.Streams, err = domain.MatchStreams(held, counts)
	return err
}

func (x *cashTx) appendStreams(ctx context.Context, d domain.DayClose) error {
	for _, s := range d.Streams {
		if _, err := x.Exec(ctx, `INSERT INTO day_close_stream(id,day_close_id,attempt,stream,opening_amount,expected_amount,counted_amount) VALUES($1,$2,$3,$4,$5,$6,$7)`,
			value.NewID(), d.ID, d.Attempts, s.Stream, s.Opening, s.Expected, s.Counted); err != nil {
			return fmt.Errorf("record stream count: %w", err)
		}
	}
	return nil
}
