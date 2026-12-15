//go:build integration

package integration

import (
	"context"
	"errors"
	"math/rand/v2"
	"sync"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// FR-012, FR-013: sixteen writers posting across shared accounts in both
// posting orders never deadlock, and every balance equals its postings.
func TestLedgerSixteenWritersAgreeWithPostings(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unit := value.NewID()
	const pairs, writers, rounds, perRound = 4, 16, 3, 25
	cash := make([]ledger.AccountID, pairs)
	students := make([]ledger.AccountID, pairs)
	for i := range pairs {
		cash[i], students[i] = accounts(t, l, unit)
		if _, err := l.post(t, unit, l.deposit(cash[i], students[i], 1_000_000)); err != nil {
			t.Fatal(err)
		}
	}

	var (
		mu       sync.Mutex
		failures []error
		wg       sync.WaitGroup
	)
	for w := range writers {
		wg.Go(func() {
			r := rand.New(rand.NewPCG(uint64(w), 2027)) //nolint:gosec // test data, not security
			for range rounds * perRound {
				c, s := cash[r.IntN(pairs)], students[r.IntN(pairs)]
				amount := value.Rupiah(1 + r.IntN(1_000))
				j := l.deposit(c, s, amount)
				if r.IntN(2) == 0 {
					j = l.withdrawal(c, s, amount)
				}
				if r.IntN(2) == 0 {
					j.Postings[0], j.Postings[1] = j.Postings[1], j.Postings[0]
				}
				_, err := l.post(t, unit, j)
				var ib *ledger.InsufficientBalanceError
				if err != nil && !errors.As(err, &ib) {
					mu.Lock()
					failures = append(failures, err)
					mu.Unlock()
				}
			}
		})
	}
	wg.Wait()
	for _, err := range failures {
		t.Errorf("unexpected error: %v", err)
	}

	rows, err := l.owner.Query(context.Background(), `
		SELECT a.id, a.balance,
		       coalesce(sum(CASE a.normal_side WHEN 'debit' THEN p.amount ELSE -p.amount END), 0)::bigint,
		       coalesce((SELECT lp.balance_after FROM finance.ledger_posting lp WHERE lp.id = a.last_posting_id), 0)
		FROM finance.ledger_account a
		LEFT JOIN finance.ledger_posting p ON p.account_id = a.id
		WHERE a.unit_id = $1
		GROUP BY a.id, a.balance`, unit)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	checked := 0
	for rows.Next() {
		var (
			id                    ledger.AccountID
			balance, sum, lastRun int64
		)
		if err := rows.Scan(&id, &balance, &sum, &lastRun); err != nil {
			t.Fatal(err)
		}
		checked++
		if balance != sum {
			t.Errorf("account %v balance %d, postings sum %d", id, balance, sum)
		}
		if balance != lastRun {
			t.Errorf("account %v balance %d, last balance_after %d", id, balance, lastRun)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if checked != 2*pairs {
		t.Errorf("checked %d accounts, want %d", checked, 2*pairs)
	}
	var unbalanced int
	if err := l.owner.QueryRow(context.Background(), `
		SELECT count(*) FROM (SELECT journal_id FROM finance.ledger_posting WHERE unit_id = $1
		                      GROUP BY journal_id HAVING sum(amount) <> 0) j`, unit).Scan(&unbalanced); err != nil {
		t.Fatal(err)
	}
	if unbalanced != 0 {
		t.Errorf("%d journals do not balance", unbalanced)
	}

	// The stored balance_after chain follows (created_at, id), the order the
	// nightly check reads it in: each posting's balance_after is the one before
	// plus its change, even when writers overlapped.
	var broken int
	if err := l.owner.QueryRow(context.Background(), `
		SELECT count(*) FROM (
			SELECT p.balance_after,
			       lag(p.balance_after, 1, 0::bigint) OVER w
			         + CASE a.normal_side WHEN 'debit' THEN p.amount ELSE -p.amount END AS want
			FROM finance.ledger_posting p
			JOIN finance.ledger_account a ON a.id = p.account_id
			WHERE p.unit_id = $1
			WINDOW w AS (PARTITION BY p.account_id ORDER BY p.created_at, p.id)
		) c WHERE balance_after <> want`, unit).Scan(&broken); err != nil {
		t.Fatal(err)
	}
	if broken != 0 {
		t.Errorf("%d postings break the balance_after chain in (created_at, id) order", broken)
	}
}
