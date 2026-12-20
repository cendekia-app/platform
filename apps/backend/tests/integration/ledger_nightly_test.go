//go:build integration

package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
)

// nightlyDB is a ledger database with a pool on the reconcile job's login and
// a log the job writes into.
type nightlyDB struct {
	*ledgerDB
	job *pgxpool.Pool
	log *bytes.Buffer
}

func newNightlyDB(t *testing.T) *nightlyDB {
	t.Helper()
	d := pg.NewDatabase(t)
	l := ledgerDBOn(t, d)
	job, err := db.OpenPool(context.Background(), d.ReconcileURL, finance.Name, 2)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(job.Close)
	return &nightlyDB{ledgerDB: l, job: job, log: &bytes.Buffer{}}
}

func (n *nightlyDB) nightly() ledger.Nightly {
	return ledger.Nightly{
		Pool: n.job, Clock: value.FixedClock{T: time.Date(2027, 1, 12, 18, 0, 0, 0, time.UTC)},
		Log: slog.New(slog.NewJSONHandler(n.log, nil)), Schema: finance.Name,
	}
}

// unitWithDeposit opens a unit with a custodian, a student and one deposit.
func (n *nightlyDB) unitWithDeposit(t *testing.T) (unit value.ID, student ledger.AccountID) {
	t.Helper()
	unit = value.NewID()
	cash, student := accounts(t, n.ledgerDB, unit)
	if _, err := n.post(t, unit, n.deposit(cash, student, 25_000)); err != nil {
		t.Fatal(err)
	}
	return unit, student
}

type runRow struct {
	status                       string
	journals, accounts, postings int32
	differenceCount              int32
	reason                       *string
	differences                  []map[string]any
}

func (n *nightlyDB) row(t *testing.T, run, unit value.ID) runRow {
	t.Helper()
	var (
		r   runRow
		raw []byte
	)
	if err := n.owner.QueryRow(context.Background(), `
		SELECT status, journals_checked, accounts_checked, postings_checked, difference_count, failure_reason,
		       differences
		FROM finance.ledger_reconciliation WHERE run_id = $1 AND unit_id = $2`, run, unit).
		Scan(&r.status, &r.journals, &r.accounts, &r.postings, &r.differenceCount, &r.reason, &raw); err != nil {
		t.Fatalf("run row for unit %s: %v", unit, err)
	}
	if err := json.Unmarshal(raw, &r.differences); err != nil {
		t.Fatal(err)
	}
	return r
}

// lines returns the job's log lines with message msg.
func (n *nightlyDB) lines(t *testing.T, msg string) []map[string]any {
	t.Helper()
	var out []map[string]any
	for line := range strings.SplitSeq(strings.TrimSpace(n.log.String()), "\n") {
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			t.Fatalf("log line %q: %v", line, err)
		}
		if m["msg"] == msg {
			out = append(out, m)
		}
	}
	return out
}

// AC-015: two clean units each get one ok row with counts, and the job logs
// that it finished.
func TestNightlyReconcileCleanUnits(t *testing.T) {
	t.Parallel()
	n := newNightlyDB(t)
	a, _ := n.unitWithDeposit(t)
	b, _ := n.unitWithDeposit(t)

	run, err := n.nightly().Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if run.Units != 2 || run.OK != 2 {
		t.Fatalf("run %+v, want 2 ok units", run)
	}
	for _, unit := range []value.ID{a, b} {
		r := n.row(t, run.ID, unit)
		if r.status != ledger.StatusOK || r.journals != 1 || r.accounts != 2 || r.postings != 2 ||
			r.differenceCount != 0 || len(r.differences) != 0 || r.reason != nil {
			t.Errorf("unit %s: %+v", unit, r)
		}
	}
	if got := n.count(t, "ledger_reconciliation"); got != 2 {
		t.Errorf("%d run rows, want 2", got)
	}
	done := n.lines(t, "ledger reconciliation finished")
	if len(done) != 1 || done[0]["level"] != "INFO" || done[0]["ok"] != float64(2) {
		t.Errorf("finished lines %v", done)
	}
	if bad := n.lines(t, "ledger reconciliation not ok"); len(bad) != 0 {
		t.Errorf("not ok lines %v, want none", bad)
	}
}

// AC-016: a tampered balance gives a difference row with balance_mismatch, one
// not ok line without personal data, and the balance is left as found.
func TestNightlyReconcileReportsTamperedBalance(t *testing.T) {
	t.Parallel()
	n := newNightlyDB(t)
	clean, _ := n.unitWithDeposit(t)
	tampered, student := n.unitWithDeposit(t)
	n.tamper(t, `UPDATE finance.ledger_account SET balance = balance + 1000 WHERE id = $1`, student)

	run, err := n.nightly().Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if r := n.row(t, run.ID, clean); r.status != ledger.StatusOK {
		t.Errorf("clean unit: %+v", r)
	}
	r := n.row(t, run.ID, tampered)
	if r.status != ledger.StatusDifference || r.differenceCount != 1 || len(r.differences) != 1 {
		t.Fatalf("tampered unit: %+v", r)
	}
	d := r.differences[0]
	if d["check"] != ledger.CheckBalanceMismatch || d["accountId"] != student.String() ||
		d["expected"] != float64(25_000) || d["actual"] != float64(26_000) {
		t.Errorf("difference %v", d)
	}
	bad := n.lines(t, "ledger reconciliation not ok")
	if len(bad) != 1 {
		t.Fatalf("not ok lines %v, want one", bad)
	}
	keys := make([]string, 0, len(bad[0]))
	for k := range bad[0] {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	want := []string{"difference_count", "level", "msg", "run_id", "schema", "status", "time", "unit_id"}
	if !slices.Equal(keys, want) || bad[0]["level"] != "ERROR" || bad[0]["unit_id"] != tampered.String() {
		t.Errorf("not ok line %v, want only the fields %v", bad[0], want)
	}
	if got := n.account(t, tampered, student).Balance; got != 26_000 {
		t.Errorf("balance %d after the run, want 26000 left as found", got)
	}
}

// AC-017: a unit that times out gets a failed row with reason timeout, and the
// units around it still get ok rows.
func TestNightlyReconcileTimeoutSkipsToNextUnit(t *testing.T) {
	t.Parallel()
	n := newNightlyDB(t)
	units := make([]value.ID, 0, 3)
	for range 3 {
		u, _ := n.unitWithDeposit(t)
		units = append(units, u)
	}
	// The job reconciles units in ID order; the second of them hangs.
	slices.SortFunc(units, func(a, b value.ID) int { return bytes.Compare(a[:], b[:]) })
	slow := units[1]
	job := n.nightly()
	job.Timeout = 2 * time.Second
	job.Check = func(ctx context.Context, tx pgx.Tx, unit value.ID) (ledger.Report, error) {
		if unit == slow {
			<-ctx.Done()
			return ledger.Report{}, ctx.Err()
		}
		return ledger.Reconcile(ctx, tx, unit)
	}

	run, err := job.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if run.Units != 3 || run.OK != 2 || run.Failed != 1 {
		t.Fatalf("run %+v, want 2 ok and 1 failed", run)
	}
	if r := n.row(t, run.ID, slow); r.status != ledger.StatusFailed || r.reason == nil || *r.reason != "timeout" {
		t.Errorf("slow unit: %+v", r)
	}
	for _, u := range []value.ID{units[0], units[2]} {
		if r := n.row(t, run.ID, u); r.status != ledger.StatusOK {
			t.Errorf("unit %s: %+v", u, r)
		}
	}
	if bad := n.lines(t, "ledger reconciliation not ok"); len(bad) != 1 || bad[0]["unit_id"] != slow.String() {
		t.Errorf("not ok lines %v, want one for the slow unit", bad)
	}
}

// The job's login reads the ledger and appends run rows only: it cannot post,
// and without a scope it sees no unit's rows.
func TestNightlyLoginCannotWriteTheLedger(t *testing.T) {
	t.Parallel()
	n := newNightlyDB(t)
	unit, _ := n.unitWithDeposit(t)
	ctx := context.Background()
	if err := db.CheckRole(ctx, n.job.Config().ConnString()); err != nil {
		t.Fatalf("reconcile login: %v", err)
	}
	var seen int
	if err := n.job.QueryRow(ctx, `SELECT count(*) FROM ledger_account`).Scan(&seen); err != nil || seen != 0 {
		t.Errorf("unscoped read saw %d accounts (%v), want 0", seen, err)
	}
	_, err := n.job.Exec(ctx, `INSERT INTO ledger_journal (id, unit_id, source, source_ref, posted_on, recorded_by,
		recorded_at) VALUES ($1, $2, 'x', $1, '2027-01-12', $1, now())`, value.NewID(), unit)
	if !refused(err) {
		t.Errorf("insert journal as the reconcile login: %v, want permission denied", err)
	}
}

// AC-015: even with the shared run ID, a scoped login sees only its own row.
func TestNightlyRunIsolation(t *testing.T) {
	t.Parallel()
	n := newNightlyDB(t)
	a, _ := n.unitWithDeposit(t)
	b, _ := n.unitWithDeposit(t)
	run, err := n.nightly().Run(t.Context())
	if err != nil || run.OK != 2 {
		t.Fatalf("run %+v, err %v", run, err)
	}
	for role, pool := range map[string]*pgxpool.Pool{"app": n.pool, "reconcile": n.job} {
		for _, unit := range []value.ID{a, b} {
			err := inUnit(t.Context(), pool, unit, true, func(tx pgx.Tx) error {
				var total, own int
				err := tx.QueryRow(t.Context(), `SELECT count(*), count(*) FILTER (WHERE unit_id = $2)
					FROM ledger_reconciliation WHERE run_id = $1`, run.ID, unit).Scan(&total, &own)
				if err == nil && (total != 1 || own != 1) {
					t.Errorf("%s saw %d rows including %d of its own", role, total, own)
				}
				return err
			})
			if err != nil {
				t.Fatalf("%s read: %v", role, err)
			}
		}
	}
}

// A difference cannot become visible between the close's check and its commit.
func TestNightlyReconcileWaitsForClose(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	n := newNightlyDB(t)
	unit, student := n.unitWithDeposit(t)
	n.tamper(t, `UPDATE finance.ledger_account SET balance=balance+1 WHERE id=$1`, student)
	tx, err := n.owner.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err = tx.Exec(ctx, `SELECT 1 FROM finance.ledger_period WHERE unit_id=$1 FOR UPDATE`, unit); err != nil {
		t.Fatal(err)
	}
	if _, err = n.job.Exec(ctx, `SET lock_timeout='200ms'`); err != nil {
		t.Fatal(err)
	}
	_, err = n.nightly().Run(ctx)
	var e *pgconn.PgError
	if !errors.As(err, &e) || e.Code != "55P03" {
		t.Fatalf("expected period lock timeout, got %v", err)
	}
	if err = tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	run, err := n.nightly().Run(ctx)
	if err != nil || run.Difference != 1 {
		t.Fatal(run, err)
	}
}
