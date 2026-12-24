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

// A payment that starts while the payout is being cancelled waits, then pays nothing.
func TestPayoutPaymentWaitsForACancellation(t *testing.T) {
	x := payoutSetup(t)
	b := x.open(t, "day")
	tx, err := x.owner.Begin(x.ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = tx.Exec(x.ctx, `UPDATE finance.payout_batch SET status='cancelled',ended_by=$2,ended_at=now(),reason='Salah rombel' WHERE id=$1`, b.ID, value.NewID()); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		_, _, err := x.store.PayPayout(x.ctx, x.counter, x.command("pay"), "734219")
		done <- err
	}()
	select {
	case err = <-done:
		t.Fatalf("the payment did not wait: %v", err)
	case <-time.After(time.Second):
	}
	if err = tx.Commit(x.ctx); err != nil {
		t.Fatal(err)
	}
	if err = <-done; !errors.Is(err, domain.ErrPayoutNotDue) {
		t.Fatal(err)
	}
}
