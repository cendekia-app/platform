package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

const paymentSelect = `SELECT id,purpose_id,amount,paid_from_account_id,recipient,reference,status,posting_date,decision_reason,requested_by,requested_at,decided_by,decided_at,version FROM purpose_payment `

func scanPayment(row pgx.Row) (domain.PurposePayment, error) {
	var p domain.PurposePayment
	err := row.Scan(&p.ID, &p.PurposeID, &p.Amount, &p.PaidFromAccountID, &p.Recipient, &p.Reference, &p.Status, &p.PostingDate, &p.DecisionReason, &p.RequestedBy, &p.RequestedAt, &p.DecidedBy, &p.DecidedAt, &p.Version)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, domain.ErrCashMissing
	}
	if err != nil {
		return p, fmt.Errorf("read purpose_payments: %w", err)
	}
	return p, nil
}

func (s Debits) Payments(ctx context.Context, status, purpose string, limit int32, cursor string) (domain.PurposePaymentPage, error) {
	page := domain.PurposePaymentPage{Items: []domain.PurposePayment{}}
	if err := s.guard(ctx, false); err != nil {
		return page, err
	}
	after, err := cursorID(cursor)
	if err != nil {
		return page, err
	}
	err = s.Repo.read(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, paymentSelect+`WHERE ($1='' OR status=$1) AND ($2='' OR purpose_id=nullif($2,'')::uuid)
 AND ($3::uuid IS NULL OR (requested_at,id)<(SELECT requested_at,id FROM purpose_payment WHERE id=$3)) ORDER BY requested_at DESC,id DESC LIMIT $4`, status, purpose, after, limit+1)
		if err != nil {
			return fmt.Errorf("list purpose payments: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			if len(page.Items) == int(limit) {
				page.NextCursor = new(page.Items[limit-1].ID.String())
				break
			}
			p, err := scanPayment(rows)
			if err != nil {
				return err
			}
			page.Items = append(page.Items, p)
		}
		return rows.Err()
	})
	return page, err
}

func (s Debits) Payment(ctx context.Context, a domain.CashActor, c domain.PaymentCommand) (domain.PurposePayment, bool, error) {
	return cashWrite(ctx, s.CashStore, a, c.Key, c, true, func(x *cashTx) (domain.PurposePayment, error) {
		if c.Action == "create" {
			return x.newPayment(ctx, c.Body)
		}
		p, err := scanPayment(x.QueryRow(ctx, paymentSelect+"WHERE id=$1 FOR UPDATE", c.ID))
		if err != nil {
			return p, err
		}
		if p.Version != c.Version {
			return p, domain.ErrStaleVersion
		}
		if p.Status != "pending_approval" {
			return p, domain.Refusal("request-not-pending")
		}
		if p.RequestedBy == a.Staff {
			return p, domain.Refusal("same-person-refused")
		}
		p.DecidedBy = &a.Staff
		p.DecidedAt = new(s.Repo.clock.Now())
		p.Version++
		var journal *value.ID
		switch c.Action {
		case "approve":
			payable, err := x.payable(ctx, p.PurposeID)
			if err != nil {
				return p, err
			}
			id, err := x.postOutflow(ctx, "purpose_payment", p.ID, payable, p.PaidFromAccountID, p.Amount)
			if err != nil {
				return p, err
			}
			journal = &id
			p.Status = "paid"
			p.PostingDate = &x.day
			e := domain.PurposePaymentPaidV1{SchemaVersion: 1, UnitID: x.unit, RequestedBy: p.RequestedBy, PaymentID: p.ID, PurposeID: p.PurposeID, Amount: p.Amount, PaidFromAccountID: p.PaidFromAccountID, PostingDate: x.day, ApprovedBy: a.Staff}
			if err = s.Repo.publish(ctx, x, domain.PurposePaymentPaid, e); err != nil {
				return p, err
			}
		case "reject":
			p.Status = "rejected"
			p.DecisionReason = &c.Reason
		default:
			return p, domain.ErrCashInvalid
		}
		_, err = x.Exec(ctx, `UPDATE purpose_payment SET status=$2,decided_by=$3,decided_at=$4,posting_date=$5,journal_id=$6,decision_reason=$7,version=$8 WHERE id=$1`, p.ID, p.Status, a.Staff, p.DecidedAt, p.PostingDate, journal, p.DecisionReason, p.Version)
		if err != nil {
			return p, fmt.Errorf("finish payment: %w", err)
		}
		return p, x.record(ctx, "purpose_payment", c.Action, p.ID, "pending_approval", p.Status)
	})
}

func (x *cashTx) payable(ctx context.Context, id value.ID) (value.ID, error) {
	var account *value.ID
	err := x.QueryRow(ctx, "SELECT payable_account_id FROM deduction_purpose WHERE id=$1 FOR SHARE", id).Scan(&account)
	if errors.Is(err, pgx.ErrNoRows) {
		return value.ID{}, domain.ErrCashMissing
	}
	if err != nil {
		return value.ID{}, fmt.Errorf("find payable: %w", err)
	}
	if account == nil {
		return value.ID{}, domain.Refusal("purpose-state-invalid")
	}
	return *account, nil
}

func (x *cashTx) newPayment(ctx context.Context, c domain.CreatePurposePaymentRequest) (domain.PurposePayment, error) {
	p := domain.PurposePayment{ID: value.NewID(), PurposeID: c.PurposeID, Amount: c.Amount, PaidFromAccountID: c.PaidFromAccountID, Recipient: c.Recipient, Reference: c.Reference, Status: "pending_approval", RequestedBy: x.actor.Staff, RequestedAt: x.store.Repo.clock.Now(), Version: 1}
	if _, err := x.payable(ctx, p.PurposeID); err != nil {
		return p, err
	}
	account, err := x.book.Account(ctx, x.Tx, p.PaidFromAccountID)
	if errors.Is(err, ledger.ErrAccountNotFound) {
		return p, domain.ErrCashMissing
	}
	if err != nil {
		return p, err
	}
	if account.Status != ledger.AccountOpen || account.Holder != ledger.HolderSafe && account.Holder != ledger.HolderBankAccount {
		return p, domain.Refusal("transfer-pair-not-allowed")
	}
	_, err = x.Exec(ctx, `INSERT INTO purpose_payment(id,purpose_id,amount,paid_from_account_id,recipient,reference,status,requested_by,requested_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`, p.ID, p.PurposeID, p.Amount, p.PaidFromAccountID, p.Recipient, p.Reference, p.Status, p.RequestedBy, p.RequestedAt)
	if err != nil {
		return p, fmt.Errorf("record payment: %w", err)
	}
	return p, x.record(ctx, "purpose_payment", "create", p.ID, "", p.Status)
}
