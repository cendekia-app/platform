//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/setting"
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

func TestWithdrawalLifecycle(t *testing.T) {
	clock := &stepClock{now: at("2027-01-13", 14)}
	x := cashSetupClock(t, clock)
	s := debitStore(x)
	x.holder.Collector = true
	c := domain.CreateWithdrawalRequest{AccountID: x.account, Amount: 5000, PaidFromAccountID: x.cash}
	for i := range 2 {
		d, _, err := s.Withdrawal(x.ctx, x.holder, value.NewID().String(), c)
		if err != nil || !d.ExpiresAt.Equal(time.Date(2027, 1, 13, 16, 59, 59, 0, time.UTC)) {
			t.Fatal(d.ExpiresAt, err)
		}
		if i == 0 {
			cancelled, _, err := s.Cancel(x.ctx, x.holder, domain.CancelDebit{ID: d.ID, Kind: d.Kind, Version: 1, Reason: "Tidak jadi menarik"})
			if err != nil || cancelled.Status != "cancelled" {
				t.Fatal(cancelled, err)
			}
		}
	}
	if _, err := x.owner.Exec(x.ctx, `UPDATE finance.savings_account SET status='closed',closed_on='2027-01-13'`); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Withdrawal(x.ctx, x.holder, "closed", c); !errors.Is(err, domain.Refusal("account-not-active")) {
		t.Fatal(err)
	}
	clock.now = at("2027-01-14", 1)
	if err := s.Expire(x.ctx); err != nil {
		t.Fatal(err)
	}
	rows, err := s.Requests(x.ctx, domain.DebitFilter{Kind: "withdrawal", Status: []string{"expired"}, Limit: 2})
	if err != nil || len(rows) != 1 {
		t.Fatal(rows, err)
	}
}
