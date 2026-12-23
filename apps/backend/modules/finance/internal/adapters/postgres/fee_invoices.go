package postgres

import (
	"context"
	"math"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

type feeVisibility interface {
	MaySeeFeeBalances(context.Context, pgx.Tx, value.ID, value.ID) (bool, error)
}

func (f *feeTx) visible(ctx context.Context) error {
	v, ok := f.Basis.(feeVisibility)
	if !ok {
		return a.FeeCustodyUnavailable
	}
	allowed, e := v.MaySeeFeeBalances(ctx, f.tx, f.c.Subject, f.c.Staff)
	if e != nil {
		return e
	}
	if !allowed {
		return a.FeeForbidden
	}
	return nil
}

const invoiceSelect = `SELECT i.id,i.student_id,i.school_year_id,i.plan_id,i.opening_batch_id,i.legacy_reference,i.fee_code,i.title,i.kind,i.occurrence,i.eligible_on::text,i.issued_on::text,i.posted_on::text,i.due_on::text,i.early_issued,i.gross_amount,i.relief_amount,b.credit_amount,b.paid_amount,b.balance,b.version
FROM fee_invoice i JOIN fee_invoice_balance b ON b.invoice_id=i.id`

func scanInvoice(row pgx.Row, asOf value.Date) (a.FeeInvoice, error) {
	var i a.FeeInvoice
	e := row.Scan(&i.ID, &i.StudentID, &i.SchoolYearID, &i.FeePlanID, &i.OpeningBatchID, &i.LegacyReference, &i.FeeCode, &i.Title, &i.Kind, &i.Occurrence, &i.EligibleOn, &i.IssuedOn, &i.PostedOn, &i.DueOn, &i.EarlyIssued, &i.GrossAmount, &i.ReliefAmount, &i.CreditAmount, &i.PaidAmount, &i.Balance, &i.Version)
	if e != nil {
		return i, feeStorageError("scan invoice", e)
	}
	if i.EarlyIssued {
		original := i.EligibleOn
		i.ScheduledEligibleOn = &original
		i.EligibleOn = i.IssuedOn
	}
	i.AsOf = asOf.String()
	i.Status = "open"
	switch {
	case i.Balance == 0 && i.PaidAmount == 0:
		i.Status = "waived"
	case i.Balance == 0:
		i.Status = "paid"
	case i.PaidAmount > 0:
		i.Status = "partial"
	}
	due, e := value.ParseDate(i.DueOn)
	if e != nil {
		return i, e
	}
	if i.Balance > 0 && due.Before(asOf) {
		i.OverdueDays = int32(min(asOf.MidnightUTC().Sub(due.MidnightUTC())/(24*time.Hour), math.MaxInt32)) // #nosec G115 -- bounded by min
	}
	return i, nil
}
func (f *feeTx) invoices(ctx context.Context) (any, error) {
	if e := f.visible(ctx); e != nil {
		return nil, e
	}
	q, _ := f.c.Input.(a.FeeInvoiceQuery)
	on := f.today
	query := invoiceSelect
	var at *value.Date
	if q.AsOf != "" {
		v, err := value.ParseDate(q.AsOf)
		if err != nil || v.After(on) {
			return nil, a.FeeInvalid
		}
		on = v
		at = &v
		query = postedFees + strings.Replace(invoiceSelect, "fee_invoice_balance b", `(SELECT invoice invoice_id,coalesce(sum(amount) FILTER(WHERE action='credit'),0)::bigint credit_amount,
 coalesce(sum(CASE WHEN action='payment' THEN amount WHEN action='restore' THEN -amount ELSE 0 END),0)::bigint paid_amount,
 sum(delta)::bigint balance,count(*)::int version FROM history WHERE posted_on<=$9 GROUP BY invoice) b`, 1)
	}
	if q.Limit == 0 {
		q.Limit = 50
	}
	after, e := feeCursor(q.Cursor)
	if e != nil {
		return nil, e
	}
	rows, e := f.tx.Query(ctx, query+` WHERE ($9::date IS NULL OR i.posted_on<=$9) AND ($1::uuid IS NULL OR i.id=$1) AND ($2::uuid IS NULL OR i.student_id=$2) AND ($3::uuid IS NULL OR i.school_year_id=$3) AND ($4::uuid IS NULL OR i.run_id=$4) AND ($5::text='' OR i.kind=$5) AND ($6::text='' OR CASE WHEN b.balance=0 AND b.paid_amount=0 THEN 'waived' WHEN b.balance=0 THEN 'paid' WHEN b.paid_amount>0 THEN 'partial' ELSE 'open' END=$6) AND i.id>$7 ORDER BY i.id LIMIT $8`, optionalFeeID(f.c.Target), optionalFeeID(q.StudentID), optionalFeeID(q.SchoolYearID), optionalFeeID(q.BillRunID), q.Kind, q.Status, after, q.Limit+1, at)
	if e != nil {
		return nil, feeStorageError("invoices", e)
	}
	defer rows.Close()
	page := a.FeeInvoicePage{Items: []a.FeeInvoice{}}
	for rows.Next() {
		i, err := scanInvoice(rows, on)
		if err != nil {
			return nil, err
		}
		if f.page(i.ID, q.Limit, &page.NextCursor) {
			break
		}
		page.Items = append(page.Items, i)
	}
	rows.Close()
	if e = rows.Err(); e != nil {
		return nil, feeStorageError("invoices", e)
	}
	return f.invoiceDisplay(ctx, page)
}

// invoiceDisplay names each pupil. A bill is the school's own financial record, so it stays listed when consent for the child's
// data has ended; only the name is withheld.
func (f *feeTx) invoiceDisplay(ctx context.Context, page a.FeeInvoicePage) (any, error) {
	names := map[value.ID]string{}
	if source, ok := f.Basis.(feeNames); ok {
		ids := make([]value.ID, len(page.Items))
		for n, i := range page.Items {
			ids[n] = i.StudentID
		}
		var err error
		if names, err = source.Names(ctx, ids); err != nil {
			return nil, err
		}
	}
	for n, i := range page.Items {
		pupil, err := f.Basis.Child(ctx, f.tx, i.StudentID, i.SchoolYearID, f.today)
		if err != nil {
			return nil, err
		}
		name := names[i.StudentID]
		if name == "" {
			name = pupil.Display
		}
		if !pupil.Permitted || name == "" {
			name = "Nama murid dibatasi"
		}
		page.Items[n].StudentDisplay = name
	}
	if f.c.Operation == "getFeeInvoice" {
		if len(page.Items) != 1 {
			return nil, a.FeeNotFound
		}
		return page.Items[0], nil
	}
	return page, nil
}
