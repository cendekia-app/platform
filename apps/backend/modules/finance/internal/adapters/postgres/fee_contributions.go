package postgres

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

func (f *feeTx) contribution(ctx context.Context, in a.FeeContributionCreate) (any, error) {
	m := collection{amount: in.Amount, channel: in.Channel, bank: in.BankAccountID, reference: in.BankCreditReference, evidence: in.EvidenceReference, checked: in.BankCreditChecked}
	if e := f.collectionDay(ctx, &m, in.ReceivedOn); e != nil {
		return nil, e
	}
	rule, e := f.rule(ctx, "contribution", m.posted, true, false)
	if e != nil {
		return nil, e
	}
	if e = f.custody(ctx, &m, "contribution"); e != nil {
		return nil, e
	}
	b := f.book()
	income, e := b.EnsureAccount(ctx, f.tx, ledger.AccountSpec{Kind: ledger.KindContributionIncome, Holder: ledger.HolderUnit})
	if e != nil {
		return nil, e
	}
	id := value.NewID()
	f.c.Target = id
	j, e := b.Post(ctx, f.tx, ledger.Journal{Source: ledger.SourceFeeContribution, SourceRef: id, On: m.posted, RecordedBy: f.c.Staff, Postings: []ledger.Posting{{Account: m.account, Amount: m.amount}, {Account: income, Amount: -m.amount}}})
	if e != nil {
		return nil, e
	}
	_, e = f.tx.Exec(ctx, `INSERT INTO fee_contribution(id,channel,received_on,posted_on,recorder_subject,recorder_staff,custody_account_id,bank_credit_id,journal_id,amount,authority_record_id,authority_revision)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`, id, m.channel, m.received, m.posted, f.c.Subject, f.c.Staff, m.account, m.credit, j, m.amount, rule.AuthorityRecordID, rule.Revision)
	if e != nil {
		return nil, feeStorageError("contribution", e)
	}
	receipt, e := f.number(ctx, a.FeeReceipt{Kind: "contribution", ReceivedOn: &in.ReceivedOn, PostedOn: m.posted.String(), Amount: m.amount, Channel: &m.channel, Lines: []a.FeeReceiptLine{{Description: "Sumbangan sukarela", Amount: m.amount}}}, nil, &id, nil)
	if e != nil {
		return nil, e
	}
	scope, _ := tenancy.From(ctx)
	return receipt, f.publish(ctx, f.tx, "finance.fee_contribution_recorded", map[string]any{"unit_id": scope.Unit, "contribution_id": id, "receipt_id": receipt.ID, "posted_on": m.posted, "amount": m.amount})
}
