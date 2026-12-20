package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/setting"
)

func (s Debits) policy(ctx context.Context, on value.Date, key string, out any) error {
	if s.Setting == nil {
		return domain.ErrUnavailable
	}
	err := s.Setting.Policy(ctx, "finance."+key, on, out)
	if errors.Is(err, setting.ErrNotImplemented) {
		return nil
	}
	return err
}

func (s Debits) limit(ctx context.Context, on value.Date, kind string, amount value.Rupiah) error {
	cap := setting.AmountLimit{NoLimit: true}
	if err := s.policy(ctx, on, kind+"_max_amount", &cap); err != nil {
		return err
	}
	if !cap.NoLimit && amount > cap.Amount {
		return domain.Refusal("amount-above-" + kind + "-limit")
	}
	return nil
}

func (s Debits) Deductions(ctx context.Context, a domain.CashActor, key string, c domain.CreateDeductionsRequest) (domain.DeductionBatch, bool, error) {
	return cashWrite(ctx, s.CashStore, a, key, c, true, func(x *cashTx) (domain.DeductionBatch, error) {
		b := domain.DeductionBatch{ID: value.NewID(), PurposeID: c.PurposeID, ClassGroupID: c.ClassGroupID, Amount: c.Amount, Skipped: []domain.SkippedStudent{}}
		p, err := scanPurpose(x.QueryRow(ctx, purposeSelect+"WHERE p.id=$1 FOR SHARE OF p", c.PurposeID), a)
		if err != nil {
			return b, err
		}
		days, err := s.deductionDays(ctx, x.day, p, c.Amount)
		if err != nil {
			return b, err
		}
		ids := c.AccountIDs
		if c.ClassGroupID != nil {
			if s.Roster == nil {
				return b, domain.ErrUnavailable
			}
			ids, err = s.Roster.StudentsIn(ctx, *c.ClassGroupID, x.day)
			if err != nil {
				return b, err
			}
		}
		if len(ids) > 60 {
			return b, domain.ErrCashInvalid
		}
		now := s.Repo.clock.Now()
		_, err = x.Exec(ctx, `INSERT INTO debit_batch(id,purpose_id,amount,class_group_id,note,created_by,created_at) VALUES($1,$2,$3,$4,$5,$6,$7)`, b.ID, c.PurposeID, c.Amount, c.ClassGroupID, c.Note, a.Staff, now)
		if err != nil {
			return b, fmt.Errorf("create debit batch: %w", err)
		}
		e := domain.DeductionRequestedV1{SchemaVersion: 1, UnitID: x.unit, RequestedBy: a.Staff, BatchID: b.ID, PurposeID: p.ID, Amount: c.Amount}
		for _, id := range ids {
			d := domain.DebitRequest{Kind: "deduction", PurposeID: &p.ID, PurposeName: &p.Name, BatchID: &b.ID, Amount: c.Amount, RequestedAt: now, ExpiresAt: now.AddDate(0, 0, int(days))}
			skip, err := x.debitAccount(ctx, &d, id, c.ClassGroupID != nil)
			if err != nil {
				return b, err
			}
			if skip != "" {
				b.Skipped = append(b.Skipped, domain.SkippedStudent{StudentID: id, Reason: skip})
				continue
			}
			if err = x.insertDebit(ctx, &d); err != nil {
				return b, err
			}
			b.Deductions = append(b.Deductions, d.Deduction())
			b.Count++
			b.Total += d.Amount
			e.DeductionIDs = append(e.DeductionIDs, d.ID)
			e.StudentIDs = append(e.StudentIDs, d.StudentID)
		}
		if b.Count == 0 {
			return b, domain.Refusal("no-chargeable-students")
		}
		e.Count = b.Count
		return b, s.Repo.publish(ctx, x, domain.DeductionRequested, e)
	})
}

func (x *cashTx) debitAccount(ctx context.Context, d *domain.DebitRequest, id value.ID, class bool) (string, error) {
	var status string
	err := x.QueryRow(ctx, `SELECT id,student_id,status FROM savings_account WHERE CASE WHEN $2 THEN student_id=$1 ELSE id=$1 END FOR SHARE`, id, class).Scan(&d.AccountID, &d.StudentID, &status)
	if errors.Is(err, pgx.ErrNoRows) {
		if class {
			return "no_account", nil
		}
		return "", domain.ErrCashMissing
	}
	if err != nil {
		return "", fmt.Errorf("find debit account: %w", err)
	}
	if status != "active" {
		if class {
			return "account_" + status, nil
		}
		return "", domain.Refusal("account-not-active")
	}
	return "", nil
}

func (x *cashTx) insertDebit(ctx context.Context, d *domain.DebitRequest) error {
	d.ID = value.NewID()
	d.RequestedBy = x.actor.Staff
	d.Status = "pending_approval"
	d.Version = 1
	_, err := x.Exec(ctx, `INSERT INTO debit_request(id,kind,batch_id,account_id,student_id,purpose_id,paid_from_account_id,amount,status,requested_by,requested_at,expires_at,note)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)`, d.ID, d.Kind, d.BatchID, d.AccountID, d.StudentID, d.PurposeID, d.PaidFromAccountID, d.Amount, d.Status, d.RequestedBy, d.RequestedAt, d.ExpiresAt, d.Note)
	if err != nil {
		return fmt.Errorf("create debit: %w", err)
	}
	return x.record(ctx, d.Kind, "create", d.ID, "", d.Status)
}

func (s Debits) deductionDays(ctx context.Context, day value.Date, p domain.DeductionPurpose, amount value.Rupiah) (int32, error) {
	if p.Status != "active" {
		return 0, domain.Refusal("purpose-inactive")
	}
	if p.MaxAmount != nil && amount > *p.MaxAmount {
		return 0, domain.Refusal("amount-above-purpose-limit")
	}
	if err := s.limit(ctx, day, "deduction", amount); err != nil {
		return 0, err
	}
	days := int32(14)
	if err := s.policy(ctx, day, "deduction_expiry_days", &days); err != nil {
		return 0, err
	}
	if days < 1 || days > 60 {
		return 0, domain.ErrCashInvalid
	}
	return days, nil
}
