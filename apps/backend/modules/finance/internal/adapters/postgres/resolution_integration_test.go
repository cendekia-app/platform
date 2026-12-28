//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

func (x cashFixture) resolveDispute(t *testing.T, counted value.Rupiah, clock *stepClock) domain.Handover {
	t.Helper()
	h := x.submit(t)
	for i, amount := range []value.Rupiah{11000, counted} {
		var err error
		h, _, err = x.store.ChangeHandover(x.ctx, x.counter, domain.HandoverCommand{Action: "count", Key: []string{"first-count", "second-count"}[i], ID: h.ID, Amount: amount, Version: h.Version})
		if err != nil || h.State != "disputed" {
			t.Fatalf("count: %v %s", err, h.State)
		}
	}
	if clock != nil {
		clock.set(at("2027-01-14", 10))
	}
	c := domain.HandoverCommand{Action: "resolve", ID: h.ID, Version: h.Version, Note: "Selisih telah diperiksa", Key: "resolve"}
	if _, _, err := x.store.ChangeHandover(x.ctx, domain.CashActor{Staff: h.Holder, Treasurer: true}, c); !errors.Is(err, domain.ErrSelfCount) {
		t.Fatal(err)
	}
	failed := x.store
	failed.Audit = cashAudit{err: domain.ErrUnavailable}
	if _, _, err := failed.ChangeHandover(x.ctx, x.counter, c); !errors.Is(err, domain.ErrUnavailable) {
		t.Fatalf("audit rollback: %v", err)
	}
	for _, want := range []bool{false, true} {
		got, replay, err := x.store.ChangeHandover(x.ctx, x.counter, c)
		if err != nil || replay != want || got.DifferenceID == nil || got.Closed == nil {
			t.Fatalf("resolve: %+v %v %v", got, replay, err)
		}
		h = got
	}
	return h
}

func TestResolveShortageAndSettle(t *testing.T) {
	t.Parallel()
	x, clock := dayCloseFixture(t, at("2027-01-13", 14))
	h := x.resolveDispute(t, 5000, clock)
	if h.State != "closed_short" {
		t.Fatal(h.State)
	}
	var ok bool
	err := x.owner.QueryRow(x.ctx, `SELECT (SELECT balance=5000 FROM finance.ledger_account WHERE holder_kind='safe')
 AND (SELECT balance=0 FROM finance.ledger_account WHERE id=$1)
 AND (SELECT balance=10000 FROM finance.ledger_account WHERE kind='staff_receivable' AND holder_id=$2)
 AND (SELECT balance=15000 FROM finance.ledger_account WHERE kind='student_savings')
 AND (SELECT count(*)=1 FROM finance.outbox WHERE name='finance.shortage_recorded')`, x.cash, x.holder.Staff).Scan(&ok)
	if err != nil || !ok {
		t.Fatalf("shortage balances: %v", err)
	}
	c := application.SettlementCommand{ID: *h.DifferenceID, Amount: 4000, Version: 1, Key: "partial"}
	failed := x.store
	failed.Audit = cashAudit{err: domain.ErrUnavailable}
	if _, _, err = failed.Settle(x.ctx, x.counter, c); !errors.Is(err, domain.ErrUnavailable) {
		t.Fatal(err)
	}
	for _, want := range []bool{false, true} {
		r, replay, err := x.store.Settle(x.ctx, x.counter, c)
		if err != nil || replay != want || r.Outstanding != 6000 {
			t.Fatalf("partial: %+v %v", r, err)
		}
	}
	c.Key, c.Amount, c.Version = "excess", 7000, 2
	if _, _, err = x.store.Settle(x.ctx, x.counter, c); !errors.Is(err, domain.ErrOverpayment) {
		t.Fatal(err)
	}
	c.Key, c.Amount = "rest", 6000
	if _, _, err = x.store.Settle(x.ctx, x.counter, c); err != nil {
		t.Fatal(err)
	}
	rows, err := x.store.Differences(x.ctx, x.holder, application.DifferenceFilter{Status: "settled", Limit: 5})
	if err != nil || len(rows) != 1 || rows[0].Version != 3 || rows[0].Outstanding != 0 || rows[0].Amount != 10000 {
		t.Fatalf("settled: %+v %v", rows, err)
	}
	err = x.owner.QueryRow(x.ctx, `SELECT (SELECT balance=0 FROM finance.ledger_account WHERE kind='staff_receivable') AND
 (SELECT count(*)=2 FROM finance.ledger_journal WHERE source='finance.shortage_settlement')`).Scan(&ok)
	if err != nil || !ok {
		t.Fatalf("settlement journals: %v", err)
	}
	prior := x.dayClose(t, application.DayCloseCommand{Action: "create", Key: "prior", Date: h.On, Counts: closeCounts(0)})
	if prior.Expected != 0 {
		t.Fatal("resolution backdated")
	}
	prior = x.dayClose(t, application.DayCloseCommand{Action: "recount", Key: "prior-recount", ID: prior.ID, Version: prior.Version, Counts: closeCounts(0)})
	x.dayClose(t, application.DayCloseCommand{Action: "lock", Key: "prior-lock", ID: prior.ID, Version: prior.Version})
	d := x.dayClose(t, application.DayCloseCommand{Action: "create", Key: "close", Date: value.Today(clock), Counts: closeCounts(15000), Counted: 15000})
	if d.Expected != 15000 || len(d.Lines) != 2 {
		t.Fatalf("settlement missing: %+v", d)
	}
	d = x.dayClose(t, application.DayCloseCommand{Action: "recount", Key: "recount", ID: d.ID, Version: d.Version, Counts: closeCounts(15000), Counted: 15000})
	x.dayClose(t, application.DayCloseCommand{Action: "lock", Key: "lock", ID: d.ID, Version: d.Version})
}

func TestResolveSurplus(t *testing.T) {
	t.Parallel()
	x := cashSetup(t)
	h := x.resolveDispute(t, 20000, nil)
	if h.State != "closed_over" {
		t.Fatal(h.State)
	}
	if _, _, err := x.store.Settle(x.ctx, x.counter, application.SettlementCommand{ID: *h.DifferenceID, Amount: 1, Key: "surplus", Version: 1}); !errors.Is(err, domain.ErrNotShortage) {
		t.Fatal(err)
	}
	var ok bool
	err := x.owner.QueryRow(x.ctx, `SELECT (SELECT balance=20000 FROM finance.ledger_account WHERE holder_kind='safe')
 AND (SELECT balance=5000 FROM finance.ledger_account WHERE kind='suspense')
 AND (SELECT balance=15000 FROM finance.ledger_account WHERE kind='student_savings')
 AND (SELECT status='credited' FROM finance.effective_deposit_line)
 AND (SELECT count(*)=0 FROM finance.shortage_settlement)`).Scan(&ok)
	if err != nil || !ok {
		t.Fatalf("surplus: %v", err)
	}
}

func TestSettlementIsolationAndRace(t *testing.T) {
	t.Parallel()
	x := cashSetup(t)
	h := x.resolveDispute(t, 0, nil)
	c := application.SettlementCommand{ID: *h.DifferenceID, Version: 1, Amount: 10000, Key: "other"}
	// Clear the other unit too, so the refusal below comes from tenant isolation, not the regional gate.
	other := value.NewID()
	clearFixture(t, x.owner, other, x.store.Repo)
	foreign := tenancy.With(x.ctx, tenancy.Scope{Unit: other, Write: true})
	if _, _, err := x.store.Settle(foreign, x.counter, c); !errors.Is(err, domain.ErrCashMissing) {
		t.Fatal(err)
	}
	results := make(chan error, 2)
	for _, key := range []string{"a", "b"} {
		cmd := c
		cmd.Key = key
		go func() { _, _, err := x.store.Settle(x.ctx, x.counter, cmd); results <- err }()
	}
	first, second := <-results, <-results
	if first == nil {
		first, second = second, first
	}
	if !errors.Is(first, domain.ErrStaleVersion) || second != nil {
		t.Fatalf("race: %v %v", first, second)
	}
	tx, err := x.owner.Begin(x.ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(x.ctx) }()
	if _, err = tx.Exec(x.ctx, "SET LOCAL ROLE cendekia_app"); err != nil {
		t.Fatal(err)
	}
	scope, _ := tenancy.From(x.ctx)
	if _, err = tx.Exec(x.ctx, `SELECT set_config('app.unit_id',$1,true)`, value.NewID().String()); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"cash_difference", "shortage_settlement"} {
		var n int
		if err = tx.QueryRow(x.ctx, "SELECT count(*) FROM finance."+table).Scan(&n); err != nil || n != 0 {
			t.Fatalf("%s: %d %v", table, n, err)
		}
		requireDenied(t, x.ctx, tx, "UPDATE finance."+table+" SET amount=1")
		requireDenied(t, x.ctx, tx, "DELETE FROM finance."+table)
	}
	requireDenied(t, x.ctx, tx, `INSERT INTO finance.shortage_settlement(unit_id,id,difference_id,amount,business_date,journal_id,created_by) VALUES($1,$2,$3,1,current_date,$2,$2)`, scope.Unit, value.NewID(), c.ID)
	requireDenied(t, x.ctx, tx, `INSERT INTO finance.cash_difference(unit_id,id,kind,source,source_id,custody_account_id,amount,business_date,journal_id,note,created_by) VALUES($1,$2,'surplus','handover',$2,$2,1,current_date,$2,'',$2)`, scope.Unit, value.NewID())
}

func TestShortageRequiresAnotherTreasurer(t *testing.T) {
	t.Parallel()
	x := cashSetup(t)
	h := x.resolveDispute(t, 5000, nil)
	c := application.SettlementCommand{ID: *h.DifferenceID, Amount: 10000, Version: 1, Key: "self"}
	if _, _, err := x.store.Settle(x.ctx, domain.CashActor{Staff: h.Holder, Treasurer: true}, c); !errors.Is(err, domain.ErrSelfCount) {
		t.Errorf("holder settlement: %v", err)
	}
	var subject value.ID
	x.store.Can = func(_ context.Context, permission string, holder value.ID) error {
		if permission == "finance.shortage.settle" {
			subject = holder
		}
		return nil
	}
	c.Key = "other"
	r, _, err := x.store.Settle(x.ctx, x.counter, c)
	if err != nil || r.Outstanding != 0 || subject != h.Holder {
		t.Fatalf("other treasurer: %v, outstanding %d, holder %v", err, r.Outstanding, subject)
	}
}
