//go:build integration

package postgres_test

import (
	"context"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/setting"
)

func TestSavingsTasks(t *testing.T) {
	t.Parallel()
	x, clock := dayCloseFixture(t, at("2027-01-13", 14))
	q := application.TaskFilter{Limit: 10}
	if rows, err := x.store.Tasks(x.ctx, x.counter, q); err != nil || len(rows) != 0 {
		t.Fatalf("empty: %+v %v", rows, err)
	}
	h := x.resolveDispute(t, 5000, nil)
	clock.set(at("2027-01-14", 10))
	scope, _ := tenancy.From(x.ctx)
	for _, state := range []string{"open", "disputed"} {
		_, err := x.owner.Exec(x.ctx, `INSERT INTO finance.handover(unit_id,id,custody_account_id,holder_staff_id,created_by,business_date,status,expected_amount,created_at)
 VALUES($1,$2,$3,$4,$4,$5,$6,9999,$7)`, scope.Unit, value.NewID(), x.cash, value.NewID(), value.Today(clock), state, clock.Now())
		if err != nil {
			t.Fatal(err)
		}
		if state == "open" {
			// A second account is required for the second pending handover.
			id := value.NewID()
			_, err = x.owner.Exec(x.ctx, `INSERT INTO finance.ledger_account(unit_id,id,kind,holder_kind,holder_id,normal_side) VALUES($1,$2,'custody_cash','staff',$3,'debit')`, scope.Unit, id, value.NewID())
			if err != nil {
				t.Fatal(err)
			}
			x.cash = id
		}
	}
	rows, err := x.store.Tasks(x.ctx, x.counter, q)
	if err != nil || len(rows) != 4 {
		t.Fatalf("tasks: %+v %v", rows, err)
	}
	kinds := map[string]bool{}
	for i, r := range rows {
		kinds[r.Kind] = true
		if i > 0 && r.Since.Before(rows[i-1].Since) {
			t.Fatal("task order")
		}
		if r.Kind == "handover_awaiting_count" && r.Amount != nil {
			t.Fatal("disclosed amount")
		}
		if r.Kind == "shortage_open" && (r.Target == nil || *r.Target != *h.DifferenceID || r.Amount == nil || *r.Amount != 10000) {
			t.Fatal("shortage")
		}
	}
	if len(kinds) != 4 {
		t.Fatal(kinds)
	}
	q.After = rows[0].Since
	if rows[0].Target != nil {
		q.ID = *rows[0].Target
	}
	if page, err := x.store.Tasks(x.ctx, x.counter, q); err != nil || len(page) != 3 {
		t.Fatalf("cursor %v %d", err, len(page))
	}
}

type taskSettings struct{ setting.Service }

func (taskSettings) Policy(_ context.Context, key string, on value.Date, out any) error {
	if key != "finance.day_close_time" {
		return nil
	}
	cutoff := out.(*setting.TimeOfDay)
	cutoff.Hour = 16
	return nil
}
func TestSavingsTasksCloseCutoff(t *testing.T) {
	t.Parallel()
	x, clock := dayCloseFixture(t, at("2027-01-13", 15))
	x.store.Settings = taskSettings{}
	q := application.TaskFilter{Limit: 2}
	if rows, err := x.store.Tasks(x.ctx, x.counter, q); err != nil || len(rows) != 0 {
		t.Fatalf("early close: %+v %v", rows, err)
	}
	clock.set(at("2027-01-13", 16))
	rows, err := x.store.Tasks(x.ctx, x.counter, q)
	if err != nil || len(rows) != 1 || !rows[0].Since.Equal(clock.Now()) {
		t.Fatalf("due: %+v %v", rows, err)
	}
}
