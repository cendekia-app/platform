package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

// Each event contributes once on its own posting date. A reversal does not
// remove a historical payment, and a credit never counts as a collection.
const postedFees = `WITH movements AS (
 SELECT i.id invoice,i.posted_on,'bill' action,i.gross_amount-i.relief_amount amount,NULL::uuid payment,NULL::text channel FROM fee_invoice i
 UNION ALL SELECT l.invoice_id,p.posted_on,'payment',l.amount,p.id,p.channel FROM fee_payment_allocation l JOIN fee_payment p ON p.id=l.payment_id
 UNION ALL SELECT l.invoice_id,x.posted_on,'restore',l.amount,p.id,p.channel FROM fee_payment_allocation l JOIN fee_payment p ON p.id=l.payment_id JOIN fee_adjustment x ON x.original_journal_id=p.journal_id
 UNION ALL SELECT l.invoice_id,x.posted_on,'restore',l.amount,p.id,p.channel FROM fee_payment_allocation l JOIN fee_payment p ON p.id=l.payment_id JOIN fee_applied_refund x ON x.payment_id=p.id
 UNION ALL SELECT c.invoice_id,x.posted_on,'credit',x.amount,NULL::uuid,NULL::text FROM fee_correction c JOIN fee_adjustment x ON c.id=x.correction_id WHERE c.kind='invoice_credit'
), history AS (
 SELECT m.*,i.school_year_id,i.kind,i.due_on,CASE WHEN action IN ('credit','payment') THEN -m.amount ELSE m.amount END delta
 FROM movements m JOIN fee_invoice i ON i.id=m.invoice
) `

func (f *feeTx) aging(ctx context.Context, on value.Date, year value.ID) (a.FeeAging, error) {
	out := a.NewFeeAging(on, optionalFeeID(year))
	rows, e := f.tx.Query(ctx, postedFees+`SELECT $1::date-due_on,kind='opening_arrear',sum(delta)::bigint FROM history WHERE posted_on<=$1 AND ($2::uuid IS NULL OR school_year_id=$2) GROUP BY invoice,due_on,kind HAVING sum(delta)>0`, on, out.SchoolYearID)
	if e != nil {
		return out, feeStorageError("aging", e)
	}
	defer rows.Close()
	for rows.Next() {
		var days int32
		var opening bool
		var amount value.Rupiah
		if e = rows.Scan(&days, &opening, &amount); e != nil {
			return out, feeStorageError("aging", e)
		}
		out.Add(days, opening, amount)
	}
	if e = rows.Err(); e != nil {
		return out, feeStorageError("aging", e)
	}
	return out, f.lastReconciled(ctx, &out, on)
}

// lastReconciled reports the latest nightly check up to the report's day. A
// match covers only its own day, so a later day stays pending; a mismatch
// stands until a later check matches.
func (f *feeTx) lastReconciled(ctx context.Context, out *a.FeeAging, on value.Date) error {
	var through value.Date
	var matched bool
	out.Reconciliation = "pending"
	e := f.tx.QueryRow(ctx, `SELECT through_on,mismatch_count=0 AND invoice_total=ledger_total FROM fee_reconciliation WHERE through_on<=$1 ORDER BY through_on DESC,created_at DESC,id DESC LIMIT 1`, on).Scan(&through, &matched)
	if errors.Is(e, pgx.ErrNoRows) {
		return nil
	}
	if e != nil {
		return feeStorageError("aging", e)
	}
	day := through.String()
	out.ReconciledThrough = &day
	switch {
	case !matched:
		out.Reconciliation = "unmatched"
	case through == on:
		out.Reconciliation = "matched"
	}
	return nil
}
func (f *feeTx) reports(ctx context.Context) (any, error) {
	if e := f.visible(ctx); e != nil {
		return nil, e
	}
	if q, ok := f.c.Input.(a.FeeAgingQuery); ok {
		day := f.today
		if q.AsOf != "" {
			v, e := value.ParseDate(q.AsOf)
			if e != nil || v.After(day) {
				return nil, a.FeeInvalid
			}
			day = v
		}
		return f.aging(ctx, day, q.SchoolYearID)
	}
	q := f.c.Input.(a.FeeMonthlySummaryQuery)
	start, e := value.ParseDate(q.Month + "-01")
	if e != nil || start.After(f.today) {
		return nil, a.FeeInvalid
	}
	end := value.DateFromUTC(start.MidnightUTC().AddDate(0, 1, -1))
	if end.After(f.today) {
		end = f.today
	}
	out := a.FeeMonthlySummary{Month: q.Month, ThroughOn: end.String(), SchoolYearID: optionalFeeID(q.SchoolYearID), UnclosedSchoolDays: []string{}, Reconciliation: "matched"}
	if e = f.monthTotals(ctx, &out, start, end); e != nil {
		return nil, e
	}
	if e = f.controlTotal(ctx, &out, start, end); e != nil {
		return nil, e
	}
	if e = f.unclosed(ctx, &out, start, end); e != nil {
		return nil, e
	}
	return out, nil
}
func (f *feeTx) monthTotals(ctx context.Context, out *a.FeeMonthlySummary, start, end value.Date) error {
	kinds := map[string]int{}
	channels := map[string]int{}
	for i, k := range []string{"spp", "admission", "reenrolment", "activity", "opening_arrear"} {
		kinds[k] = i
		out.ByKind = append(out.ByKind, a.FeeKindTotal{Kind: k})
	}
	for i, ch := range []string{"cash", "bank_transfer", "online"} {
		channels[ch] = i
		out.ByChannel = append(out.ByChannel, a.FeeChannelTotal{Channel: ch})
	}
	rows, e := f.tx.Query(ctx, postedFees+`SELECT kind,action,posted_on<$1,coalesce(channel,''),count(distinct payment)::integer,sum(amount)::bigint,sum(delta)::bigint FROM history WHERE posted_on<=$2 AND ($3::uuid IS NULL OR school_year_id=$3) GROUP BY kind,action,posted_on<$1,channel`, start, end, out.SchoolYearID)
	if e != nil {
		return feeStorageError("month totals", e)
	}
	defer rows.Close()
	for rows.Next() {
		var kind, action, ch string
		var prior bool
		var n int32
		var total, delta value.Rupiah
		if e = rows.Scan(&kind, &action, &prior, &ch, &n, &total, &delta); e != nil {
			return feeStorageError("month totals", e)
		}
		if prior {
			out.OpeningReceivable += delta
			continue
		}
		k := &out.ByKind[kinds[kind]]
		switch action {
		case "bill":
			k.BilledAmount += total
			if kind == "opening_arrear" {
				out.OpeningArrearsAdded += total
			} else {
				out.NewBillsNet += total
			}
		case "payment":
			out.CollectionsTotal += total
			k.CollectedAmount += total
			out.ByChannel[channels[ch]].Amount += total
		case "credit":
			out.CreditsTotal += total
			k.CreditedAmount += total
		case "restore":
			out.ReversalsAndRefunds += total
		}
	}
	if e = rows.Err(); e != nil {
		return feeStorageError("month totals", e)
	}
	return nil
}
func (f *feeTx) controlTotal(ctx context.Context, out *a.FeeMonthlySummary, start, end value.Date) error {
	var e error
	for i, ch := range out.ByChannel {
		if e = f.tx.QueryRow(ctx, postedFees+`SELECT count(distinct payment)::integer FROM history WHERE action='payment' AND posted_on BETWEEN $1 AND $2 AND channel=$3 AND ($4::uuid IS NULL OR school_year_id=$4)`, start, end, ch.Channel, out.SchoolYearID).Scan(&out.ByChannel[i].PaymentCount); e != nil {
			return feeStorageError("control total", e)
		}
	}
	out.ClosingReceivable = out.OpeningReceivable + out.NewBillsNet + out.OpeningArrearsAdded + out.ReversalsAndRefunds - out.CollectionsTotal - out.CreditsTotal
	if e = f.tx.QueryRow(ctx, `SELECT coalesce(sum(c.amount),0)::bigint FROM fee_contribution c WHERE c.posted_on BETWEEN $1 AND $2 AND NOT EXISTS(SELECT 1 FROM fee_adjustment x WHERE x.original_journal_id=c.journal_id AND x.posted_on<=$2)`, start, end).Scan(&out.VoluntaryContributionsTotal); e != nil {
		return feeStorageError("control total", e)
	}
	out.LedgerReceivable, e = f.book().FeeReceivables(ctx, f.tx, end)
	if e != nil {
		return e
	}
	unitTotal := out.ClosingReceivable
	if out.SchoolYearID != nil {
		if e = f.tx.QueryRow(ctx, postedFees+"SELECT coalesce(sum(delta),0)::bigint FROM history WHERE posted_on<=$1", end).Scan(&unitTotal); e != nil {
			return feeStorageError("control total", e)
		}
	}
	out.ReconciliationDifference = unitTotal - out.LedgerReceivable
	if out.ReconciliationDifference != 0 {
		out.Reconciliation = "unmatched"
	}
	return nil
}
func (f *feeTx) unclosed(ctx context.Context, out *a.FeeMonthlySummary, start, end value.Date) error {
	var e error
	for day := start; !day.After(end); day = day.AddDays(1) {
		if f.Week == nil {
			return a.FeeDependency
		}
		week, err := f.Week(ctx, day)
		if err != nil {
			return err
		}
		for _, d := range week {
			if time.Weekday(d%7) != day.Weekday() {
				continue
			}
			var locked bool
			if e = f.tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM day_close WHERE business_date=$1 AND status='locked')", day).Scan(&locked); e != nil {
				return feeStorageError("unclosed", e)
			}
			if !locked {
				out.UnclosedSchoolDays = append(out.UnclosedSchoolDays, day.String())
			}
			break
		}
	}
	return nil
}

// FeeNotice queues a staff-only in-app count in the same transaction as its claim.
type FeeNotice interface {
	EnqueueFeeCount(context.Context, pgx.Tx, value.ID, value.Date, int32) error
}

func (r *FeeRepository) RemindOn(ctx context.Context, staff value.ID, day value.Date, notice FeeNotice) error {
	if notice == nil || staff == (value.ID{}) {
		return a.FeeDependency
	}
	return r.write(ctx, func(tx pgx.Tx) error {
		var n int32
		if e := tx.QueryRow(ctx, `SELECT count(*)::int FROM fee_invoice i JOIN fee_invoice_balance b ON b.invoice_id=i.id
 WHERE b.balance>0 AND i.due_on<$1 AND i.due_on>=coalesce((SELECT max(school_day) FROM fee_reminder WHERE recipient_staff_id=$2),'-infinity'::date)`, day, staff).Scan(&n); e != nil {
			return feeStorageError("remind on", e)
		}
		if n == 0 {
			return nil
		}
		tag, e := tx.Exec(ctx, "INSERT INTO fee_reminder(id,school_day,recipient_staff_id,invoice_count) VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING", value.NewID(), day, staff, n)
		if e != nil || tag.RowsAffected() == 0 || n == 0 {
			return feeStorageError("remind on", e)
		}
		return notice.EnqueueFeeCount(ctx, tx, staff, day, n)
	})
}

// ReconcileFees records whether the unit's bills match its receivable journals
// through day, and returns how many things do not.
func (r *FeeRepository) ReconcileFees(ctx context.Context, day value.Date) (int32, error) {
	var count int32
	if day.IsZero() || !day.Before(value.Today(r.clock)) {
		return 0, a.FeeInvalid
	}
	err := pgx.BeginTxFunc(ctx, r.pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead}, func(tx pgx.Tx) error {
		if e := db.ScopeTx(ctx, tx); e != nil {
			return e
		}
		var total value.Rupiah
		var issues []value.ID
		if e := tx.QueryRow(ctx, postedFees+` ,bad AS (
 SELECT p.id FROM fee_payment p LEFT JOIN fee_receipt r ON r.payment_id=p.id WHERE p.posted_on<=$1 AND
 (r.amount IS DISTINCT FROM p.amount OR (SELECT sum(amount) FROM fee_payment_allocation l WHERE l.payment_id=p.id) IS DISTINCT FROM p.amount)
 UNION ALL SELECT invoice FROM history WHERE posted_on<=$1 GROUP BY invoice HAVING sum(delta)<0
 UNION ALL SELECT c.id FROM fee_contribution c LEFT JOIN fee_receipt r ON r.contribution_id=c.id WHERE c.posted_on<=$1 AND r.amount IS DISTINCT FROM c.amount
 ) SELECT (SELECT coalesce(sum(delta),0)::bigint FROM history WHERE posted_on<=$1),ARRAY(SELECT id FROM bad ORDER BY id LIMIT 200),(SELECT count(*)::int FROM bad)`, day).Scan(&total, &issues, &count); e != nil {
			return feeStorageError("reconcile fees", e)
		}
		control, e := r.book().FeeReceivables(ctx, tx, day)
		if e != nil {
			return e
		}
		if total != control {
			count++
		}
		_, e = tx.Exec(ctx, "INSERT INTO fee_reconciliation(id,through_on,invoice_total,ledger_total,mismatch_count,issue_ids) VALUES($1,$2,$3,$4,$5,$6)", value.NewID(), day, total, control, count, issues)
		return feeStorageError("reconcile fees", e)
	})
	return count, feeStorageError("reconcile fees", err)
}
