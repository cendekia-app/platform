package postgres

import (
	"context"
	"errors"
	"slices"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

const correctionSelect = `SELECT id,kind,coalesce(invoice_id,payment_id,session_id,contribution_id),amount,reason,evidence_reference,status,version,created_at,decision_reason,maker_subject,maker_staff,
 ARRAY(SELECT r.id FROM fee_receipt r JOIN fee_adjustment x ON x.id=r.adjustment_id WHERE x.correction_id=c.id ORDER BY r.id),
 coalesce((SELECT i.title FROM fee_invoice i WHERE i.id=c.invoice_id),
  (SELECT string_agg(r.number,', ' ORDER BY r.id) FROM fee_receipt r LEFT JOIN fee_payment p ON p.id=r.payment_id WHERE r.payment_id=c.payment_id OR p.session_id=c.session_id OR r.contribution_id=c.contribution_id)),
 coalesce((SELECT i.student_id FROM fee_invoice i WHERE i.id=c.invoice_id),(SELECT p.student_id FROM fee_payment p WHERE p.id=c.payment_id)),
 ` + heldReceipt + ` AS held
 FROM fee_correction c`

type correctionRecord struct {
	a.FeeCorrection
	subject, staff value.ID
	student        *value.ID
}

func scanCorrection(row pgx.Row) (correctionRecord, error) {
	var r correctionRecord
	e := row.Scan(&r.ID, &r.Kind, &r.TargetID, &r.Amount, &r.Reason, &r.EvidenceReference, &r.Status, &r.Version, &r.CreatedAt, &r.DecisionReason, &r.subject, &r.staff, &r.ReceiptIDs, &r.TargetLabel, &r.student, &r.ReplaceReceiptID)
	if len(r.ReceiptIDs) == 1 {
		r.ReceiptID = &r.ReceiptIDs[0]
	}
	return r, feeStorageError("scan correction", e)
}
func (f *feeTx) corrections(ctx context.Context) (any, error) {
	if q, ok := f.c.Input.(a.FeeCorrectionQuery); ok {
		return f.listCorrections(ctx, q)
	}
	if f.Desk == nil {
		return nil, a.FeeCustodyUnavailable
	}
	var r correctionRecord
	var e error
	c := f.c
	if in, ok := c.Input.(a.FeeCorrectionCreate); ok {
		if in.EvidenceReference == "" || in.TargetID == (value.ID{}) {
			return nil, a.FeeConflict
		}
		e = f.proposeCorrection(ctx, in)
	} else {
		e = f.decideCorrection(ctx)
	}
	if e != nil {
		return nil, feeStorageError("corrections", e)
	}
	r, e = scanCorrection(f.tx.QueryRow(ctx, correctionSelect+" WHERE id=$1", f.c.Target))
	if e != nil {
		return nil, feeStorageError("corrections", e)
	}
	one := []a.FeeCorrection{r.FeeCorrection}
	e = f.nameCorrections(ctx, one, []*value.ID{r.student})
	return one[0], e
}
func (f *feeTx) decideCorrection(ctx context.Context) error {
	c := f.c
	r, e := scanCorrection(f.tx.QueryRow(ctx, correctionSelect+" WHERE id=$1 FOR UPDATE", c.Target))
	if e != nil {
		return e
	}
	if r.staff == c.Staff || r.subject == c.Subject {
		return a.FeeMaker
	}
	if r.Version != c.Version {
		return a.FeeVersion
	}
	if r.Status != "proposed" {
		return a.FeeConflict
	}
	d := c.Input.(a.FeeDecision)
	if slices.Contains(f.hidden.corrections, c.Target) {
		// A payment taken after the offer can still be voided. This decision carries no amount.
		if r.Kind != "payment_reversal" || r.Amount != nil || d.Decision != "approve" {
			return a.FeeCountPending
		}
		if slices.Contains(f.hidden.offered, r.TargetID) {
			return a.FeeCashMoved
		}
	}
	switch d.Decision {
	case "approve":
		if e = f.adjust(ctx, r, true); e != nil {
			return e
		}
	case "reject":
	default:
		return a.FeeConflict
	}
	_, e = f.tx.Exec(ctx, `UPDATE fee_correction SET status=$2,decision_reason=$3,checker_subject=$4,checker_staff=$5,version=version+1 WHERE id=$1`, r.ID, decisionStatus(d), d.DecisionReason, c.Subject, c.Staff)
	return feeStorageError("decide correction", e)
}
func (f *feeTx) listCorrections(ctx context.Context, q a.FeeCorrectionQuery) (any, error) {
	cursor, e := feeCursor(q.Cursor)
	if e != nil {
		return nil, e
	}
	rows, e := f.tx.Query(ctx, correctionSelect+" WHERE ($1::text='' OR status=$1 OR $1='awaiting_replacement' AND "+heldReceipt+" IS NOT NULL) AND c.id<>ALL(coalesce($4::uuid[],'{}')) AND ($2::uuid IS NULL OR id<$2) ORDER BY id DESC LIMIT $3", q.Status, optionalFeeID(cursor), q.Limit+1, f.hidden.corrections)
	if e != nil {
		return nil, feeStorageError("list corrections", e)
	}
	defer rows.Close()
	page := a.FeeCorrectionPage{CountPending: len(f.hidden.corrections) > 0, Items: []a.FeeCorrection{}}
	var students []*value.ID
	for rows.Next() {
		r, err := scanCorrection(rows)
		if err != nil {
			return nil, err
		}
		if f.page(r.ID, q.Limit, &page.NextCursor) {
			break
		}
		page.Items = append(page.Items, r.FeeCorrection)
		students = append(students, r.student)
	}
	rows.Close()
	if e = rows.Err(); e != nil {
		return nil, feeStorageError("list corrections", e)
	}
	return page, f.nameCorrections(ctx, page.Items, students)
}
func (f *feeTx) proposeCorrection(ctx context.Context, in a.FeeCorrectionCreate) error {
	var r correctionRecord
	var e error
	c := f.c
	var invoice, payment, session, contribution *value.ID
	switch in.Kind {
	case "invoice_credit":
		if in.Amount == nil || *in.Amount < 1 || !slices.Contains([]string{"billing_error", "authorised_relief", "pupil_withdrawn"}, in.Reason) {
			return a.FeeAllocationInvalid
		}
		invoice = &in.TargetID
	case "payment_reversal":
		if in.Amount != nil || !slices.Contains([]string{"wrong_allocation", "billing_error", "wrong_custody", "duplicate_record"}, in.Reason) {
			return a.FeeConflict
		}
		payment = &in.TargetID
	case "payment_session_reversal", "contribution_reversal":
		if in.Amount != nil || in.Reason != "wrong_custody" && in.Reason != "duplicate_record" {
			return a.FeeConflict
		}
		if in.Kind == "payment_session_reversal" {
			session = &in.TargetID
		} else {
			contribution = &in.TargetID
		}
	default:
		return a.FeeConflict
	}
	r.FeeCorrection = a.FeeCorrection{ID: value.NewID(), Kind: in.Kind, TargetID: in.TargetID, Amount: in.Amount, Reason: in.Reason, EvidenceReference: in.EvidenceReference}
	f.c.Target = r.ID
	if e = f.adjust(ctx, r, false); e != nil {
		return e
	}
	_, e = f.tx.Exec(ctx, `INSERT INTO fee_correction(id,kind,invoice_id,payment_id,session_id,contribution_id,amount,reason,evidence_reference,maker_subject,maker_staff,status)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,'proposed')`, r.ID, in.Kind, invoice, payment, session, contribution, in.Amount, in.Reason, in.EvidenceReference, c.Subject, c.Staff)
	return feeStorageError("propose correction", e)
}
func (f *feeTx) adjust(ctx context.Context, r correctionRecord, apply bool) error {
	day, e := f.book().OpenDayShared(ctx, f.tx)
	if e != nil {
		return e
	}
	var amount value.Rupiah
	if r.Kind == "invoice_credit" {
		amount = *r.Amount
		if e = f.credit(ctx, r, day, apply); e != nil {
			return e
		}
	} else {
		var ids []value.ID
		if r.Kind == "payment_session_reversal" {
			e = f.tx.QueryRow(ctx, `SELECT ARRAY(SELECT p.id FROM fee_payment p WHERE p.session_id=$1 AND NOT EXISTS(SELECT 1 FROM fee_adjustment x WHERE x.original_journal_id=p.journal_id) ORDER BY p.id)`, r.TargetID).Scan(&ids)
			if e != nil {
				return feeStorageError("adjust", e)
			}
			if len(ids) == 0 {
				return a.FeeConflict
			}
		} else {
			ids = []value.ID{r.TargetID}
		}
		for _, id := range ids {
			n, err := f.undo(ctx, r, id, day, apply)
			if err != nil {
				return err
			}
			amount += n
		}
	}
	if !apply {
		return nil
	}
	var receipt value.ID
	e = f.tx.QueryRow(ctx, "SELECT r.id FROM fee_receipt r JOIN fee_adjustment x ON x.id=r.adjustment_id WHERE x.correction_id=$1 ORDER BY r.id LIMIT 1", r.ID).Scan(&receipt)
	if e != nil {
		return feeStorageError("adjust", e)
	}
	scope, _ := tenancy.From(ctx)
	return f.publish(ctx, f.tx, "finance.fee_correction_applied", map[string]any{"unit_id": scope.Unit, "correction_id": r.ID, "target_id": r.TargetID, "receipt_id": receipt, "posted_on": day, "kind": r.Kind, "amount": amount})
}
func (f *feeTx) credit(ctx context.Context, r correctionRecord, day value.Date, apply bool) error {
	i, err := scanInvoice(f.tx.QueryRow(ctx, invoiceSelect+" WHERE i.id=$1 FOR UPDATE OF b", r.TargetID), day)
	if err != nil {
		return feeStorageError("credit", err)
	}
	amount := *r.Amount
	if amount > i.Balance || r.Reason == "pupil_withdrawn" && !i.EarlyIssued {
		return a.FeeAllocationInvalid
	}
	if f.Basis == nil {
		return a.FeeDependency
	}
	child, err := f.Basis.Child(ctx, f.tx, i.StudentID, i.SchoolYearID, f.today)
	if err != nil {
		return err
	}
	if !child.Permitted || r.Reason == "pupil_withdrawn" && child.Active {
		return a.FeeConflict
	}
	if err = f.fitsHeldMoney(ctx, i.StudentID, amount, nil); err != nil || !apply {
		return err
	}
	return f.postCredit(ctx, r, day, i, amount)
}
func (f *feeTx) postCredit(ctx context.Context, r correctionRecord, day value.Date, i a.FeeInvoice, amount value.Rupiah) error {
	b := f.book()
	kind := ledger.KindFeeIncome
	if i.Kind == "opening_arrear" {
		kind = ledger.KindOpeningBalance
	}
	offset, err := b.EnsureAccount(ctx, f.tx, ledger.AccountSpec{Kind: kind, Holder: ledger.HolderUnit})
	if err != nil {
		return err
	}
	ar, err := b.EnsureAccount(ctx, f.tx, ledger.AccountSpec{Kind: ledger.KindFeeReceivable, Holder: ledger.HolderStudent, HolderID: i.StudentID})
	if err != nil {
		return err
	}
	j, err := b.Post(ctx, f.tx, ledger.Journal{Source: ledger.SourceInvoiceReduction, SourceRef: r.ID, On: day, RecordedBy: f.c.Staff, Postings: []ledger.Posting{{Account: offset, Amount: amount}, {Account: ar, Amount: -amount}}})
	if err != nil {
		return err
	}
	if _, err = f.tx.Exec(ctx, `UPDATE fee_invoice_balance SET balance=balance-$2,credit_amount=credit_amount+$2,version=version+1 WHERE invoice_id=$1`, i.ID, amount); err != nil {
		return feeStorageError("post credit", err)
	}
	if err = f.note(ctx, r, day, nil, j, amount, &i.StudentID, nil, &i.ID); err != nil {
		return err
	}
	return nil
}

// takenMoney is money a receipt was written for, as far as taking it back needs to know.
type takenMoney struct {
	journal, slip, custody value.ID
	student, session       *value.ID
	amount                 value.Rupiah
	channel                string
}

// taken finds the money a correction takes back, unless it was taken back before.
func (f *feeTx) taken(ctx context.Context, kind string, id value.ID) (takenMoney, error) {
	sql := `SELECT p.journal_id,p.amount,p.student_id,p.session_id,p.channel,r.id,p.custody_account_id FROM fee_payment p JOIN fee_receipt r ON r.payment_id=p.id WHERE p.id=$1 AND p.origin='counter' AND NOT EXISTS(SELECT 1 FROM fee_adjustment x WHERE x.original_journal_id=p.journal_id)`
	if kind == "contribution_reversal" {
		sql = `SELECT p.journal_id,p.amount,NULL::uuid,NULL::uuid,p.channel,r.id,p.custody_account_id FROM fee_contribution p JOIN fee_receipt r ON r.contribution_id=p.id WHERE p.id=$1 AND NOT EXISTS(SELECT 1 FROM fee_adjustment x WHERE x.original_journal_id=p.journal_id)`
	}
	var t takenMoney
	err := f.tx.QueryRow(ctx, sql, id).Scan(&t.journal, &t.amount, &t.student, &t.session, &t.channel, &t.slip, &t.custody)
	if errors.Is(err, pgx.ErrNoRows) {
		return t, a.FeeConflict
	}
	if err != nil {
		return t, feeStorageError("find the money taken", err)
	}
	return t, nil
}

func (f *feeTx) undo(ctx context.Context, r correctionRecord, id value.ID, day value.Date, apply bool) (value.Rupiah, error) {
	t, err := f.taken(ctx, r.Kind, id)
	if err != nil {
		return 0, err
	}
	if t.session != nil && t.channel == "bank_transfer" && r.Kind != "payment_session_reversal" && (r.Reason == "duplicate_record" || r.Reason == "wrong_custody") {
		return 0, a.FeeError("session-reversal-required")
	}
	if !apply {
		return t.amount, nil
	}
	if t.student != nil {
		if err = f.owedAgain(ctx, id); err != nil {
			return 0, err
		}
	}
	if reallocates(r.Reason) {
		if err = f.reallocate(ctx, r.ID, t.custody, t.amount, day); err != nil {
			return 0, err
		}
	}
	j, err := f.book().Reverse(ctx, f.tx, t.journal, "Fee correction "+r.Reason, day, ledger.Approval{CorrectionID: r.ID, RequestedBy: r.staff, ApprovedBy: f.c.Staff})
	var short *ledger.InsufficientBalanceError
	if errors.As(err, &short) {
		return 0, a.FeeCashMoved
	}
	if err != nil {
		return 0, err
	}
	if err = f.coversHandover(ctx, t.custody); err != nil {
		return 0, err
	}
	return t.amount, f.note(ctx, r, day, &t.journal, j, t.amount, t.student, &t.slip, nil)
}

// coversHandover refuses to take cash back that waits in a handover: the count could never be booked. The posting just
// made holds the account, so no handover starts in between.
func (f *feeTx) coversHandover(ctx context.Context, custody value.ID) error {
	var short bool
	if err := f.tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM fee_handover h JOIN ledger_account l ON l.id=h.custody_account_id
 WHERE h.custody_account_id=$1 AND h.status IN ('open','disputed') AND l.balance<h.expected_amount)`, custody).Scan(&short); err != nil {
		return feeStorageError("read open handover", err)
	}
	if short {
		return a.FeeCashMoved
	}
	return nil
}

// owedAgain puts what a payment settled back on its bills.
func (f *feeTx) owedAgain(ctx context.Context, payment value.ID) error {
	tag, err := f.tx.Exec(ctx, `UPDATE fee_invoice_balance b SET balance=b.balance+l.amount,paid_amount=b.paid_amount-l.amount,version=b.version+1 FROM fee_payment_allocation l WHERE l.invoice_id=b.invoice_id AND l.payment_id=$1`, payment)
	if err != nil {
		return feeStorageError("undo", err)
	}
	if tag.RowsAffected() == 0 {
		return a.FeeConflict
	}
	return nil
}
func (f *feeTx) note(ctx context.Context, r correctionRecord, day value.Date, original *value.ID, j value.ID, amount value.Rupiah, student, slip, invoice *value.ID) error {
	id := value.NewID()
	_, e := f.tx.Exec(ctx, `INSERT INTO fee_adjustment(id,correction_id,original_journal_id,journal_id,amount,posted_on) VALUES($1,$2,$3,$4,$5,$6)`, id, r.ID, original, j, amount, day)
	if e != nil {
		return feeStorageError("note", e)
	}
	kind := r.Kind
	if kind == "payment_session_reversal" {
		kind = "payment_reversal"
	}
	description := "Pembatalan pembayaran"
	switch kind {
	case "invoice_credit":
		description = "Pengurangan tagihan"
	case "contribution_reversal":
		description = "Pembatalan sumbangan"
	}
	_, e = f.number(ctx, a.FeeReceipt{Kind: kind, StudentID: student, OriginalReceiptID: slip, PostedOn: day.String(), Amount: amount, Lines: []a.FeeReceiptLine{{Description: description, Amount: amount, InvoiceID: invoice}}}, nil, nil, &id)
	return e
}
