//go:build integration

package postgres_test

import (
	"encoding/json"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

// weekOfSignals records, at one moment, what the weekly report counts. Foreign keys are off: only the report reads it.
const weekOfSignals = `WITH u AS (SELECT unit_id AS unit FROM finance.ledger_account LIMIT 1),
 reversal AS (INSERT INTO finance.ledger_journal(id,unit_id,source,source_ref,posted_on,recorded_by,recorded_at,reversal_of,reason,correction_id,requested_by,approved_by)
  SELECT gen_random_uuid(),unit,'ledger.reversal',gen_random_uuid(),$1::timestamptz::date,$2,$1,gen_random_uuid(),'Salah catat nominal',gen_random_uuid(),$2,gen_random_uuid()
  FROM u,generate_series(1,2) RETURNING unit_id,id,posted_on),
 posting AS (INSERT INTO finance.ledger_posting(id,unit_id,journal_id,line,account_id,amount,posted_on,balance_after)
  SELECT gen_random_uuid(),unit_id,id,line,gen_random_uuid(),CASE line WHEN 1 THEN 5000 ELSE -5000 END,posted_on,0 FROM reversal,generate_series(1,2) line),
 correction AS (INSERT INTO finance.deposit_correction(id,unit_id,deposit_line_id,original_amount,corrected_amount,reason,status,requested_by,requested_at,decided_by,decided_at,adjustment_journal_id,receipt_id,receipt_number,net_amount,balance_after,issued_on)
  SELECT gen_random_uuid(),unit,gen_random_uuid(),10000,12000,'Salah catat nominal','approved',$3,$1,gen_random_uuid(),$1,gen_random_uuid(),gen_random_uuid(),gen_random_uuid()::text,2000,12000,$1::timestamptz::date FROM u),
 handed AS (INSERT INTO finance.handover(id,unit_id,custody_account_id,holder_staff_id,created_by,business_date,status,expected_amount)
  SELECT gen_random_uuid(),unit,gen_random_uuid(),$3,$3,$1::timestamptz::date,'disputed',10000 FROM u RETURNING unit_id,id),
 counted AS (INSERT INTO finance.handover_count(id,unit_id,handover_id,counted_amount,expected_amount,counted_by,counted_at,version)
  SELECT gen_random_uuid(),unit_id,id,9000,10000,$2,$1,1 FROM handed)
 INSERT INTO finance.pin_failure(id,unit_id,request_id,guardian_id,desk_staff_id,outcome,at)
  SELECT gen_random_uuid(),unit,gen_random_uuid(),gen_random_uuid(),$4,'incorrect',$1 FROM u,generate_series(1,3)`

// 0014 AC-011: the report counts what each person did between Monday and Sunday, and nothing of the weeks around it.
func TestWeeklyReportCountsEachPerson(t *testing.T) {
	t.Parallel()
	x := cashSetupClock(t, &stepClock{now: at("2027-01-15", 14)})
	reverser, teacher, teller := value.NewID(), value.NewID(), value.NewID()
	err := pgx.BeginFunc(x.ctx, x.owner, func(tx pgx.Tx) error {
		if _, err := tx.Exec(x.ctx, "SET LOCAL session_replication_role = replica"); err != nil {
			return err
		}
		for _, day := range []string{"2027-01-10", "2027-01-13", "2027-01-18"} {
			if _, err := tx.Exec(x.ctx, weekOfSignals, at(day, 9), reverser, teacher, teller); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	monday, err := value.ParseDate("2027-01-11")
	if err != nil {
		t.Fatal(err)
	}
	if err := x.store.Repo.Snapshot(x.ctx, monday); err != nil {
		t.Fatal(err)
	}
	var raw []byte
	if err := x.owner.QueryRow(x.ctx, "SELECT staff FROM finance.weekly_report WHERE week_start='2027-01-11'").Scan(&raw); err != nil {
		t.Fatal(err)
	}
	var signals []application.WeeklySignal
	if err := json.Unmarshal(raw, &signals); err != nil {
		t.Fatal(err)
	}
	got := map[value.ID]application.WeeklySignal{}
	for _, s := range signals {
		got[s.Staff] = s
	}
	for _, want := range []application.WeeklySignal{
		{Staff: reverser, Reversals: 2, Reversed: 10000, Counter: 1},
		{Staff: teacher, Corrections: 1, Up: 2000, Holder: 1, Late: 1},
		{Staff: teller, Failures: 3},
	} {
		if got[want.Staff] != want {
			t.Errorf("got %+v, want %+v", got[want.Staff], want)
		}
	}
	if len(got) != 3 {
		t.Errorf("%d people in the report, want 3", len(got))
	}
}
