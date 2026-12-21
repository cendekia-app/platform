package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

const paymentFields = `SELECT id,purpose_id,amount,paid_from_account_id,recipient,reference,status,posting_date,decision_reason,requested_by,requested_at,decided_by,decided_at,version FROM purpose_payment`

func readPayment(row pgx.Row) (application.PurposePayment, error) {
	var p application.PurposePayment
	err := row.Scan(&p.ID, &p.PurposeID, &p.Amount, &p.PaidFromAccountID, &p.Recipient, &p.Reference, &p.Status, &p.PostingDate, &p.DecisionReason, &p.RequestedBy, &p.RequestedAt, &p.DecidedBy, &p.DecidedAt, &p.Version)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, domain.ErrCashMissing
	}
	return p, requestFailure("payment", err)
}
func (s CashStore) Payments(ctx context.Context, q application.RequestQuery) ([]application.PurposePayment, error) {
	if err := s.guard(ctx, false); err != nil {
		return nil, err
	}
	if err := s.enabled(ctx, "finance.deduction"); err != nil {
		return nil, err
	}
	var rows []application.PurposePayment
	err := s.Repo.read(ctx, func(tx pgx.Tx) error {
		r, err := tx.Query(ctx, paymentFields+` WHERE (coalesce(cardinality($1::text[]),0)=0 OR status=ANY($1))
 AND ($2='' OR purpose_id=nullif($2,'')::uuid) AND ($3='' OR id<nullif($3,'')::uuid)
 ORDER BY id DESC LIMIT $4`, q.Status, q.Purpose, q.Cursor, q.Limit+1)
		if err != nil {
			return requestFailure("payments", err)
		}
		rows, err = pgx.CollectRows(r, func(row pgx.CollectableRow) (application.PurposePayment, error) { return readPayment(row) })
		return requestFailure("payments", err)
	})
	return rows, err
}

func (s CashStore) Payment(ctx context.Context, a domain.CashActor, c application.PaymentCommand) (application.PurposePayment, bool, error) {
	if err := s.enabled(ctx, "finance.deduction"); err != nil {
		return application.PurposePayment{}, false, err
	}
	return cashWrite(ctx, s, a, c.Key, c, true, func(x *cashTx) (application.PurposePayment, error) {
		var p application.PurposePayment
		if c.Action == "create" {
			return x.createPayment(ctx, c)

		}
		if !a.Principal {
			return p, domain.ErrForbidden
		}
		p, err := readPayment(x.QueryRow(ctx, paymentFields+" WHERE id=$1 FOR UPDATE", c.ID))
		if err != nil {
			return p, err
		}
		if p.RequestedBy == a.Staff {
			return p, application.ErrMaker
		}
		if p.Status != "pending_approval" {
			return p, application.ErrRequestClosed
		}
		if p.Version != c.Version {
			return p, domain.ErrStaleVersion
		}
		var journal *value.ID
		switch c.Action {
		case "approve":
			payable, e := x.paymentAccounts(ctx, p.PurposeID, p.PaidFromAccountID)
			if e != nil {
				return p, e
			}
			id, e := x.spend(ctx, "finance.payout", p.ID, payable, p.PaidFromAccountID, p.Amount)
			if e != nil {
				return p, e
			}
			journal = &id
			p.Status = "paid"
			p.PostingDate = &x.day
			err = s.Repo.publish(ctx, x.Tx, domain.PurposePaymentPaid, domain.PurposePaymentPaidV1{SchemaVersion: 1, UnitID: x.unit, RequestedBy: p.RequestedBy, PaymentID: p.ID, PurposeID: p.PurposeID, Amount: p.Amount, PaidFromAccountID: p.PaidFromAccountID, PostingDate: x.day, ApprovedBy: a.Staff})
			if err != nil {
				return p, err
			}
		case "reject":
			if c.Reason == "" {
				return p, domain.ErrInvalidStatus
			}
			p.Status = "rejected"
			p.DecisionReason = &c.Reason
		default:
			return p, domain.ErrInvalidStatus
		}
		now := s.Repo.clock.Now()
		p.DecidedBy = &a.Staff
		p.DecidedAt = &now
		p.Version++
		_, err = x.Exec(ctx, "UPDATE purpose_payment SET status=$2,decided_by=$3,decided_at=$4,decision_reason=$5,posting_date=$6,journal_id=$7,version=version+1 WHERE id=$1", p.ID, p.Status, a.Staff, now, p.DecisionReason, p.PostingDate, journal)
		if err != nil {
			return p, requestFailure("decide payment", err)
		}
		return p, x.record(ctx, "purpose_payment", c.Action, p.ID, "pending_approval", p.Status, p.Version)
	})
}

func (x *cashTx) paymentAccounts(ctx context.Context, purpose, source value.ID) (value.ID, error) {
	var payable value.ID
	err := x.QueryRow(ctx, "SELECT payable_account_id FROM deduction_purpose WHERE id=$1 AND status IN ('active','deactivated') AND payable_account_id IS NOT NULL FOR SHARE", purpose).Scan(&payable)
	if errors.Is(err, pgx.ErrNoRows) {
		return payable, application.ErrPurposeState
	}
	if err != nil {
		return payable, requestFailure("purpose payable", err)
	}
	var valid bool
	err = x.QueryRow(ctx, `SELECT EXISTS(SELECT FROM ledger_account WHERE id=$1 AND status='open' AND (kind='bank' OR (kind='custody_cash' AND holder_kind='safe')))`, source).Scan(&valid)
	if err == nil && !valid {
		return payable, domain.ErrTransferPair
	}
	return payable, requestFailure("payment source", err)
}

func (x *cashTx) createPayment(ctx context.Context, c application.PaymentCommand) (application.PurposePayment, error) {
	var p application.PurposePayment
	a := x.actor
	if !a.Treasurer {
		return p, domain.ErrForbidden
	}
	_, err := x.paymentAccounts(ctx, c.PurposeID, c.PaidFromAccountID)
	if err != nil {
		return p, err
	}
	p = application.PurposePayment{ID: value.NewID(), PurposeID: c.PurposeID, Amount: c.Amount, PaidFromAccountID: c.PaidFromAccountID, Recipient: c.Recipient, Reference: c.Reference, Status: "pending_approval", RequestedBy: a.Staff, RequestedAt: x.store.Repo.clock.Now(), Version: 1}
	_, err = x.Exec(ctx, `INSERT INTO purpose_payment(id,purpose_id,amount,paid_from_account_id,recipient,reference,status,requested_by,requested_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)`, p.ID, p.PurposeID, p.Amount, p.PaidFromAccountID, p.Recipient, p.Reference, p.Status, p.RequestedBy, p.RequestedAt)
	if err != nil {
		return p, requestFailure("create payment", err)
	}
	return p, x.record(ctx, "purpose_payment", "create", p.ID, "", p.Status, 1)
}
