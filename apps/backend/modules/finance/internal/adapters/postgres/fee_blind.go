package postgres

import (
	"context"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

// blindFees holds identifiers only. A staff member who may count another desk's cash cannot
// recover the amount by filtering a list, asking for a correction or replaying an earlier command.
type blindFees struct {
	invoices, payments, sessions, contributions, receipts, corrections, offered []value.ID
}

func (b blindFees) any() bool { return len(b.payments)+len(b.contributions) > 0 }

// Follow the immutable chain back to a zero balance or the boundary of a completed count.
// The clock cannot distinguish simultaneous receipts, and the settlement itself may come
// after a receipt that belongs to the next count. A return or shortage never clears the desk.
const uncountedFees = `WITH RECURSIVE trail AS (
 SELECT p.account_id,p.prev_posting_id,p.journal_id,o.id IS NOT NULL offered
 FROM ledger_account l JOIN ledger_posting p ON p.id=l.last_posting_id AND p.account_id=l.id
 LEFT JOIN fee_handover o ON o.custody_account_id=l.id AND o.through_posting_id=p.id AND o.status IN ('open','disputed')
 WHERE l.kind IN ('fee_cash','contribution_cash') AND l.holder_kind='staff' AND l.holder_id<>$1 AND l.balance>0
 UNION ALL
 SELECT p.account_id,p.prev_posting_id,p.journal_id,t.offered OR o.id IS NOT NULL
 FROM trail t JOIN ledger_posting p ON p.id=t.prev_posting_id AND p.account_id=t.account_id
 LEFT JOIN fee_handover h ON h.custody_account_id=p.account_id AND h.through_posting_id=p.id AND h.status='settled'
 LEFT JOIN fee_handover o ON o.custody_account_id=p.account_id AND o.through_posting_id=p.id AND o.status IN ('open','disputed')
 WHERE p.balance_after>0 AND h.id IS NULL
), cash AS (
 SELECT p.id,p.session_id,t.offered FROM trail t JOIN fee_payment p ON p.journal_id=t.journal_id
), gifts AS (
 SELECT c.id FROM trail t JOIN fee_contribution c ON c.journal_id=t.journal_id
), bills AS (
 SELECT DISTINCT invoice_id FROM fee_payment_allocation WHERE payment_id IN (SELECT id FROM cash)
), changes AS (
 SELECT id FROM fee_correction WHERE invoice_id IN (SELECT invoice_id FROM bills)
 OR payment_id IN (SELECT id FROM cash) OR session_id IN (SELECT session_id FROM cash) OR contribution_id IN (SELECT id FROM gifts)
), slips AS (
 SELECT r.id FROM fee_receipt r WHERE r.contribution_id IN (SELECT id FROM gifts)
 OR r.payment_id IN (SELECT payment_id FROM fee_payment_allocation WHERE invoice_id IN (SELECT invoice_id FROM bills))
 OR r.adjustment_id IN (SELECT id FROM fee_adjustment WHERE correction_id IN (SELECT id FROM changes))
)
SELECT ARRAY(SELECT invoice_id FROM bills), ARRAY(SELECT id FROM cash), ARRAY(SELECT DISTINCT session_id FROM cash WHERE session_id IS NOT NULL),
 ARRAY(SELECT id FROM gifts),ARRAY(SELECT id FROM slips UNION SELECT id FROM fee_receipt WHERE original_receipt_id IN (SELECT id FROM slips)),
 ARRAY(SELECT id FROM changes),ARRAY(SELECT id FROM cash WHERE offered)`

func (f *feeTx) hideUncounted(ctx context.Context) error {
	if f.Desk != nil {
		own, err := f.Desk.OwnOnly(ctx, f.tx, f.c.Staff)
		if err != nil || own {
			return err
		}
	}
	b := &f.hidden
	var held bool
	if err := f.tx.QueryRow(ctx, `SELECT EXISTS(SELECT FROM ledger_account WHERE kind IN ('fee_cash','contribution_cash')
 AND holder_kind='staff' AND holder_id<>$1 AND balance>0)`, f.c.Staff).Scan(&held); err != nil {
		return feeStorageError("check uncounted desks", err)
	}
	if !held {
		return nil
	}
	if err := f.tx.QueryRow(ctx, uncountedFees, f.c.Staff).Scan(&b.invoices, &b.payments, &b.sessions, &b.contributions, &b.receipts, &b.corrections, &b.offered); err != nil {
		return feeStorageError("isolate uncounted cash", err)
	}
	return b.check(f.c)
}

func (b blindFees) check(c a.FeeCommand) error {
	if slices.Contains(b.invoices, c.Target) || slices.Contains(b.receipts, c.Target) {
		return a.FeeCountPending
	}
	if b.any() {
		switch c.Operation {
		case "createCollectionRefund", "decideCollectionRefund", "listGatewaySettlements", "retryGatewayReconciliation":
			return a.FeeCountPending
		}
	}
	switch in := c.Input.(type) {
	case a.FeePaymentCreate:
		if in.ReplacesPaymentID != nil && slices.Contains(b.payments, *in.ReplacesPaymentID) {
			return a.FeeCountPending
		}
		return b.allocations(in.Allocations)
	case a.FeePaymentSessionCreate:
		for _, p := range in.Pupils {
			if err := b.allocations(p.Allocations); err != nil {
				return err
			}
		}
	case a.FeeCorrectionCreate:
		if b.correctionTarget(in.TargetID) {
			return a.FeeCountPending
		}
	case a.FeeStatementConfirmation:
		if slices.Contains(b.invoices, in.FeeInvoiceID) {
			return a.FeeCountPending
		}
	}
	return nil
}

func (b blindFees) correctionTarget(id value.ID) bool {
	return slices.Contains(b.payments, id) || slices.Contains(b.sessions, id) || slices.Contains(b.contributions, id) || slices.Contains(b.invoices, id)
}

func (b blindFees) allocations(lines []a.FeeAllocation) error {
	for _, l := range lines {
		if slices.Contains(b.invoices, l.FeeInvoiceID) {
			return a.FeeCountPending
		}
	}
	return nil
}

// A partial financial report would give the school a false total. Earlier dates and unrelated years stay available.
func (f *feeTx) checkReport(ctx context.Context, year value.ID, from *value.Date, end value.Date) error {
	if !f.hidden.any() {
		return nil
	}
	var affected bool
	err := f.tx.QueryRow(ctx, `SELECT EXISTS(
 SELECT FROM fee_payment p JOIN fee_payment_allocation l ON l.payment_id=p.id JOIN fee_invoice i ON i.id=l.invoice_id
 WHERE p.id=ANY($1::uuid[]) AND p.posted_on<=$2 AND ($3::uuid IS NULL OR i.school_year_id=$3))
 OR EXISTS(SELECT FROM fee_contribution WHERE id=ANY($4::uuid[]) AND posted_on BETWEEN $5 AND $2)`,
		f.hidden.payments, end, optionalFeeID(year), f.hidden.contributions, from).Scan(&affected)
	if err != nil {
		return feeStorageError("check report cash", err)
	}
	if affected {
		return a.FeeCountPending
	}
	return nil
}
