package postgres

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

// retryReport runs only after the permanent command key has been checked.
func (f *feeTx) retryReport(ctx context.Context, in a.GatewayReportRequest) (any, error) {
	day, err := value.ParseDate(in.Day)
	if err != nil || day.After(f.today) {
		return nil, a.FeeInvalid
	}
	r := f.c.Report
	if r == nil || r.Day != day || r.Currency != "IDR" || f.Desk == nil {
		return nil, a.GatewayUnavailable
	}
	f.c.Target = r.Binding
	result, err := f.applyReport(ctx, *r)
	if err != nil {
		return nil, err
	}
	if _, err = recordGatewayCheck(ctx, f.tx, f.clock, day, &r.Binding); err != nil {
		return nil, err
	}
	return result, nil
}

func (f *feeTx) applyReport(ctx context.Context, r a.ProviderReport) (a.GatewayReportResult, error) {
	result := a.GatewayReportResult{Day: r.Day.String()}
	if id, bad := f.contradiction(ctx, r); bad {
		result.Exceptions = 1
		return result, f.exception(ctx, r.Binding, r.Day, id, "conflict", r)
	}
	for _, refund := range r.Refunds {
		issue, err := f.confirmProviderRefund(ctx, r, refund)
		if err != nil {
			return result, err
		}
		if issue != "" {
			if err = f.exception(ctx, r.Binding, r.Day, refund.Refund, issue, refund); err != nil {
				return result, err
			}
			result.Exceptions++
		} else {
			result.Refunds++
		}
	}
	for _, b := range r.Batches {
		issue, err := f.recordBatch(ctx, r, b)
		if err != nil {
			return result, err
		}
		if issue != "" {
			if err = f.exception(ctx, r.Binding, r.Day, b.ID, issue, b.Remittance); err != nil {
				return result, err
			}
			result.Exceptions++
		} else {
			result.Settlements++
		}
	}
	return result, nil
}

func (f *feeTx) exception(ctx context.Context, binding value.ID, day value.Date, id value.ID, issue string, evidence any) error {
	raw, err := json.Marshal(evidence)
	if err != nil {
		return feeStorageError("encode provider discrepancy", err)
	}
	digest := sha256.Sum256(raw)
	_, err = f.tx.Exec(ctx, `INSERT INTO gateway_exception(id,binding_id,provider_id,reported_on,issue,fingerprint,created_at)
 VALUES($1,$2,$3,$4,$5,$6,$7) ON CONFLICT (unit_id,binding_id,provider_id,reported_on,issue,fingerprint) DO NOTHING`,
		value.NewID(), binding, id, day, issue, digest[:], f.clock.Now())
	return feeStorageError("retain provider discrepancy", err)
}

// The merchant bank reference is reduced to exactly the digest used on import.
// Payment and refund IDs stay in the evidence so the amounts can be reproduced.
func (f *feeTx) recordBatch(ctx context.Context, r a.ProviderReport, b a.ProviderBatch) (string, error) {
	totals, issue := b.Totals()
	if issue != "" {
		return issue, nil
	}
	digest, err := f.Desk.BankDigest(ctx, f.tx, r.Bank, b.Reference)
	if err != nil {
		return "", feeStorageError("read bank reference", err)
	}
	if len(digest) != 32 {
		return "bank", nil
	}
	var same bool
	err = f.tx.QueryRow(ctx, `SELECT binding_id=$1 AND batch_id=$2 AND bank_account_id=$3 AND credit_digest=$4 AND reported_on=$5 AND details=$6::jsonb
 FROM gateway_batch WHERE (binding_id=$1 AND batch_id=$2) OR (bank_account_id=$3 AND credit_digest=$4)`, r.Binding, b.ID, r.Bank, digest, r.Day, b.Remittance).Scan(&same)
	if err == nil {
		if !same {
			return "conflict", nil
		}
		return f.matchBatch(ctx, r.Bank, digest)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", feeStorageError("compare gateway batch", err)
	}
	items, issue, err := f.batchItems(ctx, r, b.Remittance)
	if err != nil || issue != "" {
		return issue, err
	}
	id := value.NewID()
	_, err = f.tx.Exec(ctx, `INSERT INTO gateway_batch(id,binding_id,batch_id,bank_account_id,credit_digest,reported_on,gross,cost,withheld,net,details,created_at)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`, id, r.Binding, b.ID, r.Bank, digest, r.Day, totals.Gross, totals.Cost, totals.Withheld, b.Net, b.Remittance, f.clock.Now())
	if err != nil {
		return "", feeStorageError("save gateway report", err)
	}
	if err = items.reserve(ctx, f.tx, id); err != nil {
		return "", err
	}
	return f.matchBatch(ctx, r.Bank, digest)
}

type batchItems struct{ payments, refunds []value.ID }

// The accepted batch reserves each item even while its statement is missing.
func (items batchItems) reserve(ctx context.Context, tx pgx.Tx, id value.ID) error {
	var q pgx.Batch
	for _, p := range items.payments {
		q.Queue("INSERT INTO gateway_batch_item(id,batch_id,capture_id) VALUES($1,$2,$3)", value.NewID(), id, p)
	}
	for _, r := range items.refunds {
		q.Queue("INSERT INTO gateway_batch_item(id,batch_id,request_id) VALUES($1,$2,$3)", value.NewID(), id, r)
	}
	return feeStorageError("reserve reported payments", tx.SendBatch(ctx, &q).Close())
}

func (f *feeTx) batchItems(ctx context.Context, r a.ProviderReport, b domain.Remittance) (batchItems, string, error) {
	var items batchItems
	payments := make(map[value.ID]domain.RemittedPayment, len(b.Payments))
	ids := make([]value.ID, 0, len(b.Payments))
	for _, p := range b.Payments {
		payments[p.Payment] = p
		ids = append(ids, p.Payment)
	}
	rows, err := f.tx.Query(ctx, `SELECT c.id,c.payment_id,c.gross,q.channel,n.received_at FROM gateway_capture c
 JOIN collection_request q ON (q.unit_id,q.id)=(c.unit_id,c.instruction_id)
 JOIN collection_instruction i ON (i.unit_id,i.id)=(q.unit_id,q.id)
 JOIN gateway_notice n ON (n.unit_id,n.id)=(c.unit_id,c.notice_id)
 WHERE c.binding_id=$1 AND i.bank_account_id=$2 AND c.payment_id=ANY($3::uuid[])
 AND NOT EXISTS(SELECT FROM gateway_batch_item x WHERE x.unit_id=c.unit_id AND x.capture_id=c.id)
 AND NOT EXISTS(SELECT FROM gateway_notice x WHERE x.unit_id=c.unit_id AND x.binding_id=c.binding_id AND x.disputed AND (x.payment_id=c.payment_id OR x.event_id=n.event_id))`, r.Binding, r.Bank, ids)
	if err != nil {
		return items, "", feeStorageError("find reported payments", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id, payment value.ID
		var gross value.Rupiah
		var channel string
		var paid time.Time
		if err := rows.Scan(&id, &payment, &gross, &channel, &paid); err != nil {
			return items, "", feeStorageError("read reported payment", err)
		}
		p := payments[payment]
		if p.Gross != gross || value.DayOf(paid).After(r.Day) {
			return items, "payment", nil
		}
		if !p.AcceptCost(channel, value.DayOf(paid)) {
			return items, "fee", nil
		}
		items.payments = append(items.payments, id)
	}
	if err := rows.Err(); err != nil {
		return items, "", feeStorageError("check reported payments", err)
	}
	if len(items.payments) != len(ids) {
		return items, "payment", nil
	}
	return f.batchRefunds(ctx, r, b.Refunds, items)
}

func (f *feeTx) batchRefunds(ctx context.Context, r a.ProviderReport, returns []domain.WithheldRefund, items batchItems) (batchItems, string, error) {
	for _, w := range returns {
		var id value.ID
		err := f.tx.QueryRow(ctx, `SELECT g.id FROM gateway_refund g JOIN collection_refund q USING(unit_id,id)
 WHERE g.binding_id=$1 AND g.refund_id=$2 AND q.amount=$3 AND g.confirmed_on<=$4 AND g.completed
 AND NOT EXISTS(SELECT FROM gateway_batch_item x WHERE x.unit_id=g.unit_id AND x.request_id=g.id)`, r.Binding, w.Refund, w.Amount, r.Day).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return items, "refund", nil
		}
		if err != nil {
			return items, "", feeStorageError("verify withheld refund", err)
		}
		items.refunds = append(items.refunds, id)
	}
	return items, "", nil
}

// Check the whole report before posting a single line. A later row can
// invalidate the first refund, bank reference or payment in this same file.
func (f *feeTx) contradiction(ctx context.Context, r a.ProviderReport) (value.ID, bool) {
	requests, confirmed := map[value.ID]bool{}, map[value.ID]bool{}
	for _, x := range r.Refunds {
		if requests[x.Request] || confirmed[x.Refund] {
			return x.Refund, true
		}
		requests[x.Request], confirmed[x.Refund] = true, true
	}
	batches, credits := map[value.ID]bool{}, map[string]bool{}
	payments, returns := map[value.ID]bool{}, map[value.ID]bool{}
	for _, b := range r.Batches {
		digest, err := f.Desk.BankDigest(ctx, f.tx, r.Bank, b.Reference)
		if err != nil || batches[b.ID] || credits[string(digest)] {
			return b.ID, true
		}
		batches[b.ID], credits[string(digest)] = true, true
		for _, p := range b.Payments {
			if payments[p.Payment] {
				return b.ID, true
			}
			payments[p.Payment] = true
		}
		for _, w := range b.Refunds {
			if returns[w.Refund] {
				return b.ID, true
			}
			returns[w.Refund] = true
		}
	}
	return value.ID{}, false
}
