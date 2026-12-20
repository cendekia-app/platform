//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
	"github.com/cendekia-app/platform/apps/backend/modules/setting"
)

type debitPolicy struct{ setting.Service }

func (debitPolicy) Policy(context.Context, string, value.Date, any) error {
	return setting.ErrNotImplemented
}

type classList struct {
	roster.Service
	ids []value.ID
}

func (c classList) StudentsIn(context.Context, value.ID, value.Date) ([]value.ID, error) {
	return c.ids, nil
}

func debitStore(x cashFixture) postgres.Debits {
	return postgres.Debits{CashStore: x.store, Setting: debitPolicy{}}
}

func request(t *testing.T, x cashFixture, s postgres.Debits, p value.ID, n value.Rupiah) domain.Deduction {
	t.Helper()
	b, _, err := s.Deductions(x.ctx, x.counter, value.NewID().String(), domain.CreateDeductionsRequest{PurposeID: p, AccountIDs: []value.ID{x.account}, Amount: n})
	if err != nil || b.Count != 1 {
		t.Fatal(b, err)
	}
	return b.Deductions[0]
}

func TestDeductionBatch(t *testing.T) {
	x := cashSetup(t)
	p := purpose(t, x)
	s := debitStore(x)
	ids := make([]value.ID, 1, 30)
	ids[0] = value.NewID()
	var accounts []value.ID
	for i := range 29 {
		id := value.NewID()
		a, err := s.Repo.Open(x.ctx, id, value.Today(value.SystemClock{}), id.String())
		if err != nil {
			t.Fatal(err)
		}
		if i == 28 {
			if _, err = x.owner.Exec(x.ctx, "UPDATE finance.savings_account SET status='frozen',frozen_reason='Periksa rekening' WHERE id=$1", a.ID); err != nil {
				t.Fatal(err)
			}
		} else {
			accounts = append(accounts, a.ID)
		}
		ids = append(ids, id)
	}
	s.Roster = classList{ids: ids}
	c := domain.CreateDeductionsRequest{PurposeID: p.ID, Amount: 25000, ClassGroupID: new(value.NewID())}
	b, _, err := s.Deductions(x.ctx, x.counter, "class", c)
	if err != nil || b.Count != 28 || b.Total != 700000 || len(b.Skipped) != 2 || b.Skipped[0].Reason != "no_account" || b.Skipped[1].Reason != "account_frozen" {
		t.Fatal(b.Count, b.Skipped, err)
	}
	d := b.Deductions[0]
	if d.ExpiresAt.Sub(d.RequestedAt) != 14*24*time.Hour {
		t.Fatal(d)
	}
	c.ClassGroupID = nil
	c.AccountIDs = accounts[:2]
	b, _, err = s.Deductions(x.ctx, x.counter, "pair", c)
	if err != nil || b.Count != 2 {
		t.Fatal(b, err)
	}
	c.Amount = 150001
	if _, _, err = s.Deductions(x.ctx, x.counter, "limit", c); !errors.Is(err, domain.Refusal("amount-above-purpose-limit")) {
		t.Fatal(err)
	}
	_, _, err = s.Cancel(x.ctx, x.counter, domain.CancelDebit{ID: d.ID, Version: 1, Kind: "deduction", Reason: "Sudah dibayar"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = x.owner.Exec(x.ctx, "UPDATE finance.debit_request SET expires_at=now()-interval '1 minute'"); err != nil {
		t.Fatal(err)
	}
	if err = s.Expire(x.ctx); err != nil {
		t.Fatal(err)
	}
	rows, err := s.Requests(x.ctx, domain.DebitFilter{Kind: "deduction", Status: []string{"expired"}, Limit: 60})
	if err != nil || len(rows) != 29 {
		t.Fatal(len(rows), err)
	}
	assertCashIsolation(t, x, "debit_batch")
	assertCashIsolation(t, x, "debit_request")
}
