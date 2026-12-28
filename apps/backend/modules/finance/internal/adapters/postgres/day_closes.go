package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

// ClosingReportSeries is the number series of every closing report (FR-023).
const ClosingReportSeries = "finance.closing_report"

// DayCloseOrderError says which earlier business date still has postings.
type DayCloseOrderError struct{ Date value.Date }

func (e DayCloseOrderError) Error() string { return fmt.Sprintf("%s: %s", domain.ErrDayOrder, e.Date) }
func (DayCloseOrderError) Unwrap() error   { return domain.ErrDayOrder }

const dayCloseSelect = `SELECT c.id,c.business_date,c.status,c.opening_amount,c.expected_amount,c.counted_amount,c.lines,
 c.journal_mark,c.count_attempts,coalesce(c.note,''),coalesce(c.report_number,''),c.staff_custody,c.created_by,c.created_at,
 c.locked_by,c.locked_at,c.version,
 (SELECT coalesce(jsonb_agg(DISTINCT n.counted_by),'[]'::jsonb) FROM day_close_count n WHERE n.day_close_id=c.id AND n.attempt>1),
 (SELECT n.denominations FROM day_close_count n WHERE n.day_close_id=c.id ORDER BY n.attempt DESC LIMIT 1),
 (SELECT jsonb_agg(jsonb_build_object('Stream',s.stream,'Opening',s.opening_amount,'Expected',s.expected_amount,'Counted',s.counted_amount) ORDER BY s.stream DESC)
  FROM day_close_stream s WHERE s.day_close_id=c.id AND s.attempt=c.count_attempts)
 FROM day_close c WHERE `

type storedLine struct {
	Kind   string
	Amount value.Rupiah
	Count  int32
}

type storedCount struct {
	Value    value.Rupiah
	Form     string
	Quantity int32
}

type storedCustody struct {
	Account, Staff value.ID
	Amount         value.Rupiah
}

func scanDayClose(row pgx.Row) (domain.DayClose, error) {
	var d domain.DayClose
	var lines, custody, counts, streams []byte
	var lockedBy *value.ID
	err := row.Scan(&d.ID, &d.Date, &d.Status, &d.Opening, &d.Expected, &d.Counted, &lines, &d.Mark, &d.Attempts, &d.Note, &d.Report,
		&custody, &d.CreatedBy, &d.Created, &lockedBy, &d.Locked, &d.Version, &d.Recounters, &counts, &streams)
	if errors.Is(err, pgx.ErrNoRows) {
		return d, domain.ErrCashMissing
	}
	if err != nil {
		return d, fmt.Errorf("read day close: %w", err)
	}
	if _, err := ledger.ExactSum(0, d.Opening); err != nil {
		return d, err
	}
	if _, err := ledger.ExactSum(d.Counted, -d.Expected); err != nil {
		return d, err
	}
	if lockedBy != nil {
		d.LockedBy = *lockedBy
	}
	var sl []storedLine
	var sc []storedCount
	var cu []storedCustody
	for _, part := range []struct {
		raw []byte
		to  any
	}{{lines, &sl}, {counts, &sc}, {custody, &cu}, {streams, &d.Streams}} {
		if len(part.raw) == 0 {
			continue
		}
		if err = json.Unmarshal(part.raw, part.to); err != nil {
			return d, fmt.Errorf("decode day close: %w", err)
		}
	}
	if err = exactStreams(d.Streams); err != nil {
		return d, err
	}
	for _, l := range sl {
		if _, err := ledger.ExactSum(0, l.Amount); err != nil {
			return d, err
		}
		d.Lines = append(d.Lines, domain.CloseLine(l))
	}
	for _, c := range sc {
		d.Denominations = append(d.Denominations, domain.DenominationCount{Denomination: domain.Denomination{Value: c.Value, Form: c.Form}, Quantity: c.Quantity})
	}
	for _, c := range cu {
		if _, err := ledger.ExactSum(0, c.Amount); err != nil {
			return d, err
		}
		d.Custody = append(d.Custody, domain.CustodyHeld(c))
	}
	return d, nil
}

// withholdCustody blanks the amounts of staff whose handover the reader still has to count.
func (s CashStore) withholdCustody(ctx context.Context, a domain.CashActor, closes []domain.DayClose) error {
	if !a.Treasurer && !a.Principal || !slices.ContainsFunc(closes, func(d domain.DayClose) bool { return len(d.Custody) > 0 }) {
		return nil
	}
	var pending []value.ID
	err := db.InTenantBatch(ctx, s.Repo.pool, func(b *pgx.Batch) {
		b.Queue(`SELECT h.holder_staff_id FROM handover h WHERE `+handoverMustCount("$1", "$2"), a.Staff, value.Today(s.Repo.clock)).Query(func(rows pgx.Rows) error {
			var err error
			if pending, err = pgx.CollectRows(rows, pgx.RowTo[value.ID]); err != nil {
				return fmt.Errorf("collect uncounted handovers: %w", err)
			}
			return nil
		})
	})
	if err != nil {
		return fmt.Errorf("find uncounted handovers: %w", err)
	}
	for _, d := range closes {
		for i := range d.Custody {
			if slices.Contains(pending, d.Custody[i].Staff) {
				d.Custody[i].Amount = 0
			}
		}
	}
	return nil
}

// DayCloses lists closes newest date first.
func (s CashStore) DayCloses(ctx context.Context, q application.DayCloseFilter) ([]domain.DayClose, error) {
	if err := s.guard(ctx, false); err != nil {
		return nil, err
	}
	if err := s.dayCloseEnabled(ctx); err != nil {
		return nil, err
	}
	var out []domain.DayClose
	err := db.InTenantBatch(ctx, s.Repo.pool, func(b *pgx.Batch) {
		b.Queue(dayCloseSelect+`($1::uuid IS NULL OR c.id=$1) AND ($2::date IS NULL OR c.business_date>=$2)
 AND ($3::date IS NULL OR c.business_date<=$3) AND ($4::text='' OR c.status=$4)
 AND ($5::date IS NULL OR c.business_date<$5) ORDER BY c.business_date DESC LIMIT $6`,
			cashID(q.ID), cashDate(q.From), cashDate(q.To), q.Status, cashDate(q.Before), q.Limit+1).Query(func(rows pgx.Rows) error {
			for rows.Next() {
				d, err := scanDayClose(rows)
				if err != nil {
					return err
				}
				out = append(out, d)
			}
			return rows.Err()
		})
	})
	if err != nil {
		return nil, err
	}
	return out, s.withholdCustody(ctx, q.Actor, out)
}

// BusinessDay reports the posting date and whether today is locked (FR-018).
func (s CashStore) BusinessDay(ctx context.Context) (domain.BusinessDay, error) {
	var out domain.BusinessDay
	if err := s.guard(ctx, false); err != nil {
		return out, err
	}
	if err := s.dayCloseEnabled(ctx); err != nil {
		return out, err
	}
	err := s.Repo.read(ctx, func(tx pgx.Tx) error {
		book := s.Repo.book()
		var err error
		if out.Posting, err = book.OpenDay(ctx, tx); err != nil {
			return err
		}
		out.Today = value.Today(s.Repo.clock)
		locked, ok, err := book.LockedThrough(ctx, tx)
		if err != nil {
			return err
		}
		out.TodayLocked = ok && !out.Today.After(locked)
		var oldest *value.Date
		if err = tx.QueryRow(ctx, `SELECT min(posted_on) FROM ledger_journal WHERE ($1::date IS NULL OR posted_on > $1)`, cashDate(lockedOrZero(locked, ok))).Scan(&oldest); err != nil {
			return fmt.Errorf("find oldest unlocked date: %w", err)
		}
		out.OldestUnlocked = oldest
		// After today is locked, money already posts to a later day.
		through := out.Today
		if out.Posting.After(through) {
			through = out.Posting
		}
		streams, err := safeStreams(ctx, tx, through)
		for _, s := range streams {
			out.Streams = append(out.Streams, s.Stream)
		}
		return err
	})
	return out, err
}

func lockedOrZero(d value.Date, ok bool) value.Date {
	if !ok {
		return value.Date{}
	}
	return d
}

// ChangeDayClose creates, recounts or locks one day close in one transaction.
func (s CashStore) ChangeDayClose(ctx context.Context, a domain.CashActor, c application.DayCloseCommand) (domain.DayClose, bool, error) {
	if err := s.dayCloseEnabled(ctx); err != nil {
		return domain.DayClose{}, false, err
	}
	d, replay, err := cashWrite(ctx, s, a, c.Key, c, c.Action != "lock", func(x *cashTx) (domain.DayClose, error) {
		switch c.Action {
		case "create":
			return x.openClose(ctx, c)
		case "recount":
			return x.recount(ctx, c)
		default:
			return x.lockClose(ctx, c)
		}
	})
	if err != nil {
		return d, replay, err
	}
	out := []domain.DayClose{d}
	err = s.withholdCustody(ctx, a, out)
	return out[0], replay, err
}

// safeMovements totals the safe's postings: the balance before date, through date, the BR-011 lines of date and
// how many journals are dated through date.
func (x *cashTx) safeMovements(ctx context.Context, on value.Date) (opening, expected value.Rupiah, lines []domain.CloseLine, mark int64, err error) {
	safe, err := x.book.EnsureAccount(ctx, x.Tx, ledger.AccountSpec{Kind: ledger.KindCustodyCash, Holder: ledger.HolderSafe})
	if err != nil {
		return 0, 0, nil, 0, err
	}
	err = x.QueryRow(ctx, `SELECT coalesce(sum(amount) FILTER (WHERE posted_on < $2),0)::bigint,coalesce(sum(amount),0)::bigint
 FROM ledger_posting WHERE account_id=$1 AND posted_on <= $2`, safe, on).Scan(&opening, &expected)
	if err != nil {
		return 0, 0, nil, 0, fmt.Errorf("sum safe: %w", err)
	}
	rows, err := x.Query(ctx, `SELECT j.source,p.amount>0,sum(abs(p.amount))::bigint,count(*)::int
 FROM ledger_posting p JOIN ledger_journal j ON (j.unit_id,j.id)=(p.unit_id,p.journal_id)
 WHERE p.account_id=$1 AND p.posted_on=$2 GROUP BY j.source,p.amount>0 ORDER BY j.source,p.amount>0 DESC`, safe, on)
	if err != nil {
		return 0, 0, nil, 0, fmt.Errorf("read safe movements: %w", err)
	}
	type movement struct {
		source  string
		inflow  bool
		amount  value.Rupiah
		journal int32
	}
	moved, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (movement, error) {
		var m movement
		return m, r.Scan(&m.source, &m.inflow, &m.amount, &m.journal)
	})
	if err != nil {
		return 0, 0, nil, 0, fmt.Errorf("scan safe movements: %w", err)
	}
	if _, err = ledger.ExactSum(expected, -opening); err != nil {
		return 0, 0, nil, 0, err
	}
	var net value.Rupiah
	index := map[string]int{}
	for _, m := range moved {
		kind, err := domain.CloseKind(m.source, m.inflow)
		if err != nil {
			return 0, 0, nil, 0, err
		}
		if m.inflow {
			net, err = ledger.ExactSum(net, m.amount)
		} else {
			net, err = ledger.ExactSum(net, -m.amount)
		}
		if err != nil {
			return 0, 0, nil, 0, err
		}
		if i, ok := index[kind]; ok {
			lines[i].Amount, err = ledger.ExactSum(lines[i].Amount, m.amount)
			if err != nil {
				return 0, 0, nil, 0, err
			}
			lines[i].Count += m.journal
			continue
		}
		index[kind] = len(lines)
		lines = append(lines, domain.CloseLine{Kind: kind, Amount: m.amount, Count: m.journal})
	}
	if opening+net != expected {
		return 0, 0, nil, 0, fmt.Errorf("day close lines %d + %d do not reach the safe balance %d", opening, net, expected)
	}
	err = x.QueryRow(ctx, `SELECT count(*) FROM ledger_journal WHERE posted_on <= $1`, on).Scan(&mark)
	if err != nil {
		return 0, 0, nil, 0, fmt.Errorf("count journals: %w", err)
	}
	return opening, expected, lines, mark, nil
}

func (x *cashTx) refuseOpenHandovers(ctx context.Context, on value.Date) error {
	var pending bool
	if err := x.QueryRow(ctx, `SELECT EXISTS (SELECT FROM handover WHERE business_date=$1 AND status IN ('open','disputed')) OR EXISTS (SELECT FROM fee_handover WHERE business_date=$1 AND status IN ('open','disputed'))`, on).Scan(&pending); err != nil {
		return fmt.Errorf("find pending handovers: %w", err)
	}
	if pending {
		return domain.ErrHandoversPending
	}
	return nil
}

func (x *cashTx) openClose(ctx context.Context, c application.DayCloseCommand) (domain.DayClose, error) {
	d := domain.DayClose{ID: value.NewID(), Date: c.Date, Status: "counted", CreatedBy: x.actor.Staff, Version: 1, Attempts: 1, Created: x.store.Repo.clock.Now(), Counted: c.Counted, Denominations: c.Counts}
	if c.Date.IsZero() || c.Date.After(value.Today(x.store.Repo.clock)) {
		return d, domain.ErrDayFuture
	}
	locked, ok, err := x.book.LockedThrough(ctx, x.Tx)
	if err != nil {
		return d, err
	}
	if ok && !c.Date.After(locked) {
		return d, domain.ErrDayClosed
	}
	var earlier *value.Date
	if err = x.QueryRow(ctx, `SELECT min(posted_on) FROM ledger_journal WHERE posted_on < $1 AND ($2::date IS NULL OR posted_on > $2)`, c.Date, cashDate(lockedOrZero(locked, ok))).Scan(&earlier); err != nil {
		return d, fmt.Errorf("find earlier postings: %w", err)
	}
	if earlier != nil {
		return d, DayCloseOrderError{Date: *earlier}
	}
	if err = x.refuseOpenHandovers(ctx, c.Date); err != nil {
		return d, err
	}
	if d.Opening, d.Expected, d.Lines, d.Mark, err = x.safeMovements(ctx, c.Date); err != nil {
		return d, err
	}
	if err = x.countStreams(ctx, &d, c.Streams); err != nil {
		return d, err
	}
	lines, err := json.Marshal(d.Lines)
	if err != nil {
		return d, fmt.Errorf("encode lines: %w", err)
	}
	tag, err := x.Exec(ctx, `INSERT INTO day_close(id,business_date,opening_amount,expected_amount,counted_amount,lines,journal_mark,created_by,created_at)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9) ON CONFLICT DO NOTHING`, d.ID, d.Date, d.Opening, d.Expected, d.Counted, lines, d.Mark, d.CreatedBy, d.Created)
	if err != nil {
		return d, fmt.Errorf("record day close: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return d, domain.ErrDayClosed
	}
	if err = x.appendCount(ctx, d, c.Counts); err != nil {
		return d, err
	}
	return d, x.record(ctx, "day_close", "create", d.ID, "", d.Status, d.Version)
}

func (x *cashTx) appendCount(ctx context.Context, d domain.DayClose, counts []domain.DenominationCount) error {
	stored := make([]storedCount, len(counts))
	for i, c := range counts {
		stored[i] = storedCount{Value: c.Value, Form: c.Form, Quantity: c.Quantity}
	}
	raw, err := json.Marshal(stored)
	if err != nil {
		return fmt.Errorf("encode denominations: %w", err)
	}
	if _, err = x.Exec(ctx, `INSERT INTO day_close_count(id,day_close_id,attempt,denominations,counted_amount,counted_by,counted_at) VALUES($1,$2,$3,$4,$5,$6,$7)`,
		value.NewID(), d.ID, d.Attempts, raw, d.Counted, x.actor.Staff, x.store.Repo.clock.Now()); err != nil {
		return fmt.Errorf("record count: %w", err)
	}
	return x.appendStreams(ctx, d)
}

func (x *cashTx) recount(ctx context.Context, c application.DayCloseCommand) (domain.DayClose, error) {
	d, err := scanDayClose(x.QueryRow(ctx, dayCloseSelect+"c.id=$1 FOR UPDATE OF c", c.ID))
	if err != nil {
		return d, err
	}
	if d.Status != "counted" {
		return d, domain.ErrDayClosed
	}
	if d.Version != c.Version {
		return d, domain.ErrStaleVersion
	}
	if err = x.refuseOpenHandovers(ctx, d.Date); err != nil {
		return d, err
	}
	if d.Opening, d.Expected, d.Lines, d.Mark, err = x.safeMovements(ctx, d.Date); err != nil {
		return d, err
	}
	if err = x.countStreams(ctx, &d, c.Streams); err != nil {
		return d, err
	}
	d.Attempts++
	d.Version++
	d.Counted, d.Denominations = c.Counted, c.Counts
	lines, err := json.Marshal(d.Lines)
	if err != nil {
		return d, fmt.Errorf("encode lines: %w", err)
	}
	if _, err = x.Exec(ctx, `UPDATE day_close SET opening_amount=$2,expected_amount=$3,counted_amount=$4,lines=$5,journal_mark=$6,count_attempts=$7,version=$8 WHERE id=$1`,
		d.ID, d.Opening, d.Expected, d.Counted, lines, d.Mark, d.Attempts, d.Version); err != nil {
		return d, fmt.Errorf("advance day close: %w", err)
	}
	if err = x.appendCount(ctx, d, c.Counts); err != nil {
		return d, err
	}
	return d, x.record(ctx, "day_close", "recount", d.ID, d.Status, d.Status, d.Version)
}

// freezePeriod takes the unit's period row FOR UPDATE: it waits for every posting in flight, and none starts
// until this transaction ends (FR-009).
func (x *cashTx) freezePeriod(ctx context.Context) error {
	if _, err := x.Exec(ctx, `SELECT set_config('lock_timeout','5000ms',true)`); err != nil {
		return fmt.Errorf("set lock timeout: %w", err)
	}
	if err := ledger.LockPublication(ctx, x.Tx); err != nil {
		var lockErr *pgconn.PgError
		if errors.As(err, &lockErr) && lockErr.Code == "55P03" {
			return ledger.ErrBusy
		}
		return fmt.Errorf("freeze publication: %w", err)
	}
	if _, err := x.Exec(ctx, `INSERT INTO ledger_period DEFAULT VALUES ON CONFLICT (unit_id) DO NOTHING`); err != nil {
		return fmt.Errorf("ensure period: %w", err)
	}
	_, err := x.Exec(ctx, `SELECT 1 FROM ledger_period WHERE unit_id=tenancy.current_unit() FOR UPDATE`)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "55P03" {
		return ledger.ErrBusy
	}
	if err != nil {
		return fmt.Errorf("freeze period: %w", err)
	}
	return nil
}

func (x *cashTx) lockClose(ctx context.Context, c application.DayCloseCommand) (domain.DayClose, error) {
	d, err := scanDayClose(x.QueryRow(ctx, dayCloseSelect+"c.id=$1 FOR UPDATE OF c", c.ID))
	if err != nil {
		return d, err
	}
	if d.Version != c.Version {
		return d, domain.ErrStaleVersion
	}
	d.Blind = d.Status == "counted" && !slices.Contains(d.Recounters, x.actor.Staff)
	if err = d.CheckLock(c.Note); err != nil {
		return d, err
	}
	if x.store.Numbers == nil {
		return d, domain.ErrUnavailable
	}
	if err = x.freezePeriod(ctx); err != nil {
		return d, err
	}
	// A failed replay cannot clear a previously observed difference.
	var blocked bool
	if err = x.QueryRow(ctx, `SELECT coalesce((SELECT status = 'difference' FROM ledger_reconciliation WHERE status <> 'failed' ORDER BY started_at DESC,id DESC LIMIT 1),false)`).Scan(&blocked); err != nil {
		return d, fmt.Errorf("read reconciliation: %w", err)
	}
	if blocked {
		return d, domain.ErrLedgerDifference
	}
	if err = x.verifyUnchanged(ctx, d); err != nil {
		return d, err
	}
	var journal value.ID
	if diff := d.Difference(); diff != 0 {
		if journal, err = x.postDifference(ctx, d); err != nil {
			return d, err
		}
	}
	if d.Custody, err = x.custodyAtLock(ctx); err != nil {
		return d, err
	}
	if d.Report, err = x.store.Numbers.NextNumber(ctx, x.Tx, ClosingReportSeries, d.Date); err != nil {
		return d, fmt.Errorf("number closing report: %w", err)
	}
	return x.sealClose(ctx, d, c.Note, journal)
}

// sealClose stores the lock, closes the day in the ledger and publishes the event.
func (x *cashTx) sealClose(ctx context.Context, d domain.DayClose, note string, journal value.ID) (domain.DayClose, error) {
	now := x.store.Repo.clock.Now()
	d.Status, d.Note, d.LockedBy, d.Locked, d.Version = "locked", note, x.actor.Staff, &now, d.Version+1
	custody := make([]storedCustody, len(d.Custody))
	for i, h := range d.Custody {
		custody[i] = storedCustody(h)
	}
	raw, err := json.Marshal(custody)
	if err != nil {
		return d, fmt.Errorf("encode custody: %w", err)
	}
	if _, err = x.Exec(ctx, `UPDATE day_close SET status='locked',note=NULLIF($2,''),report_number=$3,difference_journal_id=$4,staff_custody=$5,locked_by=$6,locked_at=$7,version=$8 WHERE id=$1`,
		d.ID, note, d.Report, cashID(journal), raw, d.LockedBy, now, d.Version); err != nil {
		return d, fmt.Errorf("lock day close: %w", err)
	}
	if err = x.book.LockThrough(ctx, x.Tx, d.Date); err != nil {
		return d, err
	}
	var reserved bool
	if err = x.QueryRow(ctx, "SELECT EXISTS(SELECT 1"+reservedFunds+")").Scan(&reserved); err != nil {
		return d, fmt.Errorf("check pending fee replacements: %w", err)
	}
	if reserved {
		return d, domain.ErrHandoversPending
	}
	if err = x.record(ctx, "day_close", "lock", d.ID, "counted", "locked", d.Version); err != nil {
		return d, err
	}
	return d, x.store.Repo.publish(ctx, x.Tx, domain.DayClosed, domain.DayClosedV1{SchemaVersion: 1, UnitID: x.unit, DayCloseID: d.ID, BusinessDate: d.Date,
		ExpectedAmount: d.Expected, CountedAmount: d.Counted, DifferenceAmount: d.Difference(), ReportNumber: d.Report, LockedBy: x.actor.Staff})
}

// postDifference books a shortage to the locking treasurer's staff receivable and a surplus to suspense (FR-023).
func (x *cashTx) postDifference(ctx context.Context, d domain.DayClose) (value.ID, error) {
	safe, err := x.book.EnsureAccount(ctx, x.Tx, ledger.AccountSpec{Kind: ledger.KindCustodyCash, Holder: ledger.HolderSafe})
	if err != nil {
		return value.ID{}, err
	}
	diff := d.Difference()
	if diff < 0 {
		receivable, err := x.book.EnsureAccount(ctx, x.Tx, ledger.AccountSpec{Kind: ledger.KindStaffReceivable, Holder: ledger.HolderStaff, HolderID: x.actor.Staff})
		if err != nil {
			return value.ID{}, err
		}
		return x.transfer(ctx, ledger.SourceDayCloseDifference, d.ID, safe, receivable, -diff, d.Date)
	}
	suspense, err := x.book.EnsureAccount(ctx, x.Tx, ledger.AccountSpec{Kind: ledger.KindSuspense, Holder: ledger.HolderUnit})
	if err != nil {
		return value.ID{}, err
	}
	return x.transfer(ctx, ledger.SourceDayCloseDifference, d.ID, suspense, safe, diff, d.Date)
}

func (x *cashTx) custodyAtLock(ctx context.Context) ([]domain.CustodyHeld, error) {
	rows, err := x.Query(ctx, `SELECT id,holder_id,balance FROM ledger_account WHERE kind='custody_cash' AND holder_kind='staff' AND balance>0 ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("read staff custody: %w", err)
	}
	held, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (domain.CustodyHeld, error) {
		var h domain.CustodyHeld
		return h, r.Scan(&h.Account, &h.Staff, &h.Amount)
	})
	if err != nil {
		return nil, fmt.Errorf("scan staff custody: %w", err)
	}
	return held, nil
}

// verifyUnchanged refuses a lock when anything dated on or before the day was posted since the count: the cash
// moved, so the treasurer counts again.
func (x *cashTx) verifyUnchanged(ctx context.Context, d domain.DayClose) error {
	if err := x.refuseOpenHandovers(ctx, d.Date); err != nil {
		return err
	}
	opening, expected, _, mark, err := x.safeMovements(ctx, d.Date)
	if err != nil {
		return err
	}
	if mark != d.Mark || expected != d.Expected || opening != d.Opening {
		return domain.ErrStaleVersion
	}
	return nil
}
