package postgres

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

func (f *feeTx) collections(ctx context.Context) (any, error) {
	if f.Desk == nil {
		return nil, a.FeeCustodyUnavailable
	}
	own, e := f.Desk.OwnOnly(ctx, f.tx, f.c.Staff)
	if e != nil {
		return nil, e
	}
	var actor *value.ID
	if own {
		actor = &f.c.Staff
	}
	if q, ok := f.c.Input.(a.FeePaymentQuery); ok {
		return f.paymentPage(ctx, q, actor)
	}
	q, _ := f.c.Input.(a.FeeReceiptQuery)
	before, err := feeCursor(q.Cursor)
	if err != nil {
		return nil, err
	}
	rows, err := f.tx.Query(ctx, `SELECT r.snapshot,EXISTS(SELECT 1 FROM fee_adjustment x WHERE x.original_journal_id=coalesce(p.journal_id,c.journal_id)),
 (SELECT x.id FROM fee_receipt x WHERE x.original_receipt_id=r.id AND x.applied_refund_id IS NOT NULL),EXISTS(SELECT 1`+reservedFunds+` AND p.id=r.payment_id)
 FROM fee_receipt r LEFT JOIN fee_payment p ON p.id=r.payment_id LEFT JOIN fee_contribution c ON c.id=r.contribution_id
 WHERE ($1::uuid IS NULL OR coalesce(p.recorder_staff,c.recorder_staff)=$1 AND coalesce(p.recorder_subject,c.recorder_subject)=$2)
 AND ($3::uuid IS NULL OR r.student_id=$3) AND ($4::text='' OR r.kind=$4) AND ($5::uuid IS NULL OR r.id=$5) AND r.id<>ALL(coalesce($8::uuid[],'{}')) AND ($6::uuid IS NULL OR r.id<$6) ORDER BY r.id DESC LIMIT $7`, actor, f.c.Subject, optionalFeeID(q.StudentID), q.Kind, optionalFeeID(f.c.Target), optionalFeeID(before), q.Limit+1, f.hidden.receipts)
	if err != nil {
		return nil, feeStorageError("collections", err)
	}
	defer rows.Close()
	page := a.FeeReceiptPage{CountPending: len(f.hidden.receipts) > 0, Items: []a.FeeReceipt{}}
	for rows.Next() {
		var receipt a.FeeReceipt
		if err = rows.Scan(&receipt, &receipt.Reversed, &receipt.RefundedByReceiptID, &receipt.AwaitsReplacement); err != nil {
			return nil, feeStorageError("collections", err)
		}
		if f.page(receipt.ID, q.Limit, &page.NextCursor) {
			break
		}
		page.Items = append(page.Items, receipt)
	}
	if err = rows.Err(); err != nil {
		return nil, feeStorageError("collections", err)
	}
	if f.c.Operation == "getFeeReceipt" {
		if len(page.Items) != 1 {
			return nil, a.FeeNotFound
		}
		return page.Items[0], nil
	}
	return page, nil
}
func (f *feeTx) paymentPage(ctx context.Context, q a.FeePaymentQuery, actor *value.ID) (any, error) {
	before, err := feeCursor(q.Cursor)
	if err != nil {
		return nil, err
	}
	rows, err := f.tx.Query(ctx, `SELECT p.id,p.session_id,p.student_id,p.amount,p.channel,p.received_on::text,p.posted_on::text,r.id,
 EXISTS(SELECT 1 FROM fee_adjustment x WHERE x.original_journal_id=p.journal_id),
 (SELECT jsonb_agg(jsonb_build_object('feeInvoiceId',l.invoice_id,'amount',l.amount) ORDER BY l.id) FROM fee_payment_allocation l WHERE l.payment_id=p.id)
 FROM fee_payment p JOIN fee_receipt r ON r.payment_id=p.id
 WHERE ($1::uuid IS NULL OR p.recorder_staff=$1 AND p.recorder_subject=$2) AND ($3::uuid IS NULL OR p.student_id=$3)
 AND ($4::uuid IS NULL OR p.session_id=$4) AND ($5::uuid IS NULL OR EXISTS(SELECT 1 FROM fee_payment_allocation l WHERE l.payment_id=p.id AND l.invoice_id=$5))
 AND p.id<>ALL(coalesce($8::uuid[],'{}')) AND ($6::uuid IS NULL OR p.id<$6) ORDER BY p.id DESC LIMIT $7`, actor, f.c.Subject, optionalFeeID(q.StudentID), optionalFeeID(q.SessionID), optionalFeeID(q.FeeInvoiceID), optionalFeeID(before), q.Limit+1, f.hidden.payments)
	if err != nil {
		return nil, feeStorageError("payment page", err)
	}
	defer rows.Close()
	page := a.FeePaymentPage{CountPending: len(f.hidden.payments) > 0, Items: []a.FeePayment{}}
	for rows.Next() {
		var p a.FeePayment
		if err = rows.Scan(&p.ID, &p.SessionID, &p.StudentID, &p.Amount, &p.Channel, &p.ReceivedOn, &p.PostedOn, &p.ReceiptID, &p.Reversed, &p.Allocations); err != nil {
			return nil, feeStorageError("payment page", err)
		}
		if f.page(p.ID, q.Limit, &page.NextCursor) {
			break
		}
		page.Items = append(page.Items, p)
	}
	return page, feeStorageError("payment page", rows.Err())
}
