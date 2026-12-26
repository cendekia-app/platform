//go:build integration

package postgres_test

import (
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

// A pupil whose leaving is recorded ahead stays a pupil: a class payout pays them and the account stays open until the day.
func TestPayoutBeforeTheLeavingDay(t *testing.T) {
	x := payoutSetup(t)
	x.open(t, "day")
	x.emit(t, people.StudentStatusChanged, people.StudentStatusChangedV1{StudentID: x.student, UnitID: mustUnit(x.ctx), Event: "withdrawn", EffectiveOn: x.today().AddDays(30), StatusEntryID: value.NewID()})
	paid, _, err := x.store.PayPayout(x.ctx, x.counter, x.command("pay"), "734219")
	if err != nil || paid.ClosedAccount || paid.Reason != domain.PayoutScheduled {
		t.Fatalf("%+v %v", paid, err)
	}
	cfg := x.owner.Config()
	cfg.ConnConfig.RuntimeParams["search_path"] = "finance"
	worker, err := pgxpool.NewWithConfig(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer worker.Close()
	for days, want := range []string{0: "active", 1: "closed"} {
		clock := value.FixedClock{T: x.today().AddDays(29 + days).MidnightUTC().Add(2 * time.Hour)}
		if err := postgres.NewSavingsRepository(worker, clock).SweepLeavers(t.Context()); err != nil {
			t.Fatal(err)
		}
		if _, _, _, status := x.balances(t); status != want {
			t.Fatalf("day %d: %s, want %s", 29+days, status, want)
		}
	}
}

func TestPayoutReversedDeparture(t *testing.T) {
	for _, tc := range []struct {
		name                 string
		empty, reversalFirst bool
	}{
		{"funded", false, false},
		{"empty", true, false},
		{"funded, late departure", false, true},
		{"empty, late departure", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x := payoutSetup(t)
			if tc.empty {
				x.open(t, "day")
				if _, _, err := x.store.PayPayout(x.ctx, x.counter, x.command("pay"), "734219"); err != nil {
					t.Fatal(err)
				}
			}
			entry := value.NewID()
			left := people.StudentStatusChangedV1{StudentID: x.student, UnitID: mustUnit(x.ctx), Event: domain.LeftWithdrawn, StatusEntryID: entry, EffectiveOn: x.today().AddDays(-1)}
			back := people.StudentStatusChangedV1{StudentID: x.student, UnitID: left.UnitID, Event: "reinstated", StatusEntryID: value.NewID(), ReversesEntryID: &entry, EffectiveOn: x.today()}
			if tc.reversalFirst {
				left, back = back, left
			}
			// emit delivers each event twice, with the same event ID on retry.
			x.emit(t, people.StudentStatusChanged, left)
			x.emit(t, people.StudentStatusChanged, back)
			if _, _, _, status := x.balances(t); status != "active" {
				t.Fatalf("reinstated pupil's account is %s", status)
			}
			if len(x.due(t)) != 0 {
				t.Fatal("reinstated pupil is due a payout")
			}
			if !tc.empty {
				x.untouched(t, "reinstatement")
				x.leave(t, domain.LeftWithdrawn)
				if len(x.due(t)) != 1 {
					t.Fatal("a new departure was ignored")
				}
			}
		})
	}
}

// A payment that starts while the payout is being cancelled waits, then pays nothing.
func TestPayoutPaymentWaitsForACancellation(t *testing.T) {
	t.Run("cancel", func(t *testing.T) { paymentDuringCancellation(t, false) })
	t.Run("approve another batch", func(t *testing.T) { paymentDuringCancellation(t, true) })
}

func paymentDuringCancellation(t *testing.T, approve bool) {
	t.Helper()
	x := payoutSetup(t)
	b := x.open(t, "day")
	var pending domain.PayoutBatch
	if approve {
		x.class = value.NewID()
		x.places[x.student] = x.class
		pending = x.plan(t, "another", x.today())
	}
	tx, err := x.owner.Begin(x.ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(x.ctx) }()
	if _, err = tx.Exec(x.ctx, `UPDATE finance.payout_batch SET status='cancelled',ended_by=$2,ended_at=now(),reason='Salah rombel' WHERE id=$1`, b.ID, value.NewID()); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		_, _, err := x.store.PayPayout(x.ctx, x.counter, x.command("pay"), "734219")
		done <- err
	}()
	blockedBy(t, x.owner, tx.Conn().PgConn().PID(), done)
	if approve {
		// The payment's locking read has started. It cannot have locked this waiting batch.
		if _, err := x.store.DecidePayout(x.ctx, x.principal, domain.PayoutDecision{ID: pending.ID, Version: pending.Version, Action: "approve"}); err != nil {
			t.Fatal(err)
		}
	}
	if err = tx.Commit(x.ctx); err != nil {
		t.Fatal(err)
	}
	if err = <-done; !errors.Is(err, domain.ErrPayoutNotDue) {
		t.Fatalf("payment against an unlocked batch: got %v, want not due", err)
	}
	x.untouched(t, "payment during cancellation")
	if approve {
		paid, _, err := x.store.PayPayout(x.ctx, x.counter, x.command("retry"), "734219")
		if err != nil || paid.Batch == nil || *paid.Batch != pending.ID {
			t.Fatalf("a fresh payment should use the approved batch: %v, %v", paid.Batch, err)
		}
	}
}
