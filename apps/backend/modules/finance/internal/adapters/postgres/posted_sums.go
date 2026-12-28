package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// PostedSum is what one source posted on a day to one kind of account.
type PostedSum struct {
	Day       value.Date
	Source    ledger.Source
	Kind      ledger.Kind
	Amount    value.Rupiah
	MovesCash bool
}

var cashKinds = []string{
	string(ledger.KindCustodyCash), string(ledger.KindBank), string(ledger.KindFeeCash), string(ledger.KindFeeBank),
	string(ledger.KindContributionCash), string(ledger.KindContributionBank),
}

const postedSums = `WITH line AS (
  SELECT p.journal_id, p.posted_on, a.kind, p.amount, bool_or(a.kind = ANY($3)) OVER (PARTITION BY p.journal_id) AS moves_cash
  FROM finance.ledger_posting p JOIN finance.ledger_account a ON (a.unit_id, a.id) = (p.unit_id, p.account_id)
  WHERE p.unit_id = ` + db.ReadableUnit + ` AND p.posted_on <= $2)
SELECT greatest(line.posted_on, $1::date - 1) AS day, coalesce(first.source, j.source) AS source, line.kind, sum(line.amount)::bigint, line.moves_cash
FROM line JOIN finance.ledger_journal j ON j.id = line.journal_id
LEFT JOIN finance.ledger_journal first ON (first.unit_id, first.id) = (j.unit_id, j.reversal_of)
GROUP BY 1, 2, 3, 5 ORDER BY 1, 2, 3, 5`

// PostedSums sums the unit's postings up to to. Everything before from stands on the day before it, and a reversal counts under
// the source it reverses.
func (r *SavingsRepository) PostedSums(ctx context.Context, from, to value.Date) ([]PostedSum, error) {
	var out []PostedSum
	err := db.InTenantTx(ctx, r.pool, "sum postings", func(tx db.TenantTx) (err error) {
		out, err = db.List(ctx, tx, "sum postings", postedSums, []any{from, to, cashKinds}, func(row pgx.CollectableRow) (PostedSum, error) {
			var s PostedSum
			err := row.Scan(&s.Day, &s.Source, &s.Kind, &s.Amount, &s.MovesCash)
			return s, db.Doing("scan sum", err)
		})
		return err
	})
	return out, err
}

// FirstUnlockedDay is the first day with postings up to through that no day close has locked, or nil.
func (r *SavingsRepository) FirstUnlockedDay(ctx context.Context, through value.Date) (*value.Date, error) {
	var day *value.Date
	err := db.InTenantTx(ctx, r.pool, "find an unlocked day", func(tx db.TenantTx) error {
		return db.Doing("find an unlocked day", tx.QueryRow(ctx, `SELECT min(posted_on) FROM finance.ledger_journal WHERE unit_id = `+db.ReadableUnit+` AND posted_on <= $1
 AND posted_on > coalesce((SELECT locked_through FROM finance.ledger_period WHERE unit_id = `+db.ReadableUnit+`), '-infinity')`, through).Scan(&day))
	})
	return day, err
}
