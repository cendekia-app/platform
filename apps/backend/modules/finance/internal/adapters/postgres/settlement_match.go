package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

type bankMatch struct {
	id, binding, provider, bank, line value.ID
	digest                            []byte
	day                               value.Date
	net, cost, gross, withheld        value.Rupiah
}

// Both orderings take the fee lock. Fingerprints of the bank reference are
// comparable only on the original school account.
func (f *feeTx) matchBatch(ctx context.Context, bank value.ID, digest []byte) (string, error) {
	m := bankMatch{bank: bank, digest: digest}
	var agrees, claimed, review bool
	err := f.tx.QueryRow(ctx, `SELECT b.id,b.binding_id,b.batch_id,b.reported_on,b.net,b.cost,b.gross,b.withheld,s.id,
 s.amount=b.net AND b.reported_on=s.received_on, c.id IS NOT NULL,
 EXISTS(SELECT FROM gateway_exception x WHERE x.binding_id=b.binding_id AND x.provider_id=b.batch_id AND x.issue='conflict')
 OR EXISTS(SELECT FROM gateway_batch_item x JOIN (`+captureBalance+`) v ON (v.unit_id,v.id)=(x.unit_id,x.capture_id)
 WHERE x.unit_id=b.unit_id AND x.batch_id=b.id AND v.disputed)
 FROM gateway_batch b JOIN fee_statement_line s USING(unit_id,bank_account_id,credit_digest)
 LEFT JOIN fee_statement_claim c ON (c.unit_id,c.line_id)=(s.unit_id,s.id)
 WHERE b.bank_account_id=$1 AND b.credit_digest=$2
 AND NOT EXISTS(SELECT FROM gateway_settlement p WHERE p.unit_id=b.unit_id AND p.id=b.id)`, bank, digest).Scan(
		&m.id, &m.binding, &m.provider, &m.day, &m.net, &m.cost, &m.gross, &m.withheld, &m.line, &agrees, &claimed, &review)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", feeStorageError("compare settlement with statement", err)
	}
	if review {
		return "conflict", nil
	}
	if claimed || !agrees {
		return "bank", nil
	}
	var open bool
	err = f.tx.QueryRow(ctx, `SELECT l.status='open' FROM bank_account b JOIN ledger_account l ON (l.unit_id,l.id)=(b.unit_id,b.ledger_account_id)
 WHERE b.id=$1 FOR SHARE OF l`, bank).Scan(&open)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return "", feeStorageError("verify settlement bank", err)
	}
	if !open {
		return "bank", nil
	}
	return "", f.settle(ctx, m)
}

func (f *feeTx) settle(ctx context.Context, m bankMatch) error {
	_, err := f.tx.Exec(ctx, `INSERT INTO fee_bank_credit(id,bank_account_id,credit_digest,verified_amount,verified_on,evidence_reference,verifier_subject,claim_owner,settlement_id)
 VALUES($1,$2,$3,$4,$5,$6,$7,'settlement',$8)`, value.NewID(), m.bank, m.digest, m.net, m.day, m.line.String(), m.binding, m.id)
	if err != nil {
		return feeStorageError("claim statement credit", err)
	}
	if err = f.linkStatement(ctx, m.bank, m.digest); err != nil {
		return err
	}
	journal, err := f.postGateway(ctx, ledger.SourceGatewaySettlement, m.id, m.binding, []gatewayLeg{
		{ledger.KindFeeBank, m.net}, {ledger.KindGatewayExpense, m.cost}, {ledger.KindRefundPayable, m.withheld}, {ledger.KindFeeClearing, -m.gross},
	}, m.bank)
	if err != nil {
		return err
	}
	_, err = f.tx.Exec(ctx, "INSERT INTO gateway_settlement(id,line_id,journal_id,created_at) VALUES($1,$2,$3,$4)", m.id, m.line, journal, f.clock.Now())
	if err != nil {
		return feeStorageError("record bank settlement", err)
	}
	if err = f.Audit.Record(ctx, f.tx, audit.Entry{Action: "finance.gateway_settlement.match", TargetType: "finance.gateway_settlement", TargetID: m.id}); err != nil {
		return a.FeeError("audit-unavailable")
	}
	return nil
}

func (f *feeTx) settlements(ctx context.Context, q a.GatewayHistoryQuery) (any, error) {
	before, err := feeCursor(q.Cursor)
	if err != nil {
		return nil, err
	}
	rows, err := f.tx.Query(ctx, `SELECT id,provider,day,gross,cost,withheld,net,status,line_id FROM (
 SELECT b.id,b.batch_id AS provider,b.reported_on::text AS day,b.gross,b.cost,b.withheld,b.net,
 CASE WHEN t.id IS NOT NULL THEN 'matched' WHEN s.id IS NOT NULL THEN 'bank' ELSE 'waiting' END AS status,s.id AS line_id
 FROM gateway_batch b LEFT JOIN gateway_settlement t USING(unit_id,id)
 LEFT JOIN fee_statement_line s ON (s.unit_id,s.bank_account_id,s.credit_digest)=(b.unit_id,b.bank_account_id,b.credit_digest)
 UNION ALL SELECT e.id,e.provider_id,e.reported_on::text,0,0,0,0,e.issue,NULL FROM gateway_exception e
 ) history WHERE ($1::uuid IS NULL OR id<$1) ORDER BY id DESC LIMIT $2`, optionalFeeID(before), q.Limit+1)
	if err != nil {
		return nil, feeStorageError("list settlements", err)
	}
	defer rows.Close()
	out := a.GatewaySettlementPage{Items: []a.GatewaySettlement{}}
	for rows.Next() {
		var item a.GatewaySettlement
		if err = rows.Scan(&item.ID, &item.ProviderID, &item.Date, &item.Gross, &item.Cost, &item.Withheld, &item.Net, &item.Status, &item.LineID); err != nil {
			return nil, feeStorageError("read settlement", err)
		}
		if f.page(item.ID, q.Limit, &out.NextCursor) {
			break
		}
		out.Items = append(out.Items, item)
	}
	return out, feeStorageError("list settlements", rows.Err())
}
