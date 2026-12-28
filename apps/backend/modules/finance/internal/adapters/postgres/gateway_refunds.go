package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

// A final outcome must identify the approved request, original payment and merchant.
// Confirmation changes the creditor, never the pupil's paid amount.
func (f *feeTx) confirmProviderRefund(ctx context.Context, report a.ProviderReport, r a.RefundResult) (string, error) {
	if !r.Final() {
		return "refund", nil
	}
	var decided time.Time
	var disputed bool
	err := f.tx.QueryRow(ctx, `SELECT d.created_at,b.disputed FROM collection_refund q JOIN collection_decision d USING(unit_id,id)
 JOIN (`+captureBalance+`) b ON (b.unit_id,b.id)=(q.unit_id,q.capture_id)
 JOIN gateway_capture c ON (c.unit_id,c.id)=(q.unit_id,q.capture_id)
 JOIN collection_instruction i ON (i.unit_id,i.id)=(c.unit_id,c.instruction_id)
 WHERE q.id=$1 AND b.binding_id=$2 AND b.payment_id=$3 AND q.amount=$4 AND d.approved AND i.bank_account_id=$5`,
		r.Request, report.Binding, r.Payment, r.Amount, report.Bank).Scan(&decided, &disputed)
	if errors.Is(err, pgx.ErrNoRows) {
		return "refund", nil
	}
	if err != nil {
		return "", feeStorageError("check provider refund", err)
	}
	if disputed || value.DayOf(decided).After(report.Day) {
		return "refund", nil
	}
	done := r.Status == "completed"
	var same bool
	err = f.tx.QueryRow(ctx, `SELECT id=$1 AND binding_id=$2 AND refund_id=$3 AND completed=$4 AND confirmed_on=$5
 FROM gateway_refund WHERE id=$1 OR (binding_id=$2 AND refund_id=$3)`, r.Request, report.Binding, r.Refund, done, report.Day).Scan(&same)
	if err == nil {
		if !same {
			return "conflict", nil
		}
		return "", nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", feeStorageError("compare refund confirmation", err)
	}
	var journal *value.ID
	if done {
		id, err := f.postGateway(ctx, ledger.SourceGatewayRefund, r.Request, report.Binding, []gatewayLeg{{ledger.KindGatewaySuspense, r.Amount}, {ledger.KindRefundPayable, -r.Amount}}, value.ID{})
		if err != nil {
			return "", err
		}
		journal = &id
	}
	_, err = f.tx.Exec(ctx, `INSERT INTO gateway_refund(id,binding_id,refund_id,confirmed_on,completed,journal_id,created_at) VALUES($1,$2,$3,$4,$5,$6,$7)`, r.Request, report.Binding, r.Refund, report.Day, done, journal, f.clock.Now())
	return "", feeStorageError("confirm provider refund", err)
}

type gatewayLeg struct {
	kind   ledger.Kind
	amount value.Rupiah
}

func (f *feeTx) postGateway(ctx context.Context, source ledger.Source, ref, binding value.ID, legs []gatewayLeg, bank value.ID) (value.ID, error) {
	book := f.book()
	on, err := book.OpenDayShared(ctx, f.tx)
	if err != nil {
		return value.ID{}, err
	}
	j := ledger.Journal{Source: source, SourceRef: ref, On: on, RecordedBy: binding}
	for _, leg := range legs {
		if leg.amount == 0 {
			continue
		}
		spec := ledger.AccountSpec{Kind: leg.kind, Holder: ledger.HolderUnit}
		if leg.kind == ledger.KindFeeBank {
			spec.Holder, spec.HolderID = ledger.HolderBankAccount, bank
		}
		id, err := book.EnsureAccount(ctx, f.tx, spec)
		if err != nil {
			return value.ID{}, err
		}
		j.Postings = append(j.Postings, ledger.Posting{Account: id, Amount: leg.amount})
	}
	return book.Post(ctx, f.tx, j)
}
