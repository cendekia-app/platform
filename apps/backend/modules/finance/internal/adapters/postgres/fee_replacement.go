package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

const reservedFunds = ` FROM fee_payment p
 JOIN fee_adjustment x ON x.original_journal_id=p.journal_id
 JOIN fee_correction c ON c.id=x.correction_id AND c.status='approved'
 WHERE c.reason IN ('wrong_allocation','billing_error') AND NOT EXISTS(SELECT 1 FROM fee_payment next WHERE next.replaces_payment_id=p.id)`

// heldReceipt is the receipt whose money correction c took off a wrong bill and nobody recorded on the right one yet.
const heldReceipt = `(SELECT r.id FROM fee_receipt r WHERE r.payment_id=c.payment_id AND c.status='approved' AND c.reason IN ('wrong_allocation','billing_error')
 AND NOT EXISTS(SELECT 1 FROM fee_payment next WHERE next.replaces_payment_id=c.payment_id))`

// checkReplacement refuses a bill whose own money is still held, and gives a replacement the date, place and bank credit
// of the payment it replaces.
func (f *feeTx) checkReplacement(ctx context.Context, m *collection, ids []value.ID) error {
	var blocked bool
	e := f.tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1"+reservedFunds+` AND p.id IS DISTINCT FROM $1::uuid AND EXISTS(SELECT 1 FROM fee_payment_allocation l WHERE l.payment_id=p.id AND l.invoice_id=ANY($2)))`, m.replaces, ids).Scan(&blocked)
	if e != nil {
		return feeStorageError("check replacement", e)
	}
	if blocked {
		return a.FeePaymentHeld
	}
	if m.replaces == nil {
		return nil
	}
	var recorder value.ID
	e = f.tx.QueryRow(ctx, "SELECT p.session_id,p.bank_credit_id,p.custody_account_id,p.recorder_staff"+reservedFunds+` AND p.id=$1 AND p.amount=$2 AND p.received_on=$3 AND p.channel=$4 AND p.origin='counter'`, *m.replaces, m.amount, m.received, m.channel).Scan(&m.session, &m.credit, &m.account, &recorder)
	if errors.Is(e, pgx.ErrNoRows) {
		return a.FeeConflict
	}
	if e != nil {
		return feeStorageError("check replacement", e)
	}
	// The money stays where the first payment put it, so somebody who sees every desk may finish for an absent teller.
	own, e := f.Desk.OwnOnly(ctx, f.tx, f.c.Staff)
	if e != nil {
		return e
	}
	if own && recorder != f.c.Staff {
		return a.FeeForbidden
	}
	return nil
}

// fitsHeldMoney refuses a credit that leaves the pupil owing less than the money held after a billing error. That money is
// recorded again in full or not at all, so nothing could take it any more.
func (f *feeTx) fitsHeldMoney(ctx context.Context, student value.ID, credit value.Rupiah) error {
	var left bool
	err := f.tx.QueryRow(ctx, "SELECT COALESCE(sum(p.amount),0)>0 AND COALESCE(sum(p.amount),0)>(SELECT sum(b.balance) FROM fee_invoice i JOIN fee_invoice_balance b ON b.invoice_id=i.id WHERE i.student_id=$1)-$2"+
		reservedFunds+" AND c.reason='billing_error' AND p.student_id=$1", student, credit).Scan(&left)
	if err != nil {
		return feeStorageError("read held money", err)
	}
	if left {
		return a.FeeCreditLeavesMoney
	}
	return nil
}

// reallocates reports whether a payment is taken back only to record it on the right bill: no money moves.
func reallocates(reason string) bool {
	return reason == "wrong_allocation" || reason == "billing_error"
}

// reallocate moves an amount between the unit's unallocated fees and the place that already holds the money. Paired with
// the reversal or the new payment beside it, it leaves that place unchanged, even when the cash has long gone to the safe.
func (f *feeTx) reallocate(ctx context.Context, ref, custody value.ID, amount value.Rupiah, on value.Date) error {
	held, err := f.book().EnsureAccount(ctx, f.tx, ledger.AccountSpec{Kind: ledger.KindFeeUnallocated, Holder: ledger.HolderUnit})
	if err != nil {
		return err
	}
	_, err = f.book().Post(ctx, f.tx, ledger.Journal{Source: ledger.SourceFeeReallocation, SourceRef: ref, On: on, RecordedBy: f.c.Staff,
		Postings: []ledger.Posting{{Account: custody, Amount: amount}, {Account: held, Amount: -amount}}})
	return err
}
