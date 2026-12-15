package ledger

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// The ReconciliationCheck values, in the order a report lists them.
const (
	CheckJournalUnbalanced     = "journal_unbalanced"
	CheckJournalTooFewPostings = "journal_too_few_postings"
	CheckBalanceMismatch       = "balance_mismatch"
	CheckNegativeBalance       = "negative_balance"
	CheckBalanceChainBroken    = "balance_chain_broken"
	CheckReversalMismatch      = "reversal_mismatch"
)

// maxDifferences is how many differences a report keeps; DifferenceCount
// still counts them all.
const maxDifferences = 100

// errReconcileScope means the transaction cannot read the unit asked for.
var errReconcileScope = errors.New("ledger: reconcile transaction is not scoped to the unit")

// Reconcile runs every FR-014 check for one unit inside tx, which the job opens
// as REPEATABLE READ READ ONLY with that unit's read scope. It reads only
// (BR-010): nothing is written or locked, and a difference is left as found.
func Reconcile(ctx context.Context, tx pgx.Tx, unit value.ID) (Report, error) {
	if tx == nil || unit == (value.ID{}) {
		return Report{}, errReconcileScope
	}
	r := Report{Unit: unit}
	var readable bool
	if err := tx.QueryRow(ctx, `
		SELECT $1::uuid = ANY (tenancy.readable_units()),
		       (SELECT count(*)::integer FROM ledger_journal WHERE unit_id = $1),
		       (SELECT count(*)::integer FROM ledger_account WHERE unit_id = $1),
		       (SELECT count(*)::integer FROM ledger_posting WHERE unit_id = $1)`, unit).
		Scan(&readable, &r.JournalsChecked, &r.AccountsChecked, &r.PostingsChecked); err != nil {
		return Report{}, fmt.Errorf("ledger: reconcile counts: %w", err)
	}
	if !readable {
		return Report{}, errReconcileScope
	}
	rows, err := tx.Query(ctx, differencesSQL, unit, maxDifferences)
	if err != nil {
		return Report{}, fmt.Errorf("ledger: reconcile checks: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var (
			d                         Difference
			journal, account, posting *value.ID
			expected, actual          int64
		)
		if err := rows.Scan(&d.Check, &journal, &account, &posting, &expected, &actual, &r.DifferenceCount); err != nil {
			return Report{}, fmt.Errorf("ledger: reconcile scan: %w", err)
		}
		d.Journal, d.Account, d.Posting = deref(journal), deref(account), deref(posting)
		d.Expected, d.Actual = value.Rupiah(expected), value.Rupiah(actual)
		r.Differences = append(r.Differences, d)
	}
	if err := rows.Err(); err != nil {
		return Report{}, fmt.Errorf("ledger: reconcile rows: %w", err)
	}
	return r, nil
}

// differencesSQL lists every difference of unit $1, the first $2 of them in a
// fixed order, each row carrying the total count.
//
// balance_chain_broken compares each posting with its predecessor on the same
// account, found by prev_posting_id: the engine reads it under the account
// lock, so the links follow the order the balance changed in.
// The last balance_after differing from the account's balance needs no row of
// its own: an unbroken chain ends at the sum of the postings, so that case is
// a balance_mismatch.
const differencesSQL = `
WITH journal_sums AS (
    SELECT j.id, count(p.id) AS postings, COALESCE(sum(p.amount), 0) AS total
    FROM ledger_journal j
    LEFT JOIN ledger_posting p ON p.unit_id = j.unit_id AND p.journal_id = j.id
    WHERE j.unit_id = $1
    GROUP BY j.id
),
changes AS (
    SELECT p.id, p.account_id, p.balance_after, p.prev_posting_id,
           CASE a.normal_side WHEN 'debit' THEN p.amount ELSE -p.amount END AS change
    FROM ledger_posting p
    JOIN ledger_account a ON a.unit_id = p.unit_id AND a.id = p.account_id
    WHERE p.unit_id = $1
),
chain AS (
    SELECT c.id, c.account_id, c.balance_after, c.change, COALESCE(prev.balance_after, 0) AS before
    FROM changes c
    LEFT JOIN ledger_posting prev ON prev.unit_id = $1 AND prev.id = c.prev_posting_id
),
reversals AS (
    SELECT id AS reversal, reversal_of AS original
    FROM ledger_journal
    WHERE unit_id = $1 AND reversal_of IS NOT NULL
),
reversed AS (
    SELECT r.reversal, p.account_id, p.amount
    FROM reversals r JOIN ledger_posting p ON p.unit_id = $1 AND p.journal_id = r.reversal
),
originals AS (
    SELECT r.reversal, p.account_id, p.amount
    FROM reversals r JOIN ledger_posting p ON p.unit_id = $1 AND p.journal_id = r.original
),
diffs AS (
    SELECT 1 AS ord, 'journal_unbalanced' AS check_name, id AS journal_id, NULL::uuid AS account_id,
           NULL::uuid AS posting_id, 0::bigint AS expected, total::bigint AS actual
    FROM journal_sums WHERE postings > 0 AND total <> 0
    UNION ALL
    SELECT 2, 'journal_too_few_postings', id, NULL, NULL, 0, 0
    FROM journal_sums WHERE postings < 2
    UNION ALL
    SELECT 3, 'balance_mismatch', NULL, a.id, NULL, COALESCE(s.total, 0)::bigint, a.balance
    FROM ledger_account a
    LEFT JOIN (SELECT account_id, sum(change) AS total FROM changes GROUP BY account_id) s ON s.account_id = a.id
    WHERE a.unit_id = $1 AND a.balance <> COALESCE(s.total, 0)
    UNION ALL
    SELECT 4, 'negative_balance', NULL, id, NULL, 0, balance
    FROM ledger_account WHERE unit_id = $1 AND NOT allow_negative AND balance < 0
    UNION ALL
    SELECT 5, 'balance_chain_broken', NULL, account_id, id, before + change, balance_after
    FROM chain WHERE balance_after <> before + change
    UNION ALL
    SELECT 6, 'reversal_mismatch', COALESCE(r.reversal, o.reversal), COALESCE(r.account_id, o.account_id), NULL,
           -COALESCE(o.amount, 0), COALESCE(r.amount, 0)
    FROM reversed r FULL JOIN originals o ON o.reversal = r.reversal AND o.account_id = r.account_id
    WHERE COALESCE(r.amount, 0) <> -COALESCE(o.amount, 0)
)
SELECT check_name, journal_id, account_id, posting_id, expected, actual, count(*) OVER ()::integer
FROM diffs
ORDER BY ord, journal_id NULLS FIRST, account_id NULLS FIRST, posting_id NULLS FIRST
LIMIT $2`
