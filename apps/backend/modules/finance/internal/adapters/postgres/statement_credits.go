package postgres

import (
	"bytes"
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

func (f *feeTx) importStatement(ctx context.Context, in a.FeeStatementImport) (any, error) {
	if f.Desk == nil {
		return nil, a.FeeCustodyUnavailable
	}
	account, err := f.Desk.Pocket(ctx, f.tx, f.c.Staff, "fee", "bank_transfer", &in.BankAccountID)
	if err != nil {
		return nil, err
	}
	if !account.Valid() || account.Kind != ledger.KindFeeBank || account.Holder != ledger.HolderBankAccount {
		return nil, a.FeeCustodyUnavailable
	}
	bank := account.HolderID
	var suffix string
	err = f.tx.QueryRow(ctx, `SELECT b.account_number_last4 FROM bank_account b
 JOIN ledger_account l ON (l.unit_id,l.id)=(b.unit_id,b.ledger_account_id)
 WHERE b.id=$1 AND l.status='open' AND NOT EXISTS (
 SELECT 1 FROM bank_account other JOIN ledger_account ol ON (ol.unit_id,ol.id)=(other.unit_id,other.ledger_account_id)
 WHERE other.unit_id=b.unit_id AND other.id<>b.id AND other.account_number_last4=b.account_number_last4 AND ol.status='open')`, bank).Scan(&suffix)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, a.FeeStatementInvalid
	}
	if err != nil {
		return nil, feeStorageError("check statement account", err)
	}
	if err = in.Validate(suffix, f.today); err != nil {
		return nil, err
	}
	f.c.Target = bank
	var out a.FeeStatementResult
	for _, line := range in.Lines {
		added, err := f.importCredit(ctx, bank, line)
		if err != nil {
			return nil, err
		}
		if added {
			out.Added++
		} else {
			out.Repeated++
		}
	}
	return out, nil
}

func (f *feeTx) importCredit(ctx context.Context, bank value.ID, line a.FeeStatementCredit) (bool, error) {
	digest, err := f.Desk.BankDigest(ctx, f.tx, bank, line.Reference)
	if err != nil || len(digest) != 32 {
		return false, a.FeeStatementInvalid
	}
	// All fee writers take the same unit lock. Compare both sources before accepting a repeat.
	var conflict bool
	err = f.tx.QueryRow(ctx, `SELECT EXISTS (
 SELECT FROM fee_statement_line WHERE bank_account_id=$1 AND credit_digest=$2 AND (amount<>$3 OR received_on<>$4)
 UNION ALL
 SELECT FROM fee_bank_credit WHERE bank_account_id=$1 AND credit_digest=$2 AND (verified_amount<>$3 OR verified_on<>$4))`, bank, digest, line.Amount, line.ReceivedOn).Scan(&conflict)
	if err != nil {
		return false, feeStorageError("compare statement credit", err)
	}
	if conflict {
		return false, a.FeeStatementConflict
	}
	tag, err := f.tx.Exec(ctx, `INSERT INTO fee_statement_line(id,bank_account_id,credit_digest,reference_suffix,received_on,amount,importer_subject)
 VALUES($1,$2,$3,$4,$5,$6,$7) ON CONFLICT(unit_id,bank_account_id,credit_digest) DO NOTHING`, value.NewID(), bank, digest, line.Reference[len(line.Reference)-4:], line.ReceivedOn, line.Amount, f.c.Subject)
	if err != nil {
		return false, feeStorageError("save statement credit", err)
	}
	if tag.RowsAffected() == 0 {
		return false, nil
	}
	if err = f.linkStatement(ctx, bank, digest); err != nil {
		return false, err
	}
	// A mismatch remains visible on the batch. It cannot prevent the school importing other lines.
	_, err = f.matchBatch(ctx, bank, digest)
	return true, err
}

// An independently verified counter entry can precede or follow the import.
func (f *feeTx) linkStatement(ctx context.Context, bank value.ID, digest []byte) error {
	_, err := f.tx.Exec(ctx, `INSERT INTO fee_statement_claim(id,line_id,bank_credit_id,disagrees)
 SELECT $1,s.id,c.id,s.amount<>c.verified_amount OR s.received_on<>c.verified_on
 FROM fee_statement_line s JOIN fee_bank_credit c USING (unit_id,bank_account_id,credit_digest)
 WHERE s.bank_account_id=$2 AND s.credit_digest=$3`, value.NewID(), bank, digest)
	return feeStorageError("link bank credit", err)
}

func (f *feeTx) confirmStatement(ctx context.Context, in a.FeeStatementConfirmation) (any, error) {
	if !in.Verified() || f.Desk == nil {
		return nil, a.FeeError("bank-credit-unverified")
	}
	var bank value.ID
	var digest []byte
	var amount value.Rupiah
	var received string
	var used bool
	err := f.tx.QueryRow(ctx, `SELECT s.bank_account_id,s.credit_digest,s.amount,s.received_on::text,c.id IS NOT NULL
 FROM fee_statement_line s LEFT JOIN fee_statement_claim c ON (c.unit_id,c.line_id)=(s.unit_id,s.id)
 WHERE s.id=$1`, f.c.Target).Scan(&bank, &digest, &amount, &received, &used)
	if err != nil {
		return nil, feeStorageError("read statement line", err)
	}
	if used {
		return nil, a.FeeError("bank-credit-duplicate")
	}
	entered, err := f.Desk.BankDigest(ctx, f.tx, bank, in.Reference)
	if err != nil || !bytes.Equal(entered, digest) {
		return nil, a.FeeError("bank-credit-unverified")
	}
	evidence := f.c.Target.String()
	f.c.Input = a.FeePaymentCreate{Channel: "bank_transfer", BankAccountID: &bank, BankCreditReference: &in.Reference, BankCreditChecked: &in.Checked, EvidenceReference: &evidence, Amount: amount, ReceivedOn: received, Allocations: []a.FeeAllocation{{FeeInvoiceID: in.FeeInvoiceID, Amount: amount}}}
	return f.collect(ctx)
}
