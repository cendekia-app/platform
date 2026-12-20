package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

type custodyBook struct {
	application.CustodyStore
	t          *rapid.T
	safe, bank value.ID
	balances   map[value.ID]value.Rupiah
}

// Debit balances are positive, credits negative. Check every intermediate journal.
func (b custodyBook) move(from, to value.ID, n value.Rupiah) {
	if n == 0 {
		return
	}
	j := ledger.Journal{Postings: []ledger.Posting{{Account: from, Amount: -n}, {Account: to, Amount: n}}}
	if err := ledger.Validate(j); err != nil {
		b.t.Fatal(err)
	}
	for _, p := range j.Postings {
		b.balances[p.Account] += p.Amount
	}
	var total value.Rupiah
	for _, amount := range b.balances {
		total += amount
	}
	if total != 0 || b.balances[b.safe] < 0 || b.balances[b.bank] < 0 {
		b.t.Fatal("unbalanced custody")
	}
}

func (b custodyBook) Transfer(_ context.Context, _ domain.CashActor, c domain.TransferCommand) (domain.CashTransfer, bool, error) {
	kinds := map[value.ID]string{b.safe: "safe", b.bank: "bank"}
	_, err := c.Check(domain.CustodyAccount{Kind: kinds[c.From], Status: "active"}, domain.CustodyAccount{Kind: kinds[c.To], Status: "active"})
	if err != nil {
		return domain.CashTransfer{}, false, err
	}
	if b.balances[c.From] < c.Amount {
		return domain.CashTransfer{}, false, domain.ErrCashShort
	}
	b.move(c.From, c.To, c.Amount)
	return domain.CashTransfer{}, false, nil
}

func TestCustodyJournalConservation(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		b := custodyBook{t: t, safe: value.NewID(), bank: value.NewID(), balances: map[value.ID]value.Rupiah{}}
		ctx := tenancy.With(context.Background(), tenancy.Scope{Unit: value.NewID(), Write: true})
		service := application.Custody{Roles: cashRoles{value.NewID(), "treasurer"}, Store: b}
		staff, clearing, student, owed, suspense := value.NewID(), value.NewID(), value.NewID(), value.NewID(), value.NewID()
		for range rapid.IntRange(1, 15).Draw(t, "days") {
			amount := value.Rupiah(rapid.Int64Range(1, 1000000).Draw(t, "deposit"))
			b.move(clearing, staff, amount)
			counted := value.Rupiah(rapid.Int64Range(0, 1100000).Draw(t, "count"))
			h := domain.Handover{Expected: amount, State: "open"}
			if err := h.Apply(domain.CashActor{}, domain.HandoverCommand{Action: "count", Amount: counted}, 0, time.Time{}); err != nil {
				t.Fatal(err)
			}
			if h.State == "disputed" && rapid.Bool().Draw(t, "correct") {
				if err := h.Apply(domain.CashActor{}, domain.HandoverCommand{Action: "correct", Amount: counted}, amount, time.Time{}); err != nil {
					t.Fatal(err)
				}
				b.move(clearing, staff, counted-amount)
			}
			if h.State == "disputed" {
				if err := h.Apply(domain.CashActor{}, domain.HandoverCommand{Action: "resolve"}, 0, time.Time{}); err != nil {
					t.Fatal(err)
				}
			}
			b.move(student, clearing, h.Expected)
			b.move(staff, b.safe, min(h.Expected, counted))
			if h.Difference() > 0 {
				b.move(staff, owed, h.Difference())
				d := domain.CashDifference{Kind: "shortage", Outstanding: h.Difference(), Version: 1}
				paid := value.Rupiah(rapid.Int64Range(1, int64(d.Outstanding)).Draw(t, "settle"))
				if err := d.Settle(paid, 1); err != nil {
					t.Fatal(err)
				}
				b.move(owed, b.safe, paid)
			} else {
				b.move(suspense, b.safe, -h.Difference())
			}
			if b.balances[staff] != 0 || b.balances[clearing] != 0 {
				t.Fatal("uncleared handover")
			}
			from, to := b.safe, b.bank
			if rapid.Bool().Draw(t, "return") {
				from, to = to, from
			}
			n := value.Rupiah(rapid.Int64Range(1, 1200000).Draw(t, "transfer"))
			before := b.balances[from]
			_, _, err := service.Transfer(ctx, domain.TransferCommand{From: from, To: to, Amount: n, Reference: "SLIP"})
			if (before < n) != errors.Is(err, domain.ErrCashShort) || (before >= n && err != nil) {
				t.Fatal("unexpected transfer result", err)
			}
			closeDay := domain.DayClose{Status: "counted", Expected: b.balances[b.safe], Counted: b.balances[b.safe]}
			if err := closeDay.CheckLock(""); err != nil {
				t.Fatal(err)
			}
		}
	})
}
