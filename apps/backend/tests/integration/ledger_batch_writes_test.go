//go:build integration

package integration

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type countedLedgerTx struct {
	pgx.Tx
	statements int
}

func (tx *countedLedgerTx) SendBatch(ctx context.Context, b *pgx.Batch) pgx.BatchResults {
	tx.statements += b.Len()
	return tx.Tx.SendBatch(ctx, b)
}

// A class writes one set of journals, one set of postings and the final balances.
// Each journal must still replay independently through the single-post path.
func TestLedgerClassWrites(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unit := value.NewID()
	cash, student := accounts(t, l, unit)
	before := l.deposit(cash, student, 1000)
	if _, err := l.post(t, unit, before); err != nil {
		t.Fatal(err)
	}
	js := make([]ledger.Journal, 30)
	for i := range js {
		js[i] = l.deposit(cash, student, value.Rupiah(100+i))
		if i%2 == 0 {
			js[i].Memo = ""
		}
	}
	var ids []ledger.JournalID
	if err := l.in(t, unit, func(ctx context.Context, tx pgx.Tx) error {
		counted := &countedLedgerTx{Tx: tx}
		var err error
		ids, err = l.book.PostAll(ctx, counted, js)
		if err == nil && counted.statements != 3 {
			t.Errorf("queued %d statements for 30 journals, want 3", counted.statements)
		}
		return err
	}); err != nil || len(ids) != len(js) {
		t.Fatalf("post class: %d ids, %v", len(ids), err)
	}
	for i, j := range js {
		if got, err := l.post(t, unit, j); err != nil || got != ids[i] {
			t.Fatalf("replay %d changed: %v", i, err)
		}
		var matches bool
		err := l.owner.QueryRow(t.Context(), `SELECT recorded_by=$2 AND posted_on=$3
 AND memo IS NOT DISTINCT FROM nullif($4::text,'') FROM finance.ledger_journal WHERE id=$1`,
			ids[i], j.RecordedBy, j.On, j.Memo).Scan(&matches)
		if err != nil || !matches {
			t.Fatalf("journal %d header changed: %v", i, err)
		}
	}
	if report, err := l.reconcile(t, unit, unit); err != nil || report.DifferenceCount != 0 {
		t.Fatalf("reconcile class: %+v %v", report, err)
	}
}
