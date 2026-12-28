package postgres

import (
	"context"
	"slices"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

// Under the common unit lock only rejection or confirmed failure releases a hold.
// A completed refund also reduces the remaining suspense balance.
const captureBalance = `SELECT c.unit_id,c.id,c.binding_id,c.payment_id,r.channel,r.invoice_id,
       c.gross-c.applied-coalesce(h.returned,0) AS held,c.gross-c.applied-coalesce(h.reserved,0) AS available,
       EXISTS (SELECT FROM gateway_notice x WHERE x.unit_id=c.unit_id AND x.binding_id=c.binding_id AND x.disputed
                 AND (x.payment_id=c.payment_id OR x.event_id=n.event_id)) AS disputed
FROM gateway_capture c
JOIN gateway_notice n ON (n.unit_id,n.id)=(c.unit_id,c.notice_id)
JOIN collection_request r ON (r.unit_id,r.id)=(c.unit_id,c.instruction_id)
LEFT JOIN LATERAL (
    SELECT sum(q.amount)::bigint AS reserved, sum(q.amount) FILTER(WHERE g.completed)::bigint AS returned
    FROM collection_refund q LEFT JOIN collection_decision d USING (unit_id,id) LEFT JOIN gateway_refund g USING (unit_id,id)
    WHERE q.unit_id=c.unit_id AND q.capture_id=c.id AND d.approved IS DISTINCT FROM false AND g.completed IS DISTINCT FROM false
) h ON true`

func (f *feeTx) requestRefund(ctx context.Context, in a.CollectionRefundCreate) (any, error) {
	if !slices.Contains([]string{"duplicate", "unallocated", "excess"}, in.Reason) || in.Amount < 1 || in.Amount > 100000000 {
		return nil, a.FeeInvalid
	}
	var disputed bool
	var available value.Rupiah
	err := f.tx.QueryRow(ctx, "SELECT disputed,available FROM ("+captureBalance+") b WHERE id=$1 AND invoice_id<>ALL(coalesce($2::uuid[],'{}'))", in.CaptureID, f.hidden.invoices).Scan(&disputed, &available)
	if err != nil {
		return nil, feeStorageError("check refundable capture", err)
	}
	if disputed || available < in.Amount {
		return nil, a.FeeError("refund-unavailable")
	}
	f.c.Target = value.NewID()
	_, err = f.tx.Exec(ctx, `INSERT INTO collection_refund(id,capture_id,amount,reason,maker_staff,maker_subject,created_at)
 VALUES($1,$2,$3,$4,$5,$6,$7)`, f.c.Target, in.CaptureID, in.Amount, in.Reason, f.c.Staff, f.c.Subject, f.clock.Now())
	if err != nil {
		return nil, feeStorageError("reserve collection refund", err)
	}
	return f.refund(ctx)
}

func (f *feeTx) decideRefund(ctx context.Context, in a.FeeDecision) (any, error) {
	approved := in.Decision == "approve"
	if !approved && in.Decision != "reject" || approved != (in.DecisionReason == "evidence_confirmed") || !approved && !slices.Contains([]string{"duplicate", "evidence_insufficient", "policy_mismatch"}, in.DecisionReason) {
		return nil, a.FeeInvalid
	}
	current, err := f.refund(ctx)
	if err != nil {
		return nil, err
	}
	if current.Version != f.c.Version || current.Status != "pending" {
		return nil, a.FeeVersion
	}
	if !current.CanDecide {
		return nil, a.FeeError("refund-maker")
	}
	if approved && current.Disputed {
		return nil, a.FeeError("refund-unavailable")
	}
	_, err = f.tx.Exec(ctx, `INSERT INTO collection_decision(id,maker_staff,maker_subject,checker_staff,checker_subject,approved,reason,created_at)
 SELECT id,maker_staff,maker_subject,$2,$3,$4,$5,$6 FROM collection_refund WHERE id=$1`, f.c.Target, f.c.Staff, f.c.Subject, approved, in.DecisionReason, f.clock.Now())
	if err != nil {
		return nil, feeStorageError("decide collection refund", err)
	}
	return f.refund(ctx)
}

const refundSelect = `SELECT q.id,q.capture_id,q.amount,q.reason,q.maker_staff,q.created_at,b.channel,b.payment_id,b.available,b.disputed,
 CASE WHEN g.completed THEN 'completed' WHEN NOT g.completed THEN 'failed' WHEN d.approved THEN 'approved' WHEN NOT d.approved THEN 'rejected' ELSE 'pending' END,
 CASE WHEN d.id IS NULL THEN 1 WHEN g.id IS NULL THEN 2 ELSE 3 END,
 d.id IS NULL AND q.maker_staff<>$1 AND q.maker_subject<>$2
 FROM collection_refund q JOIN (` + captureBalance + `) b ON (b.unit_id,b.id)=(q.unit_id,q.capture_id)
 LEFT JOIN collection_decision d ON (d.unit_id,d.id)=(q.unit_id,q.id)
 LEFT JOIN gateway_refund g ON (g.unit_id,g.id)=(q.unit_id,q.id)
 WHERE b.invoice_id<>ALL(coalesce($3::uuid[],'{}'))`

func scanRefund(row pgx.Row) (a.CollectionRefund, error) {
	var r a.CollectionRefund
	err := row.Scan(&r.ID, &r.CaptureID, &r.Amount, &r.Reason, &r.RequestedBy, &r.RequestedAt, &r.Channel, &r.PaymentID, &r.Available, &r.Disputed, &r.Status, &r.Version, &r.CanDecide)
	return r, feeStorageError("read collection refund", err)
}
func (f *feeTx) refund(ctx context.Context) (a.CollectionRefund, error) {
	return scanRefund(f.tx.QueryRow(ctx, refundSelect+" AND q.id=$4", f.c.Staff, f.c.Subject, f.hidden.invoices, f.c.Target))
}
func (f *feeTx) refunds(ctx context.Context, in a.CollectionRefundQuery) (any, error) {
	before, err := feeCursor(in.Cursor)
	if err != nil {
		return nil, err
	}
	rows, err := f.tx.Query(ctx, refundSelect+" AND ($4::uuid IS NULL OR q.id<$4) AND (NOT $6 OR d.id IS NULL) ORDER BY q.id DESC LIMIT $5", f.c.Staff, f.c.Subject, f.hidden.invoices, optionalFeeID(before), in.Limit+1, in.Pending)
	if err != nil {
		return nil, feeStorageError("list collection refunds", err)
	}
	defer rows.Close()
	page := a.CollectionRefundPage{Items: []a.CollectionRefund{}}
	for rows.Next() {
		r, err := scanRefund(rows)
		if err != nil {
			return nil, err
		}
		if f.page(r.ID, in.Limit, &page.NextCursor) {
			break
		}
		page.Items = append(page.Items, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, feeStorageError("list collection refunds", err)
	}
	if office, ok := f.Desk.(feeOffice); ok && len(page.Items) > 0 {
		ids := make([]value.ID, len(page.Items))
		for j, r := range page.Items {
			ids[j] = r.RequestedBy
		}
		names, err := office.StaffNames(ctx, ids)
		if err != nil {
			return nil, err
		}
		for j, r := range page.Items {
			page.Items[j].RequestedByName = names[r.RequestedBy]
		}
	}
	return page, nil
}
