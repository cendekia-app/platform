//go:build integration

package integration

import (
	"testing"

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
