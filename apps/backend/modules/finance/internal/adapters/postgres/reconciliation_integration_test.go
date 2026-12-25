//go:build integration

package postgres_test

import (
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

func TestReconciliationBlocksLock(t *testing.T) {
	t.Parallel()
	x, _ := dayCloseFixture(t, at("2027-01-15", 14))
	scope, _ := tenancy.From(x.ctx)
	d := x.dayClose(t, application.DayCloseCommand{Action: "create", Key: "count", Date: value.Today(&stepClock{now: at("2027-01-15", 14)}), Counts: closeCounts(0)})
	d = x.dayClose(t, application.DayCloseCommand{Action: "recount", Key: "recount", ID: d.ID, Version: d.Version, Counts: closeCounts(0)})
	lock := application.DayCloseCommand{Action: "lock", Key: "lock", ID: d.ID, Version: d.Version}
	seed := func(unit value.ID, status string) {
		t.Helper()
		_, err := x.owner.Exec(t.Context(), `INSERT INTO finance.ledger_reconciliation(id,unit_id,run_id,started_at,finished_at,status,journals_checked,accounts_checked,postings_checked,difference_count,differences) VALUES($1,$2,$3,now(),now(),$4,1,2,2,0,'[]')`, value.NewID(), unit, value.NewID(), status)
		if err != nil {
			t.Fatal(err)
		}
	}
	seed(scope.Unit, "difference")
	seed(scope.Unit, "failed")
	if _, _, err := x.store.ChangeDayClose(x.ctx, x.counter, lock); !errors.Is(err, domain.ErrLedgerDifference) {
		t.Fatal(err)
	}
	seed(scope.Unit, "ok")
	seed(value.NewID(), "difference")
	x.dayClose(t, lock)
}
