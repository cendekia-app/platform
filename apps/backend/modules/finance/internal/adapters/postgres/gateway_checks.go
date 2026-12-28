package postgres

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

// A nightly reader may reuse a verified report for its day. The job cannot
// insert that evidence, post to the ledger, or read any pupil's identity.
func recordGatewayCheck(ctx context.Context, tx pgx.Tx, clock value.Clock, day value.Date, binding *value.ID) (int32, error) {
	check := a.GatewayReconciliation{ID: value.NewID(), ThroughOn: day.String(), CheckedAt: clock.Now(), Source: "nightly"}
	// Use the same WIB cutoff as value.DayOf on provider credits.
	before := day.AddDays(1).MidnightUTC().Add(-7 * time.Hour)
	var issued, covered bool
	err := tx.QueryRow(ctx, `WITH needed AS (SELECT DISTINCT binding_id FROM collection_instruction WHERE created_at<$2)
 SELECT EXISTS(SELECT FROM needed),NOT EXISTS(SELECT FROM needed n
 WHERE n.binding_id IS DISTINCT FROM $3::uuid AND NOT EXISTS(
 SELECT FROM gateway_reconciliation g WHERE g.through_on=$1 AND g.verified_binding=n.binding_id))`, day, before, binding).Scan(&issued, &covered)
	if err != nil {
		return 0, feeStorageError("check gateway evidence window", err)
	}
	if !issued && binding == nil {
		return 0, nil
	}
	if binding != nil {
		check.Source = "retry"
	}
	err = tx.QueryRow(ctx, gatewayProof, day, before).Scan(&check.Captured, &check.Applied, &check.Refunded, &check.Gross, &check.Cost, &check.Withheld, &check.Bank, &check.IssueCount, &check.Issues)
	if err != nil {
		return 0, feeStorageError("compare merchant records", err)
	}
	for _, amount := range []value.Rupiah{check.Captured, check.Applied, check.Refunded, check.Gross, check.Cost, check.Withheld, check.Bank} {
		if _, err = ledger.ExactSum(0, amount); err != nil {
			return 0, err
		}
	}
	check.Status = domain.GatewayStatus(issued && covered, check.IssueCount, check.Gross, check.Cost, check.Withheld, check.Bank)
	proof, err := json.Marshal(check)
	if err != nil {
		return 0, feeStorageError("encode gateway reconciliation", err)
	}
	if binding == nil {
		_, err = tx.Exec(ctx, `INSERT INTO gateway_reconciliation(id,through_on,created_at,proof) VALUES ($1,$2,$3,$4)`, check.ID, day, check.CheckedAt, proof)
	} else {
		_, err = tx.Exec(ctx, `INSERT INTO gateway_reconciliation(id,through_on,created_at,proof,verified_binding) VALUES ($1,$2,$3,$4,$5)`, check.ID, day, check.CheckedAt, proof, binding)
	}
	if err != nil {
		return 0, feeStorageError("record gateway reconciliation", err)
	}
	if check.Status != "matched" {
		return max(1, check.IssueCount), nil
	}
	return 0, nil
}

func (f *feeTx) gatewayChecks(ctx context.Context, q a.GatewayReconciliationQuery) (any, error) {
	before, err := feeCursor(q.Cursor)
	if err != nil {
		return nil, err
	}
	// Filter the latest version of each day before paging. Otherwise an older
	// review on page two could become a second notice for the same day.
	rows, err := f.tx.Query(ctx, `SELECT g.id,g.proof FROM gateway_reconciliation g
 WHERE ($1 OR NOT EXISTS (SELECT FROM gateway_reconciliation newer WHERE newer.through_on=g.through_on AND newer.id>g.id))
 AND ($2::uuid IS NULL OR g.id<$2) ORDER BY g.id DESC LIMIT $3`, q.History, optionalFeeID(before), q.Limit+1)
	if err != nil {
		return nil, feeStorageError("list gateway checks", err)
	}
	defer rows.Close()
	out := a.GatewayReconciliationPage{Items: []a.GatewayReconciliation{}}
	for rows.Next() {
		var id value.ID
		var check a.GatewayReconciliation
		if err = rows.Scan(&id, &check); err != nil {
			return nil, feeStorageError("read gateway check", err)
		}
		if f.page(id, q.Limit, &out.NextCursor) {
			break
		}
		out.Items = append(out.Items, check)
	}
	return out, feeStorageError("list gateway checks", rows.Err())
}

const gatewayProof = `-- The cutoff belongs to the original evidence. Journals linked to it can post
-- later, when the school next has an open day.
WITH captures AS (
 SELECT c.unit_id,c.id,c.payment_id,c.binding_id,c.gross,c.applied,c.journal_id,c.receipt_id,
        (c.payment_id,c.binding_id,c.instruction_id)=(n.payment_id,n.binding_id,n.instruction_id) AS linked,n.amount AS received,q.invoice_id,r.amount AS receipt_amount,p.id AS payment,p.journal_id AS application,
        p.amount AS paid,p.channel
 FROM gateway_capture c JOIN gateway_notice n ON (n.unit_id,n.id)=(c.unit_id,c.notice_id)
 JOIN collection_request q ON (q.unit_id,q.id)=(c.unit_id,c.instruction_id)
 LEFT JOIN fee_receipt r ON (r.unit_id,r.id)=(c.unit_id,c.receipt_id)
 LEFT JOIN fee_payment p ON (p.unit_id,p.id)=(r.unit_id,r.payment_id)
 WHERE n.received_at<$2
), confirmed AS (
 SELECT r.unit_id,r.id,r.refund_id,r.journal_id,q.amount
 FROM gateway_refund r JOIN collection_refund q USING(unit_id,id)
 WHERE r.completed AND r.confirmed_on<=$1
), batches AS (
 SELECT b.unit_id,b.id,b.batch_id,b.gross,b.cost,b.net,b.withheld,t.journal_id,
        t.line_id,m.id AS candidate,m.amount AS credit,m.received_on,b.reported_on,
        c.disagrees,k.verified_amount,k.settlement_id,
        (b.bank_account_id,b.credit_digest,b.reported_on)=(k.bank_account_id,k.credit_digest,k.verified_on) AS same_credit
 FROM gateway_batch b LEFT JOIN gateway_settlement t USING(unit_id,id)
 LEFT JOIN fee_statement_line m USING(unit_id,bank_account_id,credit_digest)
 LEFT JOIN fee_statement_claim c ON (c.unit_id,c.line_id)=(m.unit_id,m.id)
 LEFT JOIN fee_bank_credit k ON (k.unit_id,k.id)=(c.unit_id,c.bank_credit_id)
 WHERE b.reported_on<=$1
), expected AS (
 SELECT journal_id,payment_id AS reference,id AS source_ref,'finance.gateway_capture' AS source,
        jsonb_build_object('fee_clearing',gross,'fee_gateway_suspense',-gross) AS legs FROM captures
 UNION ALL SELECT application,payment_id,payment,'finance.gateway_application',
        jsonb_build_object('fee_gateway_suspense',applied,'student_fee_receivable',-applied)
 FROM captures WHERE applied>0
 UNION ALL SELECT journal_id,refund_id,id,'finance.gateway_refund',
        jsonb_build_object('fee_gateway_suspense',amount,'fee_refund_payable',-amount) FROM confirmed
 UNION ALL SELECT journal_id,batch_id,id,'finance.gateway_settlement',
        jsonb_strip_nulls(jsonb_build_object('fee_bank',net,'fee_clearing',-gross,
          'fee_gateway_expense',nullif(cost,0),'fee_refund_payable',nullif(withheld,0)))
 FROM batches WHERE line_id IS NOT NULL
), actual AS (
 SELECT j.id,j.source_ref,j.source,jsonb_object_agg(a.kind,p.amount) AS legs,count(*) AS entries
 FROM ledger_journal j JOIN ledger_posting p ON p.journal_id=j.id JOIN ledger_account a ON a.id=p.account_id
 WHERE j.id IN (SELECT journal_id FROM expected)
 GROUP BY j.id
), differences AS (
 SELECT 'journal' AS kind,e.reference,NULL::bigint AS wanted,NULL::bigint AS observed FROM expected e
 LEFT JOIN actual j ON j.id=e.journal_id
 WHERE (j.source_ref,j.source,j.legs) IS DISTINCT FROM (e.source_ref,e.source,e.legs)
 OR j.entries<>(SELECT count(*) FROM jsonb_object_keys(e.legs))
 UNION ALL SELECT 'journal',j.source_ref,NULL,NULL FROM ledger_journal j WHERE j.posted_on<=$1
 AND j.source IN ('finance.gateway_capture','finance.gateway_application','finance.gateway_refund','finance.gateway_settlement')
 AND NOT EXISTS(SELECT FROM expected e WHERE e.journal_id=j.id)
 UNION ALL SELECT 'receipt',c.payment_id,c.applied,c.receipt_amount FROM captures c
 WHERE c.applied>0 AND (c.receipt_amount IS DISTINCT FROM c.applied OR c.paid IS DISTINCT FROM c.applied OR c.channel IS DISTINCT FROM 'online'
 OR (SELECT sum(a.amount) FROM fee_payment_allocation a WHERE a.payment_id=c.payment) IS DISTINCT FROM c.applied
 OR (SELECT sum(a.amount) FROM fee_payment_allocation a WHERE a.payment_id=c.payment AND a.invoice_id=c.invoice_id) IS DISTINCT FROM c.applied)
 UNION ALL SELECT 'payment',payment_id,gross,received FROM captures WHERE gross<>received OR NOT linked
 UNION ALL SELECT 'unbatched',c.payment_id,c.gross,NULL FROM captures c WHERE NOT EXISTS(
   SELECT FROM gateway_batch_item i JOIN batches b ON b.id=i.batch_id WHERE i.capture_id=c.id)
 UNION ALL SELECT 'withholding',r.refund_id,r.amount,NULL FROM confirmed r WHERE NOT EXISTS(
   SELECT FROM gateway_batch_item i JOIN batches b ON b.id=i.batch_id WHERE i.request_id=r.id)
 UNION ALL SELECT 'unconfirmed',q.id,q.amount,NULL FROM collection_refund q JOIN collection_decision d USING(unit_id,id)
 WHERE d.approved AND d.created_at<$2 AND NOT EXISTS(SELECT FROM gateway_refund r WHERE r.id=q.id AND r.confirmed_on<=$1)
 UNION ALL SELECT 'bank',batch_id,net,credit FROM batches WHERE line_id IS NULL
   OR candidate IS DISTINCT FROM line_id OR disagrees IS DISTINCT FROM false OR credit IS DISTINCT FROM net
   OR same_credit IS DISTINCT FROM true OR received_on IS DISTINCT FROM reported_on OR settlement_id IS DISTINCT FROM id OR verified_amount IS DISTINCT FROM net
 UNION ALL SELECT 'statement',l.id,NULL,l.amount FROM fee_statement_line l
 WHERE l.received_on<=$1 AND EXISTS(SELECT FROM collection_instruction i WHERE i.bank_account_id=l.bank_account_id AND i.created_at<$2)
 AND NOT EXISTS (SELECT FROM batches b WHERE b.candidate=l.id)
 AND NOT EXISTS (SELECT FROM fee_statement_claim c WHERE c.line_id=l.id AND NOT c.disagrees)
 UNION ALL SELECT 'disputed',n.payment_id,NULL,n.amount FROM gateway_notice n WHERE n.disputed AND n.received_at<$2
 UNION ALL SELECT x.issue,x.provider_id,NULL,NULL FROM gateway_exception x WHERE x.reported_on<=$1 AND
  (x.issue='conflict' OR NOT (EXISTS(SELECT FROM gateway_batch b WHERE b.binding_id=x.binding_id AND b.batch_id=x.provider_id AND b.reported_on<=$1)
  OR EXISTS(SELECT FROM gateway_refund r WHERE r.binding_id=x.binding_id AND r.refund_id=x.provider_id AND r.confirmed_on<=$1)))
), issues AS (
 SELECT DISTINCT kind,reference,wanted,observed FROM differences
)
SELECT (SELECT coalesce(sum(gross),0)::bigint FROM captures),
       (SELECT coalesce(sum(applied),0)::bigint FROM captures),
       (SELECT coalesce(sum(amount),0)::bigint FROM confirmed),
       coalesce(sum(gross),0)::bigint,coalesce(sum(cost),0)::bigint,coalesce(sum(withheld),0)::bigint,coalesce(sum(credit),0)::bigint,
       (SELECT count(*) FROM issues),
       (SELECT coalesce(jsonb_agg(x),'[]') FROM (SELECT * FROM issues ORDER BY kind,reference LIMIT 100) x)
FROM batches WHERE line_id IS NOT NULL`
