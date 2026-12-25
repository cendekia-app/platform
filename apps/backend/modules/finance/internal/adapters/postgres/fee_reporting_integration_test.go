//go:build integration

package postgres_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

func TestFeeStatements(t *testing.T) {
	f := newFees(t)
	f.repo.Desk = testCounter{}
	f.repo.Week = func(context.Context, value.Date) ([]int32, error) { return []int32{1, 2, 3, 4, 5}, nil }
	id := f.bill(t).InvoiceIDs[0]
	f.call(t, f.maker, "recordFeePayment", value.ID{}, 0, cashPayment(id, 50000), nil, nil)
	c := f.maker
	c.Permission = "finance.fee_aging.read"
	c.Read = true
	c.Operation = "getFeeAging"
	if e := f.repo.ReconcileFees(f.ctx, dateForFees(t, "2026-12-09")); e != nil {
		t.Fatal(e)
	}
	for _, on := range []string{"2026-12-09", "2026-12-10"} {
		c.Input = a.FeeAgingQuery{AsOf: on}
		raw, e := f.repo.ExecuteFee(f.ctx, c)
		var r a.FeeAging
		if e != nil || json.Unmarshal(raw, &r) != nil {
			t.Fatal(e)
		}
		if on == "2026-12-09" && (r.Total != 0 || r.Reconciliation != "matched") || on == "2026-12-10" && (r.Total != 100003 || r.Reconciliation != "pending") {
			t.Fatal(r)
		}
	}
	c.Operation = "getFeeMonthlySummary"
	c.Input = a.FeeMonthlySummaryQuery{Month: "2026-12"}
	raw, e := f.repo.ExecuteFee(f.ctx, c)
	var m a.FeeMonthlySummary
	if e != nil || json.Unmarshal(raw, &m) != nil || m.ClosingReceivable != 100003 || m.CollectionsTotal != 50000 || m.Reconciliation != "matched" {
		t.Fatal(m, e)
	}
}
func dateForFees(t *testing.T, s string) value.Date {
	t.Helper()
	d, e := value.ParseDate(s)
	if e != nil {
		t.Fatal(e)
	}
	return d
}

type testNotice struct{ calls int }

func (n *testNotice) EnqueueFeeCount(_ context.Context, _ pgx.Tx, _ value.ID, _ value.Date, count int32) error {
	n.calls++
	if count != 1 || n.calls == 1 {
		return a.FeeDependency
	}
	return nil
}
func TestFeeReminderRetry(t *testing.T) {
	f := newFees(t)
	f.bill(t)
	n := &testNotice{}
	day := dateForFees(t, "2026-12-16")
	e := f.repo.RemindOn(f.ctx, f.maker.Staff, day, n)
	if !errors.Is(e, a.FeeDependency) {
		t.Fatal(e)
	}
	for range 2 {
		if e = f.repo.RemindOn(f.ctx, f.maker.Staff, day, n); e != nil {
			t.Fatal(e)
		}
	}
	if n.calls != 2 {
		t.Fatal(n.calls)
	}
}
