package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

const reservedFunds = ` FROM fee_payment p
 JOIN fee_adjustment x ON x.original_journal_id=p.journal_id
 JOIN fee_correction c ON c.id=x.correction_id AND c.status='approved'
 WHERE c.reason IN ('wrong_allocation','billing_error') AND NOT EXISTS(SELECT 1 FROM fee_payment next WHERE next.replaces_payment_id=p.id)`

func (f *feeTx) checkReplacement(ctx context.Context, m *collection, ids []value.ID) error {
	var blocked bool
	e := f.tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1"+reservedFunds+` AND p.id IS DISTINCT FROM $1::uuid AND EXISTS(SELECT 1 FROM fee_payment_allocation l WHERE l.payment_id=p.id AND l.invoice_id=ANY($2)))`, m.replaces, ids).Scan(&blocked)
	if e != nil {
		return feeStorageError("check replacement", e)
	}
	if blocked {
		return a.FeeConflict
	}
	if m.replaces == nil {
		return nil
	}
	var account value.ID
	e = f.tx.QueryRow(ctx, "SELECT p.session_id,p.bank_credit_id,p.custody_account_id"+reservedFunds+` AND p.id=$1 AND p.amount=$2 AND p.received_on=$3 AND p.channel=$4 AND p.origin='counter'`, *m.replaces, m.amount, m.received, m.channel).Scan(&m.session, &m.credit, &account)
	if errors.Is(e, pgx.ErrNoRows) {
		return a.FeeConflict
	}
	if e != nil {
		return feeStorageError("check replacement", e)
	}
	if account != m.account {
		return a.FeeCustodyUnavailable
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
