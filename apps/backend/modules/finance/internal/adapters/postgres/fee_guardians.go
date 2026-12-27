package postgres

import (
	"context"
	"slices"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

// GuardianLinks verifies the signed-in account, current unit, relation and
// processing authority on each request. The API never accepts a guardian ID.
type GuardianLinks interface {
	GuardianFeeStudents(context.Context, pgx.Tx, value.ID, value.Date) (map[value.ID]string, error)
}

func (f *feeTx) guardian(ctx context.Context) (any, error) {
	if !f.c.Read || f.Links == nil {
		return nil, a.FeeForbidden
	}
	children, e := f.Links.GuardianFeeStudents(ctx, f.tx, f.c.Subject, f.today)
	if e != nil || len(children) == 0 {
		return nil, a.FeeForbidden
	}
	q, _ := f.c.Input.(a.GuardianFeeQuery)
	if q.Limit == 0 {
		q.Limit = 50
	}
	cursor, e := feeCursor(q.Cursor)
	if e != nil {
		return nil, e
	}
	ids := make([]value.ID, 0, len(children))
	for id, name := range children {
		if id != (value.ID{}) && name != "" && (q.StudentID == (value.ID{}) || q.StudentID == id) {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return nil, a.FeeNotFound
	}
	if f.c.Operation == "listGuardianFeeInvoices" {
		return f.familyInvoices(ctx, ids, cursor, q.Limit, children)
	}
	return f.familyReceipts(ctx, ids, cursor, q.Limit)
}
func (f *feeTx) familyInvoices(ctx context.Context, ids []value.ID, cursor value.ID, limit int32, children map[value.ID]string) (any, error) {
	rows, err := f.tx.Query(ctx, invoiceSelect+` WHERE i.student_id=ANY($1) AND i.id>$2 ORDER BY i.id LIMIT $3`, ids, cursor, limit+1)
	if err != nil {
		return nil, feeStorageError("family invoices", err)
	}
	defer rows.Close()
	out := a.GuardianInvoicePage{Items: []a.GuardianFeeInvoice{}}
	for rows.Next() {
		i, err := scanInvoice(rows, f.today)
		if err != nil {
			return nil, err
		}
		if f.page(i.ID, limit, &out.NextCursor) {
			break
		}
		out.Items = append(out.Items, a.GuardianFeeInvoice{ID: i.ID, StudentID: i.StudentID, StudentDisplay: children[i.StudentID], SchoolYearID: i.SchoolYearID, Title: i.Title, Kind: i.Kind, Occurrence: i.Occurrence, IssuedOn: i.IssuedOn, DueOn: i.DueOn, AsOf: i.AsOf, EarlyIssued: i.EarlyIssued, GrossAmount: i.GrossAmount, ReliefAmount: i.ReliefAmount, CreditAmount: i.CreditAmount, PaidAmount: i.PaidAmount, Balance: i.Balance, OverdueDays: i.OverdueDays, Status: i.Status, ReminderDue: i.Balance > 0 && i.OverdueDays > 0})
	}
	return out, feeStorageError("family invoices", rows.Err())
}
func (f *feeTx) familyReceipts(ctx context.Context, ids []value.ID, cursor value.ID, limit int32) (any, error) {
	rows, e := f.tx.Query(ctx, `SELECT r.snapshot,EXISTS(SELECT 1 FROM fee_adjustment x WHERE x.original_journal_id=p.journal_id),
 (SELECT z.id FROM fee_receipt z WHERE z.original_receipt_id=r.id AND z.applied_refund_id IS NOT NULL)
 FROM fee_receipt r LEFT JOIN fee_payment p ON p.id=r.payment_id WHERE r.student_id=ANY($1) AND r.id>$2 AND ($3::uuid IS NULL OR r.id=$3) ORDER BY r.id LIMIT $4`, ids, cursor, optionalFeeID(f.c.Target), limit+1)
	if e != nil {
		return nil, feeStorageError("family receipts", e)
	}
	defer rows.Close()
	out := a.FeeReceiptPage{Items: []a.FeeReceipt{}}
	for rows.Next() {
		var r a.FeeReceipt
		if e = rows.Scan(&r, &r.Reversed, &r.RefundedByReceiptID); e != nil {
			return nil, feeStorageError("family receipts", e)
		}
		if r.StudentID == nil || !slices.Contains(ids, *r.StudentID) {
			return nil, a.FeeForbidden
		}
		if f.page(r.ID, limit, &out.NextCursor) {
			break
		}
		r.SessionID = nil
		out.Items = append(out.Items, r)
	}
	if e = rows.Err(); e != nil {
		return nil, feeStorageError("family receipts", e)
	}
	if f.c.Operation == "getGuardianFeeReceipt" {
		if len(out.Items) != 1 {
			return nil, a.FeeNotFound
		}
		return out.Items[0], nil
	}
	return out, nil
}
