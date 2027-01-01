package postgres

import (
	"context"
	"errors"
	"slices"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/setting"
)

const correctionFields = `SELECT c.id,c.deposit_line_id,l.account_id,c.original_amount,c.corrected_amount,c.reason,c.status,c.requested_by,c.requested_at,c.decided_by,c.decided_at,c.decision_reason,c.reversal_journal_id,c.replacement_line_id,c.receipt_id,c.version,l.student_name,l.class_name,l.receipt_number
FROM deposit_correction c JOIN deposit_line l ON l.id=c.deposit_line_id JOIN deposit d ON d.id=l.deposit_id
WHERE ($1 OR d.class_group_id=ANY($2::uuid[]))`

func readCorrection(row pgx.Row) (application.DepositCorrection, error) {
	var r application.DepositCorrection
	err := row.Scan(&r.ID, &r.DepositLineID, &r.AccountID, &r.OriginalAmount, &r.CorrectedAmount, &r.Reason, &r.Status, &r.RequestedBy, &r.RequestedAt, &r.DecidedBy, &r.DecidedAt, &r.DecisionReason, &r.ReversalJournalID, &r.ReplacementLineID, &r.ReceiptID, &r.Version, &r.StudentName, &r.ClassName, &r.OriginalReceiptNumber)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, domain.ErrCashMissing
	}
	return r, requestFailure("corrections", err)
}
func (s CashStore) Corrections(ctx context.Context, q application.RequestQuery) ([]application.DepositCorrection, error) {
	if err := s.guard(ctx, false); err != nil {
		return nil, err
	}
	var items []application.DepositCorrection
	err := s.Repo.read(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, correctionFields+`
 AND (coalesce(cardinality($3::text[]),0)=0 OR c.status=ANY($3))
 AND ($4='' OR c.id<nullif($4,'')::uuid)
 AND ($5::uuid='00000000-0000-0000-0000-000000000000' OR c.id=$5)
 AND NOT `+lineHiddenFromCounter("c.deposit_line_id", "$7", "$8")+`
 AND (c.replacement_line_id IS NULL OR NOT `+lineHiddenFromCounter("c.replacement_line_id", "$7", "$8")+`)
 ORDER BY c.id DESC LIMIT $6`, q.Scope.All, q.Scope.ClassGroups, q.Status, q.Cursor, q.ID, q.Limit+1, optionalID(q.Counter), value.Today(s.Repo.clock))
		if err != nil {
			return requestFailure("corrections", err)
		}
		items, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (application.DepositCorrection, error) { return readCorrection(r) })
		return requestFailure("corrections", err)
	})
	return items, err
}

func (s CashStore) ChangeCorrection(ctx context.Context, a domain.CashActor, c application.CorrectionCommand) (application.DepositCorrection, error) {
	out, _, err := cashWrite(ctx, s, a, c.Key, c, true, func(x *cashTx) (application.DepositCorrection, error) {
		var r application.DepositCorrection
		var err error
		old := ""
		if c.Action == "create" {
			c.ID = value.NewID()
			err = x.proposeCorrection(ctx, c)
		} else {
			r, err = readCorrection(x.QueryRow(ctx, correctionFields+" AND c.id=$3 FOR UPDATE OF c", c.Scope.All, c.Scope.ClassGroups, c.ID))
			if err != nil {
				return r, err
			}
			old = r.Status
			err = x.decideCorrection(ctx, r, c)
		}
		if err != nil {
			return r, err
		}
		r, err = readCorrection(x.QueryRow(ctx, correctionFields+" AND c.id=$3", c.Scope.All, c.Scope.ClassGroups, c.ID))
		if err != nil {
			return r, err
		}
		if c.Action == "create" {
			err = x.store.Repo.publish(ctx, x.Tx, domain.DepositCorrectionRequested, domain.DepositCorrectionRequestedV1{
				SchemaVersion: 1, UnitID: x.unit, CorrectionID: r.ID, DepositLineID: r.DepositLineID, AccountID: r.AccountID,
				OriginalAmount: &r.OriginalAmount, CorrectedAmount: r.CorrectedAmount, RequestedBy: r.RequestedBy,
			})
		} else {
			err = x.store.Repo.publish(ctx, x.Tx, domain.DepositCorrectionDecided, domain.DepositCorrectionDecidedV1{
				SchemaVersion: 1, UnitID: x.unit, CorrectionID: r.ID, RequestedBy: r.RequestedBy, DecidedBy: x.actor.Staff,
				Status: r.Status, ReversalJournalID: r.ReversalJournalID, ReceiptID: r.ReceiptID,
			})
		}
		if err != nil {
			return r, err
		}
		return r, x.record(ctx, "correction", c.Action, c.ID, old, r.Status, r.Version)
	})
	return out, err
}

type correctionLine struct {
	Cash, Student, Ledger, Journal, Class value.ID
	Amount                                value.Rupiah
	Status, AccountStatus                 string
	Busy                                  bool
}

// Handover submission locks the same recorder account before attaching lines.
// Take the lock in a separate statement so the next snapshot includes its decision.
func (x *cashTx) correctionLine(ctx context.Context, id value.ID) (correctionLine, error) {
	var line correctionLine
	err := x.QueryRow(ctx, `SELECT a.id FROM deposit_line l JOIN deposit d ON d.id=l.deposit_id
 JOIN ledger_account a ON a.holder_id=d.recorded_by AND a.kind='custody_cash' AND a.holder_kind='staff'
 WHERE l.id=$1 FOR NO KEY UPDATE OF a`, id).Scan(&line.Cash)
	if errors.Is(err, pgx.ErrNoRows) {
		return line, domain.ErrCashMissing
	}
	if err != nil {
		return line, requestFailure("corrections", err)
	}
	err = x.QueryRow(ctx, `SELECT e.amount,e.status,e.student_id,e.journal_id,coalesce(d.class_group_id,'00000000-0000-0000-0000-000000000000'::uuid),a.ledger_account_id,a.status,
 EXISTS(SELECT FROM handover_line hl JOIN handover h ON h.id=hl.handover_id WHERE hl.deposit_line_id=e.id AND h.status IN ('open','disputed'))
 FROM effective_deposit_line e JOIN deposit d ON d.id=e.deposit_id JOIN savings_account a ON a.id=e.account_id WHERE e.id=$1 FOR SHARE OF a`, id).Scan(&line.Amount, &line.Status, &line.Student, &line.Journal, &line.Class, &line.Ledger, &line.AccountStatus, &line.Busy)
	return line, requestFailure("corrections", err)
}

func (x *cashTx) proposeCorrection(ctx context.Context, c application.CorrectionCommand) error {
	l, err := x.correctionLine(ctx, c.Line)
	if err != nil {
		return err
	}
	if !c.Scope.All && !slices.Contains(c.Scope.ClassGroups, l.Class) {
		return domain.ErrCashMissing
	}
	var hidden bool
	if err := x.QueryRow(ctx, `SELECT `+lineHiddenFromCounter("$1::uuid", "$2", "$3"), c.Line, optionalID(x.actor.Staff), value.Today(x.store.Repo.clock)).Scan(&hidden); err != nil {
		return requestFailure("corrections", err)
	}
	if hidden {
		return application.ErrLineBusy
	}
	if l.Status != "pending" && l.Status != "credited" {
		return application.ErrReversed
	}
	if c.Amount != nil && *c.Amount == l.Amount || c.Amount == nil && l.Amount == 0 {
		return application.ErrInvalidCorrection
	}
	if err := x.checkCorrectionLimit(ctx, l, c.Amount); err != nil {
		return err
	}
	tag, err := x.Exec(ctx, `INSERT INTO deposit_correction(id,deposit_line_id,original_amount,corrected_amount,reason,requested_by,requested_at) VALUES($1,$2,$3,$4,$5,$6,$7) ON CONFLICT DO NOTHING`, c.ID, c.Line, l.Amount, c.Amount, c.Reason, x.actor.Staff, x.store.Repo.clock.Now())
	if err != nil {
		return requestFailure("corrections", err)
	}
	if tag.RowsAffected() == 0 {
		return application.ErrCorrectionExists
	}
	return nil
}

func (x *cashTx) decideCorrection(ctx context.Context, r application.DepositCorrection, c application.CorrectionCommand) error {
	if r.Version != c.Version {
		return domain.ErrStaleVersion
	}
	if r.Status != "pending" {
		return application.ErrRequestClosed
	}
	if c.Action == "cancel" && x.actor.Staff != r.RequestedBy {
		return domain.ErrForbidden
	}
	if c.Action != "cancel" && x.actor.Staff == r.RequestedBy {
		return application.ErrMaker
	}
	switch c.Action {
	case "approve":
		return x.applyCorrection(ctx, r)
	case "cancel":
		r.Status = "cancelled"
	case "reject":
		var hidden bool
		if err := x.QueryRow(ctx, `SELECT `+lineHiddenFromCounter("$1::uuid", "$2", "$3"), r.DepositLineID, optionalID(x.actor.Staff), value.Today(x.store.Repo.clock)).Scan(&hidden); err != nil {
			return requestFailure("corrections", err)
		}
		if hidden {
			return application.ErrLineBusy
		}
		r.Status = "rejected"
	default:
		return domain.ErrForbidden
	}
	_, err := x.Exec(ctx, `UPDATE deposit_correction SET status=$2,decided_by=$3,decided_at=$4,decision_reason=nullif($5,''),version=version+1 WHERE id=$1`, r.ID, r.Status, x.actor.Staff, x.store.Repo.clock.Now(), c.Reason)
	return requestFailure("corrections", err)
}

func (x *cashTx) applyCorrection(ctx context.Context, r application.DepositCorrection) error {
	line, err := x.correctionLine(ctx, r.DepositLineID)
	if err != nil {
		return err
	}
	target, delta, err := line.adjustment(r.CorrectedAmount)
	if err != nil {
		return err
	}
	if err := x.checkCorrectionLimit(ctx, line, r.CorrectedAmount); err != nil {
		return err
	}
	if x.store.Numbers == nil {
		return domain.ErrUnavailable
	}
	var adjustment *value.ID
	if line.Status == "pending" {
		journal, e := x.book.Reverse(ctx, x.Tx, line.Journal, r.Reason, x.day, ledger.Approval{CorrectionID: r.ID, RequestedBy: r.RequestedBy, ApprovedBy: x.actor.Staff})
		if e != nil {
			return e
		}
		r.ReversalJournalID = &journal
		if target > 0 {
			replacement, e := x.replaceDeposit(ctx, r, line, target)
			if e != nil {
				return e
			}
			r.ReplacementLineID = &replacement
		}
	} else {
		journal, e := x.adjustCredit(ctx, r.ID, line.Ledger, delta)
		if e != nil {
			return e
		}
		adjustment = &journal
	}
	number, err := x.store.Numbers.NextNumber(ctx, x.Tx, "finance.receipt", x.day)
	if err != nil {
		return err
	}
	var balance value.Rupiah
	err = x.QueryRow(ctx, `UPDATE deposit_correction SET status='approved',decided_by=$2,decided_at=$3,version=version+1,reversal_journal_id=$4,adjustment_journal_id=$5,replacement_line_id=$6,receipt_id=$7,receipt_number=$8,net_amount=$9,issued_on=$10,balance_after=(SELECT balance FROM ledger_account WHERE id=$11) WHERE id=$1 RETURNING balance_after`, r.ID, x.actor.Staff, x.store.Repo.clock.Now(), r.ReversalJournalID, adjustment, r.ReplacementLineID, value.NewID(), number, delta, x.day, line.Ledger).Scan(&balance)
	if err != nil {
		return requestFailure("corrections", err)
	}
	return x.store.Repo.publish(ctx, x.Tx, domain.DepositCorrected, domain.DepositCorrectedV1{SchemaVersion: 1, UnitID: x.unit, CorrectionID: r.ID, DepositLineID: r.DepositLineID, AccountID: r.AccountID, StudentID: line.Student, OldAmount: line.Amount, NewAmount: target, BalanceAfter: balance, CorrectedBy: x.actor.Staff, BusinessDate: x.day})
}

// Pending corrections create a replacement line. Only cancellations and reductions
// of already credited deposits avoid posting a new or increased amount.
func (x *cashTx) checkCorrectionLimit(ctx context.Context, line correctionLine, target *value.Rupiah) error {
	if target == nil || (line.Status == "credited" && *target <= line.Amount) {
		return nil
	}
	if x.store.Settings == nil {
		return domain.ErrUnavailable
	}
	var limit setting.AmountLimit
	if err := x.store.Settings.Policy(ctx, "finance.deposit_line_max_amount", x.day, &limit); err != nil {
		return requestFailure("corrections", err)
	}
	if !limit.NoLimit && *target > limit.Amount {
		return application.ErrDepositLimit
	}
	return nil
}

func (x *cashTx) adjustCredit(ctx context.Context, id, student value.ID, delta value.Rupiah) (value.ID, error) {
	safe, err := x.book.EnsureAccount(ctx, x.Tx, ledger.AccountSpec{Kind: ledger.KindCustodyCash, Holder: ledger.HolderSafe})
	if err != nil {
		return value.ID{}, err
	}
	journal, err := x.book.Post(ctx, x.Tx, ledger.Journal{Source: ledger.SourceDepositCorrection, SourceRef: id, RecordedBy: x.actor.Staff, On: x.day, Postings: []ledger.Posting{{Account: safe, Amount: delta}, {Account: student, Amount: -delta}}})
	var insufficient *ledger.InsufficientBalanceError
	if errors.As(err, &insufficient) {
		if insufficient.Account == student {
			return journal, application.ErrStudentBalance
		}
		return journal, application.ErrSafeBalance
	}
	return journal, err
}

func (x *cashTx) replaceDeposit(ctx context.Context, r application.DepositCorrection, line correctionLine, amount value.Rupiah) (value.ID, error) {
	id, batch := value.NewID(), value.NewID()
	clearing, err := x.clearing(ctx)
	if err != nil {
		return id, err
	}
	journal, err := x.transfer(ctx, ledger.SourceDepositCorrection, id, clearing, line.Cash, amount, x.day)
	if err != nil {
		return id, err
	}
	number, err := x.store.Numbers.NextNumber(ctx, x.Tx, "finance.receipt", x.day)
	if err != nil {
		return id, err
	}
	_, err = x.Exec(ctx, `INSERT INTO deposit(id,request_hash,channel,class_group_id,recorded_by,posted_on,note)
 SELECT $1,d.request_hash,d.channel,d.class_group_id,d.recorded_by,$2,d.note FROM deposit d JOIN deposit_line l ON l.deposit_id=d.id WHERE l.id=$3`, batch, x.day, r.DepositLineID)
	if err != nil {
		return id, requestFailure("corrections", err)
	}
	_, err = x.Exec(ctx, `INSERT INTO deposit_line(id,deposit_id,position,account_id,student_id,journal_id,amount,receipt_id,receipt_number,balance_after,pending_amount,actor_role,basis,student_name,staff_name,class_name)
SELECT $1,$2,1,l.account_id,l.student_id,$3,$4,$5,$6,b.balance,$4::bigint+coalesce((SELECT sum(e.amount) FROM effective_deposit_line e WHERE e.account_id=l.account_id AND e.status='pending' AND e.id<>l.id),0),l.actor_role,'none',l.student_name,l.staff_name,l.class_name
 FROM deposit_line l JOIN ledger_account b ON b.id=$7 WHERE l.id=$8`, id, batch, journal, amount, value.NewID(), number, line.Ledger, r.DepositLineID)
	return id, requestFailure("corrections", err)
}

func (line correctionLine) adjustment(amount *value.Rupiah) (value.Rupiah, value.Rupiah, error) {
	if line.Busy {
		return 0, 0, application.ErrLineBusy
	}
	if line.Status != "pending" && line.Status != "credited" {
		return 0, 0, application.ErrReversed
	}
	var target value.Rupiah
	if amount != nil {
		target = *amount
	}
	delta := target - line.Amount
	if line.AccountStatus == "closed" || (delta < 0 && line.AccountStatus == "frozen") {
		return 0, 0, application.ErrAccountInactive
	}
	if delta == 0 {
		return 0, 0, application.ErrInvalidCorrection
	}
	return target, delta, nil
}
