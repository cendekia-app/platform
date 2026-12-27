package postgres

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

const payoutFlag = "finance.payout"

// readable names the caller's unit in a read, where tenancy.current_unit() is NULL for a read-only scope.
const readable = "(SELECT coalesce(tenancy.current_unit(),(tenancy.readable_units())[1]))"

func scanPayoutBatch(row pgx.CollectableRow) (domain.PayoutBatch, error) {
	var b domain.PayoutBatch
	err := row.Scan(&b.ID, &b.PayOn, &b.Status, &b.Reason, &b.RequestedBy, &b.RequestedAt, &b.DecidedBy, &b.DecidedAt, &b.EndedBy, &b.EndedAt, &b.Version)
	return b, requestFailure("payout", err)
}

const payoutBatchFields = `SELECT b.id,b.pay_on,b.status,b.reason,b.requested_by,b.requested_at,b.decided_by,b.decided_at,b.ended_by,b.ended_at,b.version
 FROM payout_batch b WHERE b.unit_id=` + readable

// payoutMembers are the pupils of the running payouts, one row per pupil, payout and class on the payout's day.
type payoutMembers struct{ students, batches, classes []value.ID }

func (s CashStore) payoutMembers(ctx context.Context, batches []domain.PayoutBatch) (payoutMembers, error) {
	var m payoutMembers
	if s.Roster == nil {
		return m, domain.ErrUnavailable
	}
	for _, b := range batches {
		if !b.Live() {
			continue
		}
		for _, c := range b.Classes {
			students, err := s.Roster.StudentsIn(ctx, c.Class, b.PayOn)
			if errors.Is(err, roster.ErrNotFound) || errors.Is(err, roster.ErrNoCurrentSemester) {
				continue
			}
			if err != nil {
				return m, fmt.Errorf("list payout class: %w", err)
			}
			for _, student := range students {
				m.students, m.batches, m.classes = append(m.students, student), append(m.batches, b.ID), append(m.classes, c.Class)
			}
		}
	}
	return m, nil
}

// payoutClasses fills in each payout's classes with what was paid. Remaining is filled in by remaining.
func payoutClasses(ctx context.Context, tx pgx.Tx, batches []domain.PayoutBatch, scope application.PayoutFilter) error {
	if len(batches) == 0 {
		return nil
	}
	ids := make([]value.ID, len(batches))
	at := make(map[value.ID]int, len(batches))
	for i, b := range batches {
		ids[i], at[b.ID] = b.ID, i
	}
	rows, err := tx.Query(ctx, `SELECT c.batch_id,c.class_group_id,count(p.id)::int,coalesce(sum(p.amount),0)::bigint
 FROM payout_batch_class c LEFT JOIN payout p ON (p.unit_id,p.batch_id,p.class_group_id)=(c.unit_id,c.batch_id,c.class_group_id)
 WHERE c.batch_id=ANY($1) AND ($2 OR c.class_group_id=ANY($3)) GROUP BY c.batch_id,c.class_group_id ORDER BY c.batch_id,c.class_group_id`, ids, scope.Scope.All, scope.Scope.ClassGroups)
	if err != nil {
		return requestFailure("payout classes", err)
	}
	var id value.ID
	var c domain.PayoutClass
	_, err = pgx.ForEachRow(rows, []any{&id, &c.Class, &c.Paid, &c.PaidAmount}, func() error {
		b := &batches[at[id]]
		b.Classes = append(b.Classes, c)
		return nil
	})
	return requestFailure("payout classes", err)
}

func payoutBatches(ctx context.Context, tx pgx.Tx, q application.PayoutFilter) ([]domain.PayoutBatch, error) {
	rows, err := tx.Query(ctx, payoutBatchFields+` AND ($1::uuid IS NULL OR b.id=$1) AND (coalesce(cardinality($2::text[]),0)=0 OR b.status=ANY($2))
 AND ($3 OR EXISTS (SELECT FROM payout_batch_class c WHERE c.batch_id=b.id AND c.class_group_id=ANY($4)))
 AND ($5::uuid IS NULL OR b.id<$5) AND ($6::date IS NULL OR b.pay_on<=$6) ORDER BY b.id DESC LIMIT $7`,
		optionalID(q.ID), q.Status, q.Scope.All, q.Scope.ClassGroups, optionalID(q.Before), q.DueBy, q.Limit)
	if err != nil {
		return nil, requestFailure("payouts", err)
	}
	batches, err := pgx.CollectRows(rows, scanPayoutBatch)
	if err != nil {
		return nil, requestFailure("payouts", err)
	}
	return batches, payoutClasses(ctx, tx, batches, q)
}

// remaining adds the pupils of each class who still have savings and were not paid in the payout.
func (m payoutMembers) remaining(ctx context.Context, tx pgx.Tx, batches []domain.PayoutBatch) error {
	if len(m.students) == 0 {
		return nil
	}
	rows, err := tx.Query(ctx, `SELECT m.batch,m.class,count(*)::int,sum(l.balance)::bigint FROM unnest($1::uuid[],$2::uuid[],$3::uuid[]) m(student,batch,class)
 JOIN savings_account a ON a.unit_id=`+readable+` AND a.student_id=m.student AND a.status<>'closed'
 JOIN ledger_account l ON (l.unit_id,l.id)=(a.unit_id,a.ledger_account_id) AND l.balance>0
 WHERE NOT EXISTS (SELECT FROM payout p WHERE p.batch_id=m.batch AND p.account_id=a.id) GROUP BY m.batch,m.class`, m.students, m.batches, m.classes)
	if err != nil {
		return requestFailure("payout balances", err)
	}
	var batch, class value.ID
	var count int32
	var total value.Rupiah
	_, err = pgx.ForEachRow(rows, []any{&batch, &class, &count, &total}, func() error {
		for i := range batches {
			for j := range batches[i].Classes {
				if c := &batches[i].Classes[j]; batches[i].ID == batch && c.Class == class {
					c.Remaining, c.RemainingAmount = count, total
				}
			}
		}
		return nil
	})
	return requestFailure("payout balances", err)
}

func (s CashStore) payoutRead(ctx context.Context) error {
	if err := s.guard(ctx, false); err != nil {
		return err
	}
	return s.enabled(ctx, payoutFlag)
}

// PayoutBatches lists the payouts the caller may see, newest first.
func (s CashStore) PayoutBatches(ctx context.Context, q application.PayoutFilter) ([]domain.PayoutBatch, error) {
	if err := s.payoutRead(ctx); err != nil {
		return nil, err
	}
	var batches []domain.PayoutBatch
	err := s.Repo.read(ctx, func(tx pgx.Tx) error {
		var err error
		batches, err = payoutBatches(ctx, tx, q)
		return err
	})
	if err != nil {
		return nil, err
	}
	members, err := s.payoutMembers(ctx, batches)
	if err != nil {
		return nil, err
	}
	return batches, s.Repo.read(ctx, func(tx pgx.Tx) error { return members.remaining(ctx, tx, batches) })
}

// lockPayoutBatch reads one payout for a decision, with what was already paid.
func (x *cashTx) lockPayoutBatch(ctx context.Context, id value.ID) (domain.PayoutBatch, error) {
	rows, err := x.Query(ctx, payoutBatchFields+" AND b.id=$1 FOR UPDATE", id)
	if err != nil {
		return domain.PayoutBatch{}, requestFailure("payout", err)
	}
	b, err := pgx.CollectExactlyOneRow(rows, scanPayoutBatch)
	if errors.Is(err, pgx.ErrNoRows) {
		return b, domain.ErrCashMissing
	}
	if err != nil {
		return b, requestFailure("payout", err)
	}
	return b, x.countPayout(ctx, &b)
}

// countPayout fills in the classes of b with the money paid and still to hand out.
func (x *cashTx) countPayout(ctx context.Context, b *domain.PayoutBatch) error {
	list := []domain.PayoutBatch{*b}
	list[0].Classes = nil
	if err := payoutClasses(ctx, x.Tx, list, application.EveryPayout()); err != nil {
		return err
	}
	members, err := x.store.payoutMembers(ctx, list)
	if err != nil {
		return err
	}
	err = members.remaining(ctx, x.Tx, list)
	*b = list[0]
	return err
}

// PlanPayout saves a payout that waits for the principal (FR-001).
func (s CashStore) PlanPayout(ctx context.Context, a domain.CashActor, p domain.PayoutPlan) (domain.PayoutBatch, bool, error) {
	if err := s.enabled(ctx, payoutFlag); err != nil {
		return domain.PayoutBatch{}, false, err
	}
	return cashWrite(ctx, s, a, p.Key, p, true, func(x *cashTx) (domain.PayoutBatch, error) {
		var b domain.PayoutBatch
		plan, err := p.Validate(a, value.Today(s.Repo.clock))
		if err != nil {
			return b, err
		}
		// One plan at a time per unit, so two plans cannot take the same class.
		if _, err = x.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended(tenancy.current_unit()::text||'payout_batch',0))`); err != nil {
			return b, requestFailure("lock payout plans", err)
		}
		var busy bool
		err = x.QueryRow(ctx, `SELECT EXISTS (SELECT FROM payout_batch_class c JOIN payout_batch b ON (b.unit_id,b.id)=(c.unit_id,c.batch_id)
 WHERE b.status IN ('waiting','open') AND c.class_group_id=ANY($1))`, plan.Classes).Scan(&busy)
		if err != nil {
			return b, requestFailure("running payouts", err)
		}
		if busy {
			return b, domain.ErrPayoutClassBusy
		}
		b = domain.PayoutBatch{ID: value.NewID(), PayOn: plan.PayOn, Status: "waiting", RequestedBy: a.Staff, RequestedAt: s.Repo.clock.Now(), Version: 1}
		if _, err = x.Exec(ctx, `INSERT INTO payout_batch(id,pay_on,requested_by,requested_at) VALUES($1,$2,$3,$4)`, b.ID, b.PayOn, b.RequestedBy, b.RequestedAt); err != nil {
			return b, requestFailure("plan payout", err)
		}
		if _, err = x.Exec(ctx, `INSERT INTO payout_batch_class(batch_id,class_group_id) SELECT $1,unnest($2::uuid[])`, b.ID, plan.Classes); err != nil {
			return b, requestFailure("plan payout classes", err)
		}
		if err = x.countPayout(ctx, &b); err != nil {
			return b, err
		}
		if !slices.ContainsFunc(b.Classes, func(c domain.PayoutClass) bool { return c.Remaining > 0 }) {
			return b, domain.ErrPayoutNothing
		}
		err = s.Repo.publish(ctx, x.Tx, domain.PayoutRequested, domain.PayoutRequestedV1{SchemaVersion: 1, UnitID: x.unit, BatchID: b.ID, RequestedBy: a.Staff, PayOn: b.PayOn})
		if err != nil {
			return b, err
		}
		return b, x.record(ctx, "payout_batch", "create", b.ID, "", b.Status, 1)
	})
}

// DecidePayout approves, sends back, cancels or ends a payout. No decision moves money.
func (s CashStore) DecidePayout(ctx context.Context, a domain.CashActor, d domain.PayoutDecision) (domain.PayoutBatch, error) {
	if err := s.enabled(ctx, payoutFlag); err != nil {
		return domain.PayoutBatch{}, err
	}
	out, _, err := cashWrite(ctx, s, a, "", d, true, func(x *cashTx) (domain.PayoutBatch, error) {
		b, err := x.lockPayoutBatch(ctx, d.ID)
		if err != nil {
			return b, err
		}
		next, err := b.Decide(a, d, s.Repo.clock.Now())
		if err != nil {
			return b, err
		}
		_, err = x.Exec(ctx, `UPDATE payout_batch SET status=$2,decided_by=$3,decided_at=$4,ended_by=$5,ended_at=$6,reason=$7,version=$8 WHERE id=$1`,
			next.ID, next.Status, next.DecidedBy, next.DecidedAt, next.EndedBy, next.EndedAt, next.Reason, next.Version)
		if err != nil {
			return b, requestFailure("decide payout", err)
		}
		if !next.Live() {
			for i := range next.Classes {
				next.Classes[i].Remaining, next.Classes[i].RemainingAmount = 0, 0
			}
		}
		return next, x.record(ctx, "payout_batch", d.Action, b.ID, b.Status, next.Status, next.Version)
	})
	return out, err
}

// dueSQL lists accounts with money to hand back. A pupil may stand in two open payouts after moving class; the older
// one that has not paid them counts. A pupil whose leaving day is still ahead is a pupil of the school until then.
const dueSQL = `SELECT DISTINCT ON (a.id) a.id,a.student_id,l.balance,m.batch,
 coalesce(m.class,a.left_class_id),CASE WHEN a.left_on<=$6 THEN a.left_reason ELSE 'scheduled' END,CASE WHEN a.left_on<=$6 THEN a.left_on END,a.status='frozen',
 EXISTS (SELECT FROM debit_request d WHERE d.account_id=a.id AND d.status='pending_approval' AND d.expires_at>$5),
 EXISTS (SELECT FROM effective_deposit_line e WHERE e.account_id=a.id AND e.status='pending')
 FROM savings_account a JOIN ledger_account l ON (l.unit_id,l.id)=(a.unit_id,a.ledger_account_id)
 LEFT JOIN unnest($1::uuid[],$2::uuid[],$3::uuid[]) m(student,batch,class)
 ON m.student=a.student_id AND NOT EXISTS (SELECT FROM payout p WHERE p.batch_id=m.batch AND p.account_id=a.id)
 WHERE a.unit_id=` + readable + ` AND a.status<>'closed' AND (m.batch IS NOT NULL OR a.left_on<=$6) AND ($4::uuid IS NULL AND l.balance>0 OR a.id=$4)
 ORDER BY a.id,m.batch`

func (s CashStore) duePayouts(ctx context.Context, tx pgx.Tx, m payoutMembers, account value.ID) ([]domain.DuePayout, error) {
	rows, err := tx.Query(ctx, dueSQL, m.students, m.batches, m.classes, optionalID(account), s.Repo.clock.Now(), value.Today(s.Repo.clock))
	if err != nil {
		return nil, requestFailure("due payouts", err)
	}
	due, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.DuePayout, error) {
		var d domain.DuePayout
		scanErr := row.Scan(&d.Account, &d.Student, &d.Balance, &d.Batch, &d.Class, &d.Reason, &d.LeftOn, &d.Frozen, &d.DebitPending, &d.DepositPending)
		return d, requestFailure("due payout", scanErr)
	})
	return due, requestFailure("due payouts", err)
}

func (s CashStore) openToday(ctx context.Context, tx pgx.Tx) ([]domain.PayoutBatch, error) {
	q := application.EveryPayout()
	today := value.Today(s.Repo.clock)
	q.Status, q.DueBy = []string{"open"}, &today
	return payoutBatches(ctx, tx, q)
}

// DuePayouts lists the accounts to hand back today (FR-003, FR-004), without names or order.
func (s CashStore) DuePayouts(ctx context.Context, q application.PayoutFilter) ([]domain.DuePayout, error) {
	if err := s.payoutRead(ctx); err != nil {
		return nil, err
	}
	var batches []domain.PayoutBatch
	err := s.Repo.read(ctx, func(tx pgx.Tx) error {
		var err error
		batches, err = s.openToday(ctx, tx)
		return err
	})
	if err != nil {
		return nil, err
	}
	members, err := s.payoutMembers(ctx, batches)
	if err != nil {
		return nil, err
	}
	var due []domain.DuePayout
	err = s.Repo.read(ctx, func(tx pgx.Tx) error {
		due, err = s.duePayouts(ctx, tx, members, value.ID{})
		return err
	})
	return slices.DeleteFunc(due, func(d domain.DuePayout) bool { return !q.Sees(d.Class) }), err
}

const payoutFields = `SELECT p.id,p.account_id,p.student_id,p.batch_id,p.class_group_id,p.reason,p.amount,p.paid_from_account_id,p.posting_date,p.receipt_number,p.guardian_id,p.paid_by,p.paid_at,p.closed_account
 FROM payout p WHERE p.unit_id=` + readable

// Payouts lists payments, newest first.
func (s CashStore) Payouts(ctx context.Context, q application.PayoutFilter) ([]domain.Payout, error) {
	if err := s.payoutRead(ctx); err != nil {
		return nil, err
	}
	var out []domain.Payout
	err := s.Repo.read(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, payoutFields+` AND ($1::uuid IS NULL OR p.id=$1) AND ($2::uuid IS NULL OR p.batch_id=$2) AND ($3 OR p.class_group_id=ANY($4))
 AND ($5::uuid IS NULL OR p.id<$5) ORDER BY p.id DESC LIMIT $6`, optionalID(q.ID), optionalID(q.Batch), q.Scope.All, q.Scope.ClassGroups, optionalID(q.Before), q.Limit)
		if err != nil {
			return requestFailure("payments", err)
		}
		out, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Payout, error) {
			var p domain.Payout
			scanErr := row.Scan(&p.ID, &p.Account, &p.Student, &p.Batch, &p.Class, &p.Reason, &p.Amount, &p.PaidFrom, &p.PostingDate, &p.ReceiptNumber, &p.Guardian, &p.PaidBy, &p.PaidAt, &p.ClosedAccount)
			return p, requestFailure("payment", scanErr)
		})
		return requestFailure("payments", err)
	})
	return out, err
}
