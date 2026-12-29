//go:build integration

package postgres_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

type usageStaff struct {
	treasurers, teachers []value.ID
}

func (s usageStaff) MembersWithRole(_ context.Context, role string) ([]value.ID, error) {
	if role != "treasurer" {
		return nil, domain.ErrForbidden
	}
	return s.treasurers, nil
}
func (s usageStaff) HomeroomsOn(_ context.Context, days []value.Date) ([]value.ID, error) {
	if len(days) == 0 {
		return nil, nil
	}
	return s.teachers, nil
}

func usageStep(repo *postgres.SavingsRepository, clock value.Clock, staff usageStaff) application.Usage {
	return application.Usage{Clock: clock, Store: repo, Roles: staff, Roster: staff, Settings: channelSettings{allowed: []string{"collective"}}}
}

// AC-009 and AC-019. Start at midnight on Monday in Jakarta, while UTC is still Sunday.
func TestUsageThreeUnitsAcrossYear(t *testing.T) {
	d := pg.NewDatabase(t)
	migrateAll(t, d.OwnerURL)
	pool, err := db.OpenPool(t.Context(), d.WorkerURL, "finance", 2)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	clock := &stepClock{}
	repo := postgres.NewSavingsRepository(pool, clock)
	staff := usageStaff{treasurers: []value.ID{value.NewID(), value.NewID()}}
	for range 30 {
		staff.teachers = append(staff.teachers, value.NewID())
	}
	units := make([]entitlement.ActiveUnit, 3)
	for i := range units {
		unit := value.NewID()
		units[i] = entitlement.ActiveUnit{Unit: unit, Foundation: value.NewID()}
		clearFixture(t, d.Owner, unit, repo)
		ctx := tenancy.With(t.Context(), tenancy.Scope{Unit: unit, Write: true, Subject: "teacher"})
		ids := make([]value.ID, 6)
		for j := range ids {
			ids[j] = value.NewID()
		}
		if _, err = d.Owner.Exec(ctx, `INSERT INTO finance.savings_account(id,unit_id,student_id) SELECT id,$2,gen_random_uuid() FROM unnest($1::uuid[]) AS id`, ids, unit); err != nil {
			t.Fatal(err)
		}
		for day := range 5 {
			clock.set(at("2026-12-28", 10+24*day))
			for j := range 5 {
				f := &directory{staff: staff.teachers[day*5+j], class: value.NewID()}
				store := postgres.PendingStore{ReceiptNames: receiptNames, Repo: repo, Directory: f, Numbers: f}
				n := 6
				if j >= 3 {
					n = 5
				}
				sub := domain.Submission{CollectiveDeposit: deposit(fmt.Sprintf("day-%d-%d", day, j), ids[:n]), Class: f.class}
				for k := range sub.Lines {
					sub.Lines[k].Amount = 30000
				}
				if _, err := store.Submit(ctx, sub); err != nil {
					t.Fatal(err)
				}
			}
			if _, err = d.Owner.Exec(ctx, `INSERT INTO finance.day_close(unit_id,id,business_date,status,opening_amount,expected_amount,counted_amount,journal_mark,created_by,locked_by,locked_at,staff_custody,report_number)
 VALUES($1,gen_random_uuid(),$2,'locked',0,0,0,0,$3,$4,$5,'[]',$6)`, unit, value.Today(clock), staff.treasurers[0], staff.treasurers[1], clock.Now(), fmt.Sprint(day)); err != nil {
				t.Fatal(err)
			}
		}
	}
	clock.set(at("2027-01-04", 0).UTC())
	step := usageStep(repo, clock, staff)
	start := time.Now()
	if err := step.Run(t.Context(), units); err != nil {
		t.Fatal(err)
	}
	elapsed := time.Since(start)
	t.Logf("three units: %v", elapsed)
	if elapsed > time.Minute {
		t.Fatal("over budget")
	}
	clock.set(clock.Now().Add(time.Hour))
	if err := step.Run(t.Context(), units); err != nil {
		t.Fatal(err)
	}
	var weeks, school, holiday int
	err = d.Owner.QueryRow(t.Context(), `SELECT count(*),count(*) FILTER(WHERE week_start='2026-12-28' AND treasurers_total=2 AND treasurers_active=2 AND homeroom_total=30 AND homeroom_active=25 AND open_days=5 AND daily_closes=5 AND deposits_count=140 AND deposits_total=4200000 AND unexplained_differences=0 AND computed_at=$1),count(*) FILTER(WHERE week_start='2027-01-04' AND open_days=0 AND homeroom_total=0) FROM finance.pilot_usage_week`, clock.Now()).Scan(&weeks, &school, &holiday)
	if err != nil || weeks != 6 || school != 3 || holiday != 3 {
		t.Fatalf("weeks=%d school=%d holiday=%d: %v", weeks, school, holiday, err)
	}
}

func measureUsage(t *testing.T, x cashFixture, clock value.Clock) {
	t.Helper()
	scope, _ := tenancy.From(x.ctx)
	staff := usageStaff{treasurers: []value.ID{x.counter.Staff}, teachers: []value.ID{x.holder.Staff}}
	if err := usageStep(x.store.Repo, clock, staff).Run(t.Context(), []entitlement.ActiveUnit{{Unit: scope.Unit, Foundation: value.NewID()}}); err != nil {
		t.Fatal(err)
	}
}

// AC-010. A lock alone does not explain the difference.
func TestUsageBookedAndUnbookedDifferences(t *testing.T) {
	x, clock := dayCloseFixture(t, at("2027-01-11", 14))
	x.closeHandover(t, "first")
	d := x.dayClose(t, application.DayCloseCommand{Action: "create", Key: "count", Date: value.Today(clock), Counts: closeCounts(10000), Counted: 10000})
	x.dayClose(t, application.DayCloseCommand{Action: "lock", Key: "lock", ID: d.ID, Version: d.Version, Note: "Selisih kas"})
	scope, _ := tenancy.From(x.ctx)
	if _, err := x.owner.Exec(x.ctx, `INSERT INTO finance.day_close(unit_id,id,business_date,status,opening_amount,expected_amount,counted_amount,journal_mark,created_by,locked_by,locked_at,staff_custody,report_number)
 VALUES($1,gen_random_uuid(),'2027-01-12','locked',10000,10000,8000,0,$2,$2,$3,'[]','BA/2')`, scope.Unit, x.counter.Staff, clock.Now().Add(24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, err := x.owner.Exec(x.ctx, `INSERT INTO finance.ledger_reconciliation(id,unit_id,run_id,started_at,status,journals_checked,accounts_checked,postings_checked,difference_count)
 VALUES(gen_random_uuid(),$1,gen_random_uuid(),'2027-01-10 17:00Z','difference',1,2,2,1)`, scope.Unit); err != nil {
		t.Fatal(err)
	}
	clock.set(at("2027-01-13", 1))
	measureUsage(t, x, clock)
	var n int
	if err := x.owner.QueryRow(x.ctx, "SELECT unexplained_differences FROM finance.pilot_usage_week WHERE open_days=2 AND daily_closes=2").Scan(&n); err != nil || n != 2 {
		t.Fatalf("differences=%d: %v", n, err)
	}
}

// Taking back a fee entry is no savings activity, so it opens no school day. Taking back a savings entry does.
func TestUsageReversedFeeOpensNoDay(t *testing.T) {
	x, clock := dayCloseFixture(t, at("2027-01-11", 14))
	scope, _ := tenancy.From(x.ctx)
	tx, err := x.owner.Begin(x.ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(x.ctx) }()
	// Only the journals' dates and sources matter here, so they carry no postings to balance.
	if _, err := tx.Exec(x.ctx, `SET LOCAL session_replication_role = replica`); err != nil {
		t.Fatal(err)
	}
	for day, source := range map[string]string{"2027-01-12": "finance.fee_payment", "2027-01-13": "finance.gateway_settlement", "2027-01-14": "finance.deposit"} {
		if _, err := tx.Exec(x.ctx, `WITH booked AS (
  INSERT INTO finance.ledger_journal(id,unit_id,source,source_ref,posted_on,recorded_by) VALUES(gen_random_uuid(),$1,$2,gen_random_uuid(),'2026-12-01',$3) RETURNING id)
 INSERT INTO finance.ledger_journal(id,unit_id,source,source_ref,posted_on,recorded_by,reversal_of,reason,correction_id,requested_by,approved_by)
 SELECT gen_random_uuid(),$1,'ledger.reversal',id,$4::date,$3,id,'Tercatat dua kali',gen_random_uuid(),$3,gen_random_uuid() FROM booked`,
			scope.Unit, source, x.counter.Staff, day); err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Commit(x.ctx); err != nil {
		t.Fatal(err)
	}
	var before, after int
	const opened = `SELECT count(DISTINCT posted_on) FROM finance.ledger_journal WHERE posted_on BETWEEN '2027-01-11' AND '2027-01-17' AND source NOT IN ('ledger.reversal')`
	if err := x.owner.QueryRow(x.ctx, opened).Scan(&before); err != nil {
		t.Fatal(err)
	}
	clock.set(at("2027-01-15", 1))
	measureUsage(t, x, clock)
	if err := x.owner.QueryRow(x.ctx, `SELECT open_days FROM finance.pilot_usage_week WHERE week_start='2027-01-11'`).Scan(&after); err != nil || after != before+1 {
		t.Fatalf("open days=%d, want %d: %v", after, before+1, err)
	}
}

func TestUsageCorrectedDeposit(t *testing.T) {
	clock := value.FixedClock{T: at("2027-01-11", 14)}
	x := cashSetupClock(t, clock)
	h := x.submit(t)
	if _, _, err := x.store.ChangeHandover(x.ctx, x.counter, domain.HandoverCommand{Action: "count", Key: "short", ID: h.ID, Amount: 5000, Version: 1}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := x.store.ChangeHandover(x.ctx, x.holder, domain.HandoverCommand{Action: "correct", Key: "fix", ID: h.ID, Line: x.line, Amount: 5000, Note: "Jumlah keliru", Version: 2}); err != nil {
		t.Fatal(err)
	}
	measureUsage(t, x, clock)
	var amount value.Rupiah
	if err := x.owner.QueryRow(x.ctx, "SELECT deposits_total FROM finance.pilot_usage_week WHERE deposits_count=1 AND treasurers_active=1 AND homeroom_active=1").Scan(&amount); err != nil || amount != 5000 {
		t.Fatalf("corrected=%d: %v", amount, err)
	}
}
