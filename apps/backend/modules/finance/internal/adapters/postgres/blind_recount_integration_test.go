//go:build integration

package postgres_test

import (
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

// FR-007: the task list and per-student pending amounts must not give a pending
// recounter the expected amount of a disputed handover.
func TestBlindRecountTasksAndPendingAmounts(t *testing.T) {
	t.Parallel()
	x, clock := dayCloseFixture(t, at("2027-01-13", 10))
	other := domain.CashActor{Staff: value.NewID(), Treasurer: true}
	h := x.submit(t)
	h, _, err := x.store.ChangeHandover(x.ctx, x.counter, domain.HandoverCommand{Action: "count", ID: h.ID, Key: "short", Version: h.Version, Amount: 10000})
	if err != nil || h.State != "disputed" {
		t.Fatalf("dispute: %+v %v", h, err)
	}
	amount := func(a domain.CashActor) *value.Rupiah {
		t.Helper()
		tasks, err := x.store.Tasks(x.ctx, a, application.TaskFilter{Limit: 50, After: clock.Now().AddDate(0, 0, -30)})
		if err != nil {
			t.Fatal(err)
		}
		for _, task := range tasks {
			if task.Kind == "handover_disputed" {
				return task.Amount
			}
		}
		t.Fatalf("no disputed task in %+v", tasks)
		return nil
	}
	pending := func(counter value.ID) value.Rupiah {
		t.Helper()
		accounts, err := x.store.Repo.FindAccounts(x.ctx, application.AccountFilter{Counter: counter})
		if err != nil {
			t.Fatal(err)
		}
		var sum value.Rupiah
		for _, a := range accounts {
			sum += a.Pending
		}
		return sum
	}
	for name, a := range map[string]domain.CashActor{"second treasurer": other, "first counter": x.counter} {
		if got := amount(a); got != nil {
			t.Fatalf("%s reads the expected amount %d from the task list", name, *got)
		}
	}
	if got := pending(other.Staff); got != 0 {
		t.Fatalf("pending amounts give a pending recounter %d", got)
	}
	if teller, holder := pending(value.ID{}), pending(x.holder.Staff); teller != 15000 || holder != 15000 {
		t.Fatalf("pending hidden from a non-counter %d or the holder %d", teller, holder)
	}
	h, _, err = x.store.ChangeHandover(x.ctx, other, domain.HandoverCommand{Action: "count", ID: h.ID, Key: "recount", Version: h.Version, Amount: 12000})
	if err != nil {
		t.Fatal(err)
	}
	if got := amount(other); got == nil || *got != 15000 {
		t.Fatalf("after recounting: %v", got)
	}
	if got := pending(other.Staff); got != 15000 {
		t.Fatalf("pending after recounting = %d", got)
	}
	clock.set(at("2027-01-14", 10))
	if got := amount(x.counter); got == nil || *got != 15000 {
		t.Fatalf("after the window: %v", got)
	}
	if got := pending(x.counter.Staff); got != 15000 {
		t.Fatalf("pending after the window = %d", got)
	}
}

// FR-007, AC-034: a lock records staff custody, and withholds the amount from a
// caller who still has to count that staff member's handover.
func TestCustodyAtLockWithheldFromPendingCounter(t *testing.T) {
	t.Parallel()
	today := value.Today(&stepClock{now: at("2027-01-13", 14)})
	x, clock := dayCloseFixture(t, at("2027-01-13", 14))
	d := x.dayClose(t, application.DayCloseCommand{Action: "create", Key: "close", Date: today, Counts: closeCounts(0)})
	d = x.dayClose(t, application.DayCloseCommand{Action: "recount", Key: "recount", ID: d.ID, Version: d.Version, Counts: closeCounts(0)})
	clock.set(at("2027-01-14", 8))
	h := x.submit(t)
	lock := application.DayCloseCommand{Action: "lock", Key: "lock", ID: d.ID, Version: d.Version}
	for _, attempt := range []string{"lock", "replay"} {
		locked := x.dayClose(t, lock)
		if len(locked.Custody) != 1 || locked.Custody[0].Amount != 0 {
			t.Fatalf("%s response gives the counter %+v", attempt, locked.Custody)
		}
	}
	held := func(a domain.CashActor) value.Rupiah {
		t.Helper()
		rows, err := x.store.DayCloses(x.ctx, application.DayCloseFilter{ID: d.ID, Limit: 1, Actor: a})
		if err != nil || len(rows) != 1 || len(rows[0].Custody) != 1 {
			t.Fatalf("read: %+v %v", rows, err)
		}
		return rows[0].Custody[0].Amount
	}
	principal := domain.CashActor{Staff: value.NewID(), Principal: true}
	if held(x.counter) != 0 || held(principal) != 0 {
		t.Fatal("a pending counter reads custody at lock")
	}
	if held(x.holder) != 15000 || held(domain.CashActor{Staff: value.NewID(), Board: true}) != 15000 {
		t.Fatal("custody at lock not recorded for the holder and the board")
	}
	if _, _, err := x.store.ChangeHandover(x.ctx, x.counter, domain.HandoverCommand{Action: "count", ID: h.ID, Key: "count", Version: h.Version, Amount: h.Expected}); err != nil {
		t.Fatal(err)
	}
	if held(x.counter) != 15000 {
		t.Fatal("custody at lock still withheld after the count")
	}
}
