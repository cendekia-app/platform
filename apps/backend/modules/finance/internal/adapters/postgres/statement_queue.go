package postgres

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

func (f *feeTx) statementLines(ctx context.Context, q a.FeeStatementQuery) (any, error) {
	before, err := feeCursor(q.Cursor)
	if err != nil {
		return nil, err
	}
	rows, err := f.tx.Query(ctx, `SELECT s.id,b.label,b.account_number_last4,s.received_on::text,s.reference_suffix,s.amount,
 CASE WHEN c.disagrees THEN 'conflict' WHEN c.id IS NULL AND EXISTS (SELECT FROM collection_instruction i WHERE i.unit_id=s.unit_id AND i.bank_account_id=s.bank_account_id) THEN 'gateway'
 WHEN c.id IS NULL THEN 'pending' ELSE 'claimed' END
 FROM fee_statement_line s JOIN bank_account b ON (s.unit_id,s.bank_account_id)=(b.unit_id,b.id)
 LEFT JOIN fee_statement_claim c ON (c.unit_id,c.line_id)=(s.unit_id,s.id)
 WHERE ($1::uuid IS NULL OR s.id<$1) AND ($2='all' OR ($2='pending')=(c.id IS NULL OR c.disagrees))
 AND ($4::text='' OR right(upper(s.reference_suffix),length($4))=upper($4)) ORDER BY s.id DESC LIMIT $3`, optionalFeeID(before), q.Status, q.Limit+1, q.Suffix)
	if err != nil {
		return nil, feeStorageError("list statement lines", err)
	}
	defer rows.Close()
	page := a.FeeStatementPage{Items: []a.FeeStatementLine{}}
	var amounts []int64
	for rows.Next() {
		var l a.FeeStatementLine
		if err := rows.Scan(&l.ID, &l.BankLabel, &l.AccountLast4, &l.ReceivedOn, &l.ReferenceSuffix, &l.Amount, &l.Status); err != nil {
			return nil, feeStorageError("scan statement", err)
		}
		if f.page(l.ID, q.Limit, &page.NextCursor) {
			break
		}
		page.Items = append(page.Items, l)
		if l.Status == "pending" {
			amounts = append(amounts, int64(l.Amount))
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, feeStorageError("list statement lines", err)
	}
	if len(amounts) > 0 {
		if err := f.suggestInvoices(ctx, page.Items, amounts); err != nil {
			return nil, err
		}
	}
	return page, nil
}

func (f *feeTx) suggestInvoices(ctx context.Context, lines []a.FeeStatementLine, amounts []int64) error {
	rows, err := f.tx.Query(ctx, invoiceSelect+` WHERE i.id<>ALL(coalesce($2::uuid[],'{}')) AND b.balance IN (
 SELECT balance FROM fee_invoice_balance WHERE invoice_id<>ALL(coalesce($2::uuid[],'{}')) AND balance=ANY($1::bigint[]) GROUP BY balance HAVING count(*)=1)`, amounts, f.hidden.invoices)
	if err != nil {
		return feeStorageError("suggest invoices", err)
	}
	defer rows.Close()
	var invoices []a.FeeInvoice
	for rows.Next() {
		i, err := scanInvoice(rows, f.today)
		if err != nil {
			return err
		}
		invoices = append(invoices, i)
		f.targets = append(f.targets, i.ID)
	}
	if err := rows.Err(); err != nil {
		return feeStorageError("suggest invoices", err)
	}
	if len(invoices) == 0 {
		return nil
	}
	if _, err = f.invoiceDisplay(ctx, a.FeeInvoicePage{Items: invoices}); err != nil {
		return err
	}
	matches := make(map[value.Rupiah]*a.FeeInvoice, len(invoices))
	for i := range invoices {
		matches[invoices[i].Balance] = &invoices[i]
	}
	for i := range lines {
		if lines[i].Status == "pending" {
			lines[i].Suggested = matches[lines[i].Amount]
		}
	}
	return nil
}
