package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/setting"
)

func (x *cashTx) deductionTerms(ctx context.Context, c application.BatchCommand) (string, int32, error) {
	var name, status string
	var capAmount *value.Rupiah
	err := x.QueryRow(ctx, `SELECT name,status,max_amount FROM deduction_purpose WHERE id=$1 FOR SHARE`, c.PurposeID).Scan(&name, &status, &capAmount)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && status != "active" {
		return "", 0, application.ErrInactivePurpose
	}
	if err != nil {
		return "", 0, requestFailure("deductions", err)
	}
	limit := setting.AmountLimit{NoLimit: true}
	days := int32(14)
	if x.store.Settings != nil {
		for key, dst := range map[string]any{"finance.deduction_max_amount": &limit, "finance.deduction_expiry_days": &days} {
			if err = x.store.Settings.Policy(ctx, key, x.day, dst); err != nil && !errors.Is(err, setting.ErrNotImplemented) {
				return "", 0, err
			}
		}
	}
	if c.Amount < 1 || c.Amount > 100000000 || capAmount != nil && c.Amount > *capAmount {
		return "", 0, application.ErrPurposeLimit
	}
	if !limit.NoLimit && c.Amount > limit.Amount {
		return "", 0, application.ErrUnitLimit
	}
	return name, days, nil
}

type candidate struct {
	Account, Student value.ID
	Class            *value.ID
	Status           string
}

func (x *cashTx) candidateIDs(ctx context.Context, c application.BatchCommand) ([]value.ID, error) {
	byClass := c.ClassGroupID != nil
	ids := c.AccountIDs
	if byClass == (len(ids) > 0) {
		return nil, application.ErrNoAccounts
	}
	if byClass {
		if x.store.Roster == nil {
			return nil, domain.ErrUnavailable
		}
		var err error
		ids, err = x.store.Roster.StudentsIn(ctx, *c.ClassGroupID, x.day)
		if err != nil {
			return nil, err
		}
	}
	if len(ids) == 0 || len(ids) > 60 {
		return nil, application.ErrNoAccounts
	}
	return ids, nil
}

func (x *cashTx) candidates(ctx context.Context, c application.BatchCommand) ([]candidate, error) {
	byClass := c.ClassGroupID != nil
	ids, err := x.candidateIDs(ctx, c)
	if err != nil {
		return nil, err
	}
	rows, err := x.Query(ctx, `SELECT id,student_id,status FROM savings_account WHERE
(CASE WHEN $2 THEN student_id ELSE id END)=ANY($1::uuid[]) ORDER BY id FOR SHARE`, ids, byClass)
	if err != nil {
		return nil, requestFailure("deductions", err)
	}
	accounts, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (candidate, error) {
		var a candidate
		err := row.Scan(&a.Account, &a.Student, &a.Status)
		return a, requestFailure("deductions", err)
	})
	if err != nil {
		return nil, requestFailure("deductions", err)
	}
	found := make(map[value.ID]candidate, len(accounts))
	for _, a := range accounts {
		if byClass {
			found[a.Student] = a
		} else {
			found[a.Account] = a
		}
	}
	out := make([]candidate, 0, len(ids))
	seen := map[value.ID]bool{}
	for _, id := range ids {
		if seen[id] {
			return nil, application.ErrNoAccounts
		}
		seen[id] = true
		a := found[id]
		if byClass {
			a.Student = id
			a.Class = c.ClassGroupID
		} else {
			if a.Status != "active" {
				return nil, application.ErrNoAccounts
			}
			if x.store.Roster != nil {
				class, e := x.store.Roster.ClassGroupOf(ctx, a.Student, x.day)
				if e != nil {
					return nil, e
				}
				a.Class = &class
			}
		}
		out = append(out, a)
	}
	return out, nil
}

func (s CashStore) CreateBatch(ctx context.Context, a domain.CashActor, c application.BatchCommand) (application.DeductionBatch, error) {
	if err := s.enabled(ctx, "finance.deduction"); err != nil {
		return application.DeductionBatch{}, err
	}
	out, _, err := cashWrite(ctx, s, a, c.Key, c, true, func(x *cashTx) (application.DeductionBatch, error) {
		b := application.DeductionBatch{ID: value.NewID(), PurposeID: c.PurposeID, Amount: c.Amount, ClassGroupID: c.ClassGroupID, Skipped: []application.SkippedStudent{}}
		name, days, err := x.deductionTerms(ctx, c)
		if err != nil {
			return b, err
		}
		students, err := x.candidates(ctx, c)
		if err != nil {
			return b, err
		}
		now := s.Repo.clock.Now()
		_, err = x.Exec(ctx, `INSERT INTO debit_batch(id,purpose_id,amount,class_group_id,note,created_by,created_at) VALUES($1,$2,$3,$4,$5,$6,$7)`, b.ID, c.PurposeID, c.Amount, c.ClassGroupID, c.Note, a.Staff, now)
		if err != nil {
			return b, requestFailure("deductions", err)
		}
		for _, student := range students {
			if student.Status != "active" {
				reason := "no_account"
				if student.Status != "" {
					reason = "account_" + student.Status
				}
				b.Skipped = append(b.Skipped, application.SkippedStudent{StudentID: student.Student, Reason: reason})
				continue
			}
			d := application.Deduction{ID: value.NewID(), BatchID: b.ID, AccountID: student.Account, StudentID: student.Student, PurposeID: b.PurposeID, PurposeName: &name, Amount: c.Amount, Status: "pending_approval", RequestedBy: a.Staff, RequestedAt: now, ExpiresAt: now.AddDate(0, 0, int(days)), Version: 1}
			_, err = x.Exec(ctx, `INSERT INTO debit_request(id,kind,batch_id,account_id,student_id,class_group_id,purpose_id,amount,status,requested_by,requested_at,expires_at)
 VALUES($1,'deduction',$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`, d.ID, b.ID, d.AccountID, d.StudentID, student.Class, d.PurposeID, d.Amount, d.Status, a.Staff, now, d.ExpiresAt)
			if err != nil {
				return b, requestFailure("deductions", err)
			}
			b.Deductions = append(b.Deductions, d)
			b.Count++
			b.Total += d.Amount
		}
		if b.Count == 0 {
			return b, application.ErrNoAccounts
		}
		requested := domain.DeductionRequestedV1{SchemaVersion: 1, UnitID: x.unit, RequestedBy: a.Staff, BatchID: b.ID, PurposeID: b.PurposeID, Amount: b.Amount, Count: b.Count}
		for _, d := range b.Deductions {
			requested.DeductionIDs = append(requested.DeductionIDs, d.ID)
			requested.StudentIDs = append(requested.StudentIDs, d.StudentID)
		}
		if err = s.Repo.publish(ctx, x.Tx, domain.DeductionRequested, requested); err != nil {
			return b, err
		}
		return b, x.record(ctx, "deduction", "create", b.ID, "", "pending_approval", 1)
	})
	return out, err
}

const debitColumns = `SELECT d.id,coalesce(d.batch_id,'00000000-0000-0000-0000-000000000000'),d.account_id,d.student_id,coalesce(d.purpose_id,'00000000-0000-0000-0000-000000000000'),p.name,d.amount,d.status,d.posting_date,d.cancel_reason,d.requested_by,d.requested_at,d.expires_at,d.version,
 coalesce(d.paid_from_account_id,'00000000-0000-0000-0000-000000000000'),d.note,coalesce(v.receipt_number,''),v.decision,v.guardian_id,v.desk_staff_id,v.decided_at
FROM debit_request d LEFT JOIN deduction_purpose p ON p.id=d.purpose_id LEFT JOIN debit_approval v ON v.request_id=d.id WHERE d.kind=`

func debitKind(kind string) string {
	if kind == "withdrawal" {
		return kind
	}
	return "deduction"
}
func debitSelect(kind string) string {
	if kind == "withdrawal" {
		return debitColumns + "'withdrawal'"
	}
	return debitColumns + "'deduction'"
}

func readDebit(row pgx.Row) (application.Deduction, error) {
	var d application.Deduction
	var approval application.Approval
	var guardian *value.ID
	var at *time.Time
	err := row.Scan(&d.ID, &d.BatchID, &d.AccountID, &d.StudentID, &d.PurposeID, &d.PurposeName, &d.Amount, &d.Status, &d.PostingDate, &d.CancelReason, &d.RequestedBy, &d.RequestedAt, &d.ExpiresAt, &d.Version, &d.PaidFromAccountID, &d.Note, &d.ReceiptNumber, &approval.Decision, &guardian, &approval.DeskStaffID, &at)
	if guardian != nil && at != nil {
		approval.Channel = "teller_pin"
		approval.GuardianID = *guardian
		approval.DecidedAt = *at
		d.Approval = &approval
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return d, domain.ErrCashMissing
	}
	return d, requestFailure("deductions", err)
}
func (s CashStore) Deductions(ctx context.Context, q application.RequestQuery) ([]application.Deduction, error) {
	if err := s.enabled(ctx, "finance."+debitKind(q.Kind)); err != nil {
		return nil, err
	}
	if err := s.guard(ctx, false); err != nil {
		return nil, err
	}
	var items []application.Deduction
	err := s.Repo.read(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, debitSelect(q.Kind)+`
AND ($1 OR d.class_group_id=ANY($2::uuid[]))
AND (coalesce(cardinality($3::text[]),0)=0 OR d.status=ANY($3))
AND ($4='' OR d.account_id=nullif($4,'')::uuid)
AND ($5='' OR d.batch_id=nullif($5,'')::uuid)
AND ($6='' OR d.purpose_id=nullif($6,'')::uuid)
AND ($7='' OR d.class_group_id=nullif($7,'')::uuid)
AND ($8='' OR d.id<nullif($8,'')::uuid)
AND ($9::uuid='00000000-0000-0000-0000-000000000000' OR d.id=$9)
ORDER BY d.id DESC LIMIT $10`, q.Scope.All, q.Scope.ClassGroups, q.Status, q.Account, q.Batch, q.Purpose, q.Class, q.Cursor, q.ID, q.Limit+1)
		if err != nil {
			return requestFailure("deductions", err)
		}
		items, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (application.Deduction, error) { return readDebit(row) })
		return requestFailure("deductions", err)
	})
	return items, err
}

func (s CashStore) CancelDebit(ctx context.Context, a domain.CashActor, c application.Decision) (application.Deduction, error) {
	if err := s.enabled(ctx, "finance."+debitKind(c.Kind)); err != nil {
		return application.Deduction{}, err
	}
	out, _, err := cashWrite(ctx, s, a, "", c, true, func(x *cashTx) (application.Deduction, error) {
		d, err := readDebit(x.QueryRow(ctx, debitSelect(c.Kind)+" AND d.id=$1 FOR UPDATE OF d", c.ID))
		if err != nil {
			return d, err
		}
		if a.Staff != d.RequestedBy && !a.Treasurer {
			return d, domain.ErrForbidden
		}
		if d.Version != c.Version {
			return d, domain.ErrStaleVersion
		}
		now := s.Repo.clock.Now()
		if d.Status != "pending_approval" {
			return d, application.ErrRequestClosed
		}
		if !now.Before(d.ExpiresAt) {
			return d, application.ErrRequestExpired
		}
		_, err = x.Exec(ctx, `UPDATE debit_request SET status='cancelled',cancel_reason=$2,decided_at=$3,version=version+1 WHERE id=$1`, c.ID, c.Reason, now)
		if err != nil {
			return d, requestFailure("deductions", err)
		}
		d.CancelReason = &c.Reason
		d.Version++
		d.Status = "cancelled"
		return d, x.record(ctx, debitKind(c.Kind), "cancel", c.ID, "pending_approval", d.Status, d.Version)
	})
	return out, err
}

// expiryBatch bounds one expiry transaction, so approvals never wait long for its row locks.
const expiryBatch = 500

// ExpireDeductions closes the unit's pending deductions whose time is up, with an audit entry and an event for each.
func (r *SavingsRepository) ExpireDeductions(ctx context.Context, now time.Time) error {
	for {
		var expired int
		err := r.write(ctx, func(tx pgx.Tx) error {
			var err error
			expired, err = r.expireBatch(ctx, tx, now)
			return err
		})
		if err != nil || expired < expiryBatch {
			return err
		}
	}
}

func (r *SavingsRepository) expireBatch(ctx context.Context, tx pgx.Tx, now time.Time) (int, error) {
	if r.Audit == nil {
		return 0, domain.ErrUnavailable
	}
	scope, _ := tenancy.From(ctx)
	rows, err := tx.Query(ctx, `UPDATE debit_request SET status='expired',decided_at=$1,version=version+1
WHERE id IN (SELECT id FROM debit_request WHERE status='pending_approval' AND expires_at<=$1
 ORDER BY id LIMIT $2 FOR UPDATE SKIP LOCKED)
RETURNING kind,id,requested_by,account_id,student_id,purpose_id,amount,version`, now, expiryBatch)
	if err != nil {
		return 0, requestFailure("expire deductions", err)
	}
	type expiry struct {
		domain.DebitDecidedV1
		version int32
	}
	expired, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (expiry, error) {
		e := expiry{DebitDecidedV1: domain.DebitDecidedV1{SchemaVersion: 1, UnitID: scope.Unit, Kind: "deduction", Status: "expired"}}
		err := row.Scan(&e.Kind, &e.RequestID, &e.RequestedBy, &e.AccountID, &e.StudentID, &e.PurposeID, &e.Amount, &e.version)
		return e, requestFailure("expire deductions", err)
	})
	if err != nil {
		return 0, requestFailure("expire deductions", err)
	}
	x := &cashTx{Tx: tx, store: CashStore{Repo: r, Audit: r.Audit}, unit: scope.Unit}
	for _, e := range expired {
		if err = x.record(ctx, e.Kind, "expire", e.RequestID, "pending_approval", e.Status, e.version); err != nil {
			return 0, err
		}
		if e.Kind != "deduction" {
			continue
		}
		if err = r.publish(ctx, tx, domain.DeductionExpired, e.DebitDecidedV1); err != nil {
			return 0, err
		}
	}
	return len(expired), nil
}

// SweepDeductions expires overdue deductions in every unit. Only the worker's login may list the units.
func (r *SavingsRepository) SweepDeductions(ctx context.Context) error {
	rows, err := r.pool.Query(ctx, "SELECT * FROM due_deduction_units()")
	if err != nil {
		return fmt.Errorf("due deductions: %w", err)
	}
	units, err := pgx.CollectRows(rows, pgx.RowTo[value.ID])
	if err != nil {
		return fmt.Errorf("due units: %w", err)
	}
	ctx = tenancy.WithActor(ctx, tenancy.Actor{Kind: tenancy.ActorSystem, Subject: event.RelaySubject})
	var failures []error
	for _, unit := range units {
		scoped := tenancy.With(ctx, tenancy.Scope{Subject: event.RelaySubject, Write: true, Unit: unit})
		if err := r.ExpireDeductions(scoped, r.clock.Now()); err != nil {
			failures = append(failures, fmt.Errorf("unit %s: %w", unit, err))
		}
	}
	return errors.Join(failures...)
}

func requestFailure(operation string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", operation, err)
}
