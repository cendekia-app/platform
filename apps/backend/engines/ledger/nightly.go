package ledger

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// UnitTimeout is how long the nightly job gives one unit before it records the
// unit as failed and moves on (spec 0011).
const UnitTimeout = 30 * time.Minute

// The ledger_reconciliation status values.
const (
	StatusOK         = "ok"
	StatusDifference = "difference"
	StatusFailed     = "failed"
)

// reconcileSubject is the tenancy subject of the job's transactions.
const reconcileSubject = "job:reconcile"

// Nightly runs Reconcile for every unit that has ledger accounts, one unit at a
// time, and appends one ledger_reconciliation row per unit. Pool connects as a
// member of cendekia_reconcile. It never writes journals or locks accounts, so
// it does not hold up daytime postings.
type Nightly struct {
	Pool  *pgxpool.Pool
	Clock value.Clock
	Log   *slog.Logger
	// Schema names the module schema in log lines.
	Schema string
	// Timeout bounds one unit; zero means UnitTimeout.
	Timeout time.Duration
	// Check reconciles one unit; nil means Reconcile.
	Check func(ctx context.Context, tx pgx.Tx, unit value.ID) (Report, error)
}

// Run is the outcome of one nightly run.
type Run struct {
	ID         value.ID
	Units      int
	OK         int
	Difference int
	Failed     int
}

// Run reconciles every unit and returns the counts. A unit that errors or
// times out gets a failed row and the run goes on. Run returns an error only
// when it cannot list the units, cannot record a unit's row, or ctx ends.
func (n Nightly) Run(ctx context.Context) (Run, error) {
	run := Run{ID: value.NewID()}
	started := time.Now()
	units, err := n.units(ctx)
	if err != nil {
		return run, err
	}
	for _, unit := range units {
		if err := ctx.Err(); err != nil {
			return run, fmt.Errorf("ledger: reconcile run: %w", err)
		}
		status, err := n.unit(ctx, run.ID, unit)
		if err != nil {
			return run, err
		}
		run.Units++
		switch status {
		case StatusOK:
			run.OK++
		case StatusDifference:
			run.Difference++
		default:
			run.Failed++
		}
	}
	n.Log.InfoContext(ctx, "ledger reconciliation finished",
		slog.String("schema", n.Schema), slog.String("run_id", run.ID.String()),
		slog.Int("units", run.Units), slog.Int("ok", run.OK), slog.Int("difference", run.Difference),
		slog.Int("failed", run.Failed), slog.Int64("duration_ms", time.Since(started).Milliseconds()))
	return run, nil
}

// units lists the units that have ledger accounts. The function behind it is
// the only call that sees past the tenancy policies, and it returns IDs only.
func (n Nightly) units(ctx context.Context) ([]value.ID, error) {
	rows, err := n.Pool.Query(ctx, "SELECT unit FROM ledger_reconcile_units() AS unit")
	if err != nil {
		return nil, fmt.Errorf("ledger: list units: %w", err)
	}
	units, err := pgx.CollectRows(rows, pgx.RowTo[value.ID])
	if err != nil {
		return nil, fmt.Errorf("ledger: list units: %w", err)
	}
	return units, nil
}

// unit reconciles one unit, records its row and logs it when it is not ok.
func (n Nightly) unit(ctx context.Context, runID, unit value.ID) (string, error) {
	row := reconciliation{run: runID, unit: unit, started: n.Clock.Now()}
	report, err := n.check(ctx, unit)
	row.finished = n.Clock.Now()
	switch {
	case err != nil:
		if ctx.Err() != nil {
			return "", fmt.Errorf("ledger: reconcile run: %w", ctx.Err())
		}
		row.status, row.reason = StatusFailed, failureReason(err)
	case report.DifferenceCount > 0:
		row.status, row.report = StatusDifference, report
	default:
		row.status, row.report = StatusOK, report
	}
	if err := n.record(ctx, row); err != nil {
		return "", err
	}
	if row.status != StatusOK {
		n.Log.ErrorContext(ctx, "ledger reconciliation not ok",
			slog.String("unit_id", unit.String()), slog.String("schema", n.Schema),
			slog.String("run_id", runID.String()), slog.String("status", row.status),
			slog.Int("difference_count", int(row.report.DifferenceCount)))
	}
	return row.status, nil
}

// check runs the unit's checks in a REPEATABLE READ READ ONLY transaction with
// the unit's read scope, under the per-unit timeout.
func (n Nightly) check(ctx context.Context, unit value.ID) (Report, error) {
	timeout := n.Timeout
	if timeout <= 0 {
		timeout = UnitTimeout
	}
	ctx, cancel := context.WithTimeoutCause(ctx, timeout, errUnitTimeout)
	defer cancel()
	ctx = tenancy.With(ctx, tenancy.Scope{Subject: reconcileSubject, Unit: unit})
	tx, err := n.Pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return Report{}, n.timedOut(ctx, fmt.Errorf("ledger: reconcile begin: %w", err))
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	if err := db.ScopeTx(ctx, tx); err != nil {
		return Report{}, n.timedOut(ctx, err)
	}
	check := n.Check
	if check == nil {
		check = Reconcile
	}
	report, err := check(ctx, tx, unit)
	if err != nil {
		return Report{}, n.timedOut(ctx, err)
	}
	return report, nil
}

// errUnitTimeout is the cause of a unit's context when its timeout ends it.
var errUnitTimeout = errors.New("ledger: unit reconciliation timed out")

// timedOut marks err as the unit's timeout when the unit's context ended that way.
func (Nightly) timedOut(ctx context.Context, err error) error {
	if errors.Is(context.Cause(ctx), errUnitTimeout) {
		return fmt.Errorf("%w: %w", errUnitTimeout, err)
	}
	return err
}

// failureReason says why a unit failed in a few words, without the error's
// text, which may quote data.
func failureReason(err error) string {
	var pg *pgconn.PgError
	switch {
	case errors.Is(err, errUnitTimeout):
		return "timeout"
	case errors.Is(err, errReconcileScope):
		return "scope"
	case errors.As(err, &pg):
		return "database error " + pg.Code
	default:
		return "error"
	}
}

// reconciliation is one ledger_reconciliation row before it is written.
type reconciliation struct {
	run, unit         value.ID
	started, finished time.Time
	status, reason    string
	report            Report
}

// differenceJSON is a ReconciliationDifference as the row stores it.
type differenceJSON struct {
	Check    string    `json:"check"`
	Journal  *value.ID `json:"journalId,omitempty"`
	Account  *value.ID `json:"accountId,omitempty"`
	Posting  *value.ID `json:"postingId,omitempty"`
	Expected int64     `json:"expected"`
	Actual   int64     `json:"actual"`
}

// LockPublication serializes day close with publication even before the first
// journal creates a period row. Always take this before the period row lock.
func LockPublication(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('ledger.close:' || tenancy.current_unit()::text, 0))`)
	if err != nil {
		return fmt.Errorf("lock ledger publication: %w", err)
	}
	return nil
}

// record appends the unit's row in a short transaction with the unit's write
// scope. It uses a context the unit's timeout cannot end, so a timed-out unit
// still gets its failed row.
func (n Nightly) record(ctx context.Context, r reconciliation) error {
	differences, err := json.Marshal(differencesJSON(r.report.Differences))
	if err != nil {
		return fmt.Errorf("ledger: reconcile record: %w", err)
	}
	var reason *string
	if r.reason != "" {
		reason = &r.reason
	}
	ctx = tenancy.With(ctx, tenancy.Scope{Subject: reconcileSubject, Unit: r.unit, Write: true})
	err = pgx.BeginFunc(ctx, n.Pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		if err := LockPublication(ctx, tx); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "SELECT ledger_reconcile_lock_period()"); err != nil {
			return fmt.Errorf("lock reconciliation period: %w", err)
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO ledger_reconciliation (id, unit_id, run_id, started_at, finished_at, status,
			    journals_checked, accounts_checked, postings_checked, difference_count, failure_reason, differences)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
			value.NewID(), r.unit, r.run, r.started, r.finished, r.status, r.report.JournalsChecked,
			r.report.AccountsChecked, r.report.PostingsChecked, r.report.DifferenceCount, reason, differences)
		if err != nil {
			return fmt.Errorf("insert: %w", err)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("ledger: reconcile record: %w", err)
	}
	return nil
}

func differencesJSON(ds []Difference) []differenceJSON {
	out := make([]differenceJSON, 0, len(ds))
	for _, d := range ds {
		out = append(out, differenceJSON{
			Check: d.Check, Journal: idOrNil(d.Journal), Account: idOrNil(d.Account),
			Posting: idOrNil(d.Posting), Expected: int64(d.Expected), Actual: int64(d.Actual),
		})
	}
	return out
}

func idOrNil(id value.ID) *value.ID {
	if id == (value.ID{}) {
		return nil
	}
	return &id
}
