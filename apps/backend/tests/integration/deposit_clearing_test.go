//go:build integration

package integration

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestDepositClearingIsolation(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unit := value.NewID()
	cash, student := accounts(t, l, unit)
	spec := ledger.AccountSpec{Kind: ledger.KindDepositClearing, Holder: ledger.HolderUnit}
	clearing := l.ensure(t, unit, spec)
	other := value.NewID()
	foreign := l.ensure(t, other, spec)
	if l.ensure(t, unit, spec) != clearing || clearing == foreign {
		t.Fatal("expected one clearing liability per unit")
	}
	j := l.deposit(cash, clearing, 5000)
	j.Source = ledger.SourceCollectiveDeposit
	if _, err := l.post(t, unit, j); err != nil {
		t.Fatal(err)
	}
	if l.account(t, unit, cash).Balance != 5000 || l.account(t, unit, clearing).Balance != 5000 ||
		l.account(t, unit, student).Balance != 0 || l.account(t, other, foreign).Balance != 0 {
		t.Fatal("pending deposits must affect only custody and the same unit's clearing liability")
	}
}

func TestDepositSnapshotsAreAppendOnly(t *testing.T) {
	t.Parallel()
	l := newLedgerDB(t)
	unit := value.NewID()
	for _, stmt := range []string{
		"UPDATE deposit SET note = ''",
		"DELETE FROM deposit",
		"UPDATE deposit_line SET amount = 1",
		"DELETE FROM deposit_line",
	} {
		err := l.in(t, unit, func(ctx context.Context, tx pgx.Tx) error {
			_, err := tx.Exec(ctx, stmt)
			return err
		})
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.Code != "42501" {
			t.Errorf("%s: expected permission denied, got %v", stmt, err)
		}
	}
}
