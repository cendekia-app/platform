//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/setting"
	"testing"
)

type withdrawalPolicy struct {
	setting.Service
	enabled bool
}

func (w withdrawalPolicy) Policy(_ context.Context, key string, _ value.Date, out any) error {
	switch key {
	case "finance.withdrawals_enabled":
		*out.(*bool) = w.enabled
	case "finance.withdrawal_max_amount":
		*out.(*setting.AmountLimit) = setting.AmountLimit{Amount: 50000}
	}
	return nil
}
func credit(t *testing.T, x cashFixture) value.ID {
	t.Helper()
	h := x.submit(t)
	if _, _, err := x.store.ChangeHandover(x.ctx, x.counter, domain.HandoverCommand{Action: "count", ID: h.ID, Key: "credit", Version: 1, Amount: 15000}); err != nil {
		t.Fatal(err)
	}
	var safe value.ID
	if err := x.owner.QueryRow(x.ctx, "SELECT id FROM finance.ledger_account WHERE holder_kind='safe'").Scan(&safe); err != nil {
		t.Fatal(err)
	}
	return safe
}
func TestWithdrawal(t *testing.T) {
	x := cashSetup(t)
	safe := credit(t, x)
	s := debitStore(x)
	x.holder.Collector = true
	g := &guardianDesk{guardian: value.NewID(), person: value.NewID()}
	s.People = g
	c := domain.CreateWithdrawalRequest{AccountID: x.account, Amount: 5000, PaidFromAccountID: safe}
	for _, tc := range []struct {
		enabled bool
		n       value.Rupiah
		want    domain.Refusal
	}{{false, 5000, "withdrawals-not-allowed"}, {true, 60000, "amount-above-withdrawal-limit"}, {true, 5000, "custody-account-not-yours"}} {
		s.Setting = withdrawalPolicy{enabled: tc.enabled}
		c.Amount = tc.n
		if _, _, err := s.Withdrawal(x.ctx, x.holder, "attempt", c); !errors.Is(err, tc.want) {
			t.Fatal(err)
		}
	}
	c.PaidFromAccountID = x.cash
	d, _, err := s.Withdrawal(x.ctx, x.holder, "own", c)
	if err != nil {
		t.Fatal(err)
	}
	dec := domain.DeskDecision{ID: d.ID, Guardian: g.guardian, Version: 1, Key: "decision", Approve: true, Kind: "withdrawal"}
	if _, _, err = s.Decide(x.ctx, x.counter, dec, ""); !errors.Is(err, domain.Refusal("insufficient-cash")) {
		t.Fatal(err)
	}
	x.deposit(t, "cash", 8000)
	row, _, err := s.Decide(x.ctx, x.counter, dec, "")
	if err != nil || row.Status != "approved" || row.PostingDate == nil {
		t.Fatal(row, err)
	}
	var balance value.Rupiah
	if err = x.owner.QueryRow(x.ctx, "SELECT balance FROM finance.ledger_account WHERE id=$1", x.cash).Scan(&balance); err != nil || balance != 3000 {
		t.Fatal(balance, err)
	}
	d, _, err = s.Withdrawal(x.ctx, x.holder, "another", c)
	if err != nil {
		t.Fatal(err)
	}
	dec.ID = d.ID
	dec.Key = "decline"
	dec.Approve = false
	if row, _, err = s.Decide(x.ctx, x.counter, dec, ""); err != nil || row.Status != "declined" {
		t.Fatal(row, err)
	}
}
