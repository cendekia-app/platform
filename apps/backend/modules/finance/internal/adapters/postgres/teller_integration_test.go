//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

type desk struct {
	*directory
	enabled bool
	card    domain.Card
}

func (f *desk) Enabled(_ context.Context, key string, _ value.ID, def bool) (bool, error) {
	return f.enabled && key == "finance.teller_deposit" && !def, nil
}
func (f *desk) Authorize(context.Context, pgx.Tx, value.Date, domain.Selection, bool) (application.Access, error) {
	return application.Access{Staff: f.staff, Role: "teller", Classes: []value.ID{f.class}}, nil
}
func (f *desk) LockCard(context.Context, pgx.Tx, value.ID) (domain.Card, error) {
	return f.card, nil
}

func TestTellerDeposit(t *testing.T) {
	t.Parallel()
	ctx, repo, _, owner, ids := setup(t, 1)
	f := &desk{directory: &directory{staff: value.NewID(), class: value.NewID()}, card: domain.Card{ID: value.NewID(), Account: ids[0], Status: "blocked"}}
	store := postgres.PendingStore{ReceiptNames: receiptNames, Repo: repo, Directory: f, Numbers: f, Cards: f, Flags: f}
	d := domain.Submission{CollectiveDeposit: deposit("scan", ids), Teller: true, Card: &f.card.ID}
	d.Lines[0].Amount = 10000
	if _, err := store.Submit(ctx, d); !errors.Is(err, domain.ErrChannelDisabled) {
		t.Fatal(err)
	}
	f.enabled = true
	if _, err := owner.Exec(ctx, "UPDATE finance.savings_account SET balance=20000 WHERE id=$1", ids[0]); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Submit(ctx, d); !errors.Is(err, domain.ErrCardBlocked) {
		t.Fatal(err)
	}
	var count int
	if err := owner.QueryRow(ctx, "SELECT count(*) FROM finance.ledger_journal").Scan(&count); err != nil || count != 0 {
		t.Fatal(count, err)
	}
	f.card.Status = "active"
	r, err := store.Submit(ctx, d)
	if err != nil || len(r.Lines) != 1 || r.Lines[0].Number != "R-1" || r.Channel != "teller" {
		t.Fatal(r, err)
	}
	var balance, cash, clearing int
	err = owner.QueryRow(ctx, `SELECT l.balance_after,c.balance,u.balance
 FROM finance.deposit_line l JOIN finance.ledger_journal j ON j.id=l.journal_id
 JOIN finance.ledger_account c ON c.holder_id=j.recorded_by AND c.kind='custody_cash'
 JOIN finance.ledger_account u ON u.unit_id=j.unit_id AND u.kind='deposit_clearing'
 WHERE j.source='finance.teller_deposit' AND j.recorded_by=$1 AND l.status='pending'`, f.staff).Scan(&balance, &cash, &clearing)
	if err != nil || balance != 20000 || cash != 10000 || clearing != cash {
		t.Fatal(balance, cash, clearing, err)
	}
	f.card.Status = "blocked"
	// A retry replays the issued slip even if the card has since been blocked.
	retry, err := store.Submit(ctx, d)
	if err != nil || !retry.Replayed || retry.ID != r.ID || len(retry.Lines) != 1 || retry.Lines[0] != r.Lines[0] {
		t.Fatal("teller replay", retry, err)
	}
	d.Card = nil
	if _, err := store.Submit(ctx, d); !errors.Is(err, domain.ErrIdempotencyKeyReused) {
		t.Fatal("same key with a different card selection", err)
	}
	d.Key = "name"
	if _, err := store.Submit(ctx, d); err != nil {
		t.Fatal(err)
	}
	if err := owner.QueryRow(ctx, "SELECT count(*) FROM finance.ledger_journal").Scan(&count); err != nil || count != 2 {
		t.Fatal("expected one scan and one name-based journal", count, err)
	}
	a, err := repo.Account(ctx, ids[0])
	if err != nil || a.Balance != 20000 {
		t.Fatal(a.Balance, err)
	}
}
