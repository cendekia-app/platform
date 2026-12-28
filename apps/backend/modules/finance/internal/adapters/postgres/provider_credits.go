package postgres

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

func (r *FeeRepository) Capture(ctx context.Context, n a.ProviderCredit, enabled bool) error {
	return r.providerWrite(ctx, n.Merchant, "receiveCollectionWebhook", func(ctx context.Context, f *feeTx) error {
		terms := domain.CollectionTerms{Quoted: n.Quoted, Channel: n.Channel, Received: n.Amount, PaidAt: n.PaidAt, Permitted: enabled}
		var bill value.ID
		var version int32
		err := f.tx.QueryRow(ctx, `SELECT q.invoice_id,q.bill_version,d.expires_at,
   EXISTS (SELECT 1 FROM gateway_capture c WHERE (c.unit_id,c.instruction_id)=(q.unit_id,q.id))
   FROM collection_instruction d JOIN collection_request q USING(unit_id,id)
   WHERE d.id=$1 AND d.binding_id=$2 AND d.bank_account_id=$3 AND d.amount=$4 AND q.channel=$5 AND d.created_at<=$6`,
			n.Order, n.Merchant.ID, n.Merchant.Bank, n.Quoted, n.Channel, n.PaidAt).Scan(&bill, &version, &terms.Expires, &terms.Claimed)
		if errors.Is(err, pgx.ErrNoRows) {
			return a.InvalidSignature
		}
		if err != nil {
			return feeStorageError("match provider credit", err)
		}
		notice, fresh, err := f.notice(ctx, n)
		if err != nil || !fresh {
			return err
		}
		posted, err := f.book().OpenDayShared(ctx, f.tx)
		if err != nil {
			return err
		}
		i, err := f.onlineBill(ctx, bill, posted)
		switch {
		case errors.Is(err, a.FeeUnauthorised), errors.Is(err, a.FeeCustodyUnavailable), errors.Is(err, a.FeePaymentHeld), errors.Is(err, a.FeeError("child-processing-refused")), errors.Is(err, org.ErrNoFeeAuthority):
			terms.Permitted = false
		case err != nil:
			return err
		}
		terms.Balance = i.Balance
		terms.Changed = i.Version != version
		applied, reason := terms.Apply()
		if applied > 0 {
			// A correction can reserve part of another bill. Keep this entire
			// credit available for return if it would displace held money.
			err = f.fitsHeldMoney(ctx, i.StudentID, applied, nil)
			if errors.Is(err, a.FeeCreditLeavesMoney) {
				terms.Permitted = false
				applied, reason = terms.Apply()
			} else if err != nil {
				return err
			}
		}
		return f.postProviderCredit(ctx, n, notice, posted, i, applied, reason)
	})
}

// A second event can describe the same economic credit. Preserve conflicting
// evidence, and never replace or post the first credit again.
func (f *feeTx) notice(ctx context.Context, n a.ProviderCredit) (value.ID, bool, error) {
	facts, err := json.Marshal([]any{n.Payment, n.Order, n.Amount, n.PaidAt.UTC().Format(time.RFC3339Nano)})
	if err != nil {
		return value.ID{}, false, feeStorageError("encode credit", err)
	}
	digest := sha256.Sum256(facts)
	id := value.NewID()
	var duplicate, disputed bool
	err = f.tx.QueryRow(ctx, `SELECT
 coalesce(bool_or(payment_id=$3 AND NOT disputed),false),
 coalesce(bool_or(fingerprint<>$4 AND NOT disputed),false)
 FROM gateway_notice WHERE binding_id=$1 AND (event_id=$2 OR payment_id=$3)`, n.Merchant.ID, n.Event, n.Payment, digest[:]).Scan(&duplicate, &disputed)
	if err != nil {
		return id, false, feeStorageError("compare gateway notices", err)
	}
	tag, err := f.tx.Exec(ctx, `INSERT INTO gateway_notice(id,binding_id,event_id,payment_id,instruction_id,amount,received_at,fingerprint,disputed,created_at)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) ON CONFLICT (unit_id,binding_id,event_id,fingerprint) DO NOTHING`, id, n.Merchant.ID, n.Event, n.Payment, n.Order, n.Amount, n.PaidAt, digest[:], disputed, f.clock.Now())
	if err != nil {
		return id, false, feeStorageError("record gateway notice", err)
	}
	if tag.RowsAffected() == 0 {
		return id, false, nil
	}
	err = f.Audit.Record(ctx, f.tx, audit.Entry{Action: "finance.gateway_event.receive", TargetType: "finance.gateway_event", TargetID: id})
	return id, !duplicate && !disputed, err
}

func (f *feeTx) postProviderCredit(ctx context.Context, n a.ProviderCredit, notice value.ID, on value.Date, i a.FeeInvoice, applied value.Rupiah, reason string) error {
	b := f.book()
	clearing, err := b.EnsureAccount(ctx, f.tx, ledger.AccountSpec{Kind: ledger.KindFeeClearing, Holder: ledger.HolderUnit})
	if err != nil {
		return err
	}
	suspense, err := b.EnsureAccount(ctx, f.tx, ledger.AccountSpec{Kind: ledger.KindGatewaySuspense, Holder: ledger.HolderUnit})
	if err != nil {
		return err
	}
	id := value.NewID()
	journal, err := b.Post(ctx, f.tx, ledger.Journal{Source: ledger.SourceGatewayCapture, SourceRef: id, On: on, RecordedBy: n.Merchant.ID, Postings: []ledger.Posting{{Account: clearing, Amount: n.Amount}, {Account: suspense, Amount: -n.Amount}}})
	if err != nil {
		return err
	}
	var receipt *value.ID
	if applied > 0 {
		m := collection{account: suspense, channel: "online", received: value.DayOf(n.PaidAt), posted: on, amount: applied}
		p := a.FeePaymentSessionPupil{StudentID: i.StudentID, Amount: applied, Allocations: []a.FeeAllocation{{FeeInvoiceID: i.ID, Amount: applied}}}
		payment, err := f.postPupil(ctx, m, p, map[value.ID]a.FeeInvoice{i.ID: i})
		if err != nil {
			return err
		}
		receipt = &payment.ReceiptID
	}
	_, err = f.tx.Exec(ctx, `INSERT INTO gateway_capture(id,instruction_id,binding_id,payment_id,notice_id,journal_id,receipt_id,gross,applied,reason,created_at)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`, id, n.Order, n.Merchant.ID, n.Payment, notice, journal, receipt, n.Amount, applied, reason, f.clock.Now())
	return feeStorageError("post gateway payment", err)
}

func (f *feeTx) gatewayPayments(ctx context.Context, q a.GatewayQuery) (any, error) {
	before, err := feeCursor(q.Cursor)
	if err != nil {
		return nil, err
	}
	rows, err := f.tx.Query(ctx, `SELECT c.id,r.channel,n.received_at,c.gross,c.applied,c.gross-c.applied,c.reason,c.receipt_id,
 EXISTS (SELECT 1 FROM gateway_notice x WHERE x.binding_id=n.binding_id AND x.disputed AND (x.payment_id=c.payment_id OR x.event_id=n.event_id))
 FROM gateway_capture c JOIN gateway_notice n ON (n.unit_id,n.id)=(c.unit_id,c.notice_id)
 JOIN collection_request r ON (r.unit_id,r.id)=(c.unit_id,c.instruction_id)
 WHERE ($1::uuid IS NULL OR c.id<$1) AND (NOT $2::boolean OR c.gross>c.applied)
 ORDER BY c.id DESC LIMIT $3`, optionalFeeID(before), q.Held, q.Limit+1)
	if err != nil {
		return nil, feeStorageError("list gateway payments", err)
	}
	defer rows.Close()
	page := a.GatewayPage{Items: []a.GatewayPayment{}}
	for rows.Next() {
		var e a.GatewayPayment
		if err := rows.Scan(&e.ID, &e.Channel, &e.ReceivedAt, &e.Amount, &e.Applied, &e.Held, &e.Reason, &e.ReceiptID, &e.Disputed); err != nil {
			return nil, feeStorageError("scan gateway credit", err)
		}
		if f.page(e.ID, q.Limit, &page.NextCursor) {
			break
		}
		page.Items = append(page.Items, e)
	}
	return page, feeStorageError("list gateway credits", rows.Err())
}
