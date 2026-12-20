package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

const debitSelect = `SELECT d.id,d.kind,d.batch_id,d.account_id,d.student_id,d.purpose_id,p.name,d.paid_from_account_id,d.amount,d.status,d.requested_by,d.requested_at,d.expires_at,d.posting_date,d.cancel_reason,d.version,d.note,a.guardian_id,coalesce(a.channel,''),a.desk_staff_id,a.decision,coalesce(a.decided_at,d.requested_at) FROM debit_request d
 LEFT JOIN deduction_purpose p ON p.unit_id=d.unit_id AND p.id=d.purpose_id
 LEFT JOIN debit_approval a ON a.unit_id=d.unit_id AND a.request_id=d.id `

func scanDebit(row pgx.Row) (domain.DebitRequest, error) {
	var d domain.DebitRequest
	var a domain.Approval
	var guardian *value.ID
	err := row.Scan(&d.ID, &d.Kind, &d.BatchID, &d.AccountID, &d.StudentID, &d.PurposeID, &d.PurposeName, &d.PaidFromAccountID, &d.Amount, &d.Status, &d.RequestedBy, &d.RequestedAt, &d.ExpiresAt, &d.PostingDate, &d.CancelReason, &d.Version, &d.Note, &guardian, &a.Channel, &a.DeskStaffID, &a.Decision, &a.DecidedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return d, domain.ErrCashMissing
	}
	if guardian != nil {
		a.GuardianID = *guardian
		d.Approval = &a
	}
	if err != nil {
		return d, fmt.Errorf("read debit_requests: %w", err)
	}
	return d, nil
}

func (x *cashTx) pending(ctx context.Context, id value.ID, kind string, v int32) (domain.DebitRequest, error) {
	d, err := scanDebit(x.QueryRow(ctx, debitSelect+" WHERE d.id=$1 AND d.kind=$2 FOR UPDATE OF d", id, kind))
	if err != nil {
		return d, err
	}
	return d, d.Pending(v, x.store.Repo.clock.Now())
}

func (s Debits) Requests(ctx context.Context, q domain.DebitFilter) ([]domain.DebitRequest, error) {
	if err := s.guard(ctx, false); err != nil {
		return nil, err
	}
	after, err := cursorID(q.Cursor)
	if err != nil {
		return nil, err
	}
	var items []domain.DebitRequest
	err = s.Repo.read(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, debitSelect+`LEFT JOIN debit_batch b ON b.unit_id=d.unit_id AND b.id=d.batch_id
 WHERE d.kind=$1 AND ($2::uuid IS NULL OR d.id=$2) AND (coalesce(cardinality($3::text[]),0)=0 OR d.status=ANY($3))
 AND ($4='' OR d.account_id=nullif($4,'')::uuid) AND ($5='' OR d.batch_id=nullif($5,'')::uuid)
 AND ($6='' OR d.purpose_id=nullif($6,'')::uuid) AND ($7='' OR b.class_group_id=nullif($7,'')::uuid)
 AND ($8::uuid[] IS NULL OR d.student_id=ANY($8)) AND ($9::uuid IS NULL OR (d.requested_at,d.id)<(SELECT requested_at,id FROM debit_request WHERE id=$9))
 ORDER BY d.requested_at DESC,d.id DESC LIMIT $10`, q.Kind, cashID(q.ID), q.Status, q.Account, q.Batch, q.Purpose, q.Class, q.Students, after, q.Limit+1)
		if err != nil {
			return fmt.Errorf("list debits: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			d, err := scanDebit(rows)
			if err != nil {
				return err
			}
			items = append(items, d)
		}
		return rows.Err()
	})
	if err == nil && q.ID != (value.ID{}) && len(items) == 0 {
		return nil, domain.ErrCashMissing
	}
	return items, err
}

func (s Debits) Cancel(ctx context.Context, a domain.CashActor, c domain.CancelDebit) (domain.DebitRequest, bool, error) {
	return cashWrite(ctx, s.CashStore, a, "", c, true, func(x *cashTx) (domain.DebitRequest, error) {
		d, err := x.pending(ctx, c.ID, c.Kind, c.Version)
		if err != nil {
			return d, err
		}
		if a.Staff != d.RequestedBy && !a.Treasurer {
			return d, domain.ErrForbidden
		}
		d.CancelReason = &c.Reason
		err = x.finishDebit(ctx, &d, "cancelled", nil)
		return d, err
	})
}

func (x *cashTx) finishDebit(ctx context.Context, d *domain.DebitRequest, state string, journal *value.ID) error {
	_, err := x.Exec(ctx, `UPDATE debit_request SET status=$2,version=version+1,decided_at=$3,cancel_reason=$4,journal_id=$5,posting_date=$6 WHERE id=$1`, d.ID, state, x.store.Repo.clock.Now(), d.CancelReason, journal, d.PostingDate)
	if err != nil {
		return fmt.Errorf("finish debit: %w", err)
	}
	if err = x.record(ctx, d.Kind, state, d.ID, d.Status, state); err != nil {
		return err
	}
	d.Status = state
	d.Version++
	topic := map[string]string{"deduction.approved": domain.DeductionApproved, "deduction.declined": domain.DeductionDeclined, "deduction.expired": domain.DeductionExpired, "withdrawal.approved": domain.WithdrawalPaid}[d.Kind+"."+state]
	if topic == "" {
		return nil
	}
	e := domain.DebitDecidedV1{SchemaVersion: 1, UnitID: x.unit, RequestedBy: d.RequestedBy, RequestID: d.ID, Kind: d.Kind, AccountID: d.AccountID, StudentID: d.StudentID, PurposeID: d.PurposeID, Amount: d.Amount, Status: state, PostingDate: d.PostingDate}
	if d.Approval != nil {
		e.GuardianID = &d.Approval.GuardianID
		e.Channel = &d.Approval.Channel
	}
	return x.store.Repo.publish(ctx, x, topic, e)
}

func (s Debits) Expire(ctx context.Context) error {
	scope, ok := tenancy.From(ctx)
	if !ok || !scope.Write || s.Audit == nil {
		return domain.ErrForbidden
	}
	for {
		n := 0
		err := s.Repo.write(ctx, func(tx pgx.Tx) error {
			x := &cashTx{Tx: tx, store: s.CashStore, unit: scope.Unit}
			rows, err := tx.Query(ctx, debitSelect+`WHERE d.status='pending_approval' AND d.expires_at<=$1 ORDER BY d.expires_at,d.id LIMIT 500 FOR UPDATE OF d SKIP LOCKED`, s.Repo.clock.Now())
			if err != nil {
				return fmt.Errorf("select expired requests: %w", err)
			}
			items, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (domain.DebitRequest, error) { return scanDebit(r) })
			if err != nil {
				return fmt.Errorf("scan expired requests: %w", err)
			}
			n = len(items)
			for i := range items {
				if err = x.finishDebit(ctx, &items[i], "expired", nil); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil || n < 500 {
			return err
		}
	}
}
