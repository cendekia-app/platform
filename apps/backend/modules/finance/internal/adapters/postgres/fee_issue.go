package postgres

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

const stalePreview a.FeeError = "preview-stale"

func (f *feeTx) issue(ctx context.Context, in a.FeeBillIssue) (any, error) {
	var old []byte
	var selection a.FeeBillSelection
	e := f.tx.QueryRow(ctx, `SELECT selection,digest FROM fee_preview WHERE id=$1 AND subject=$2 AND kind='bill_run' AND consumed_at IS NULL AND expires_at>$3 FOR UPDATE`, in.PreviewID, f.c.Subject, f.clock.Now()).Scan(&selection, &old)
	if errors.Is(e, pgx.ErrNoRows) {
		return nil, stalePreview
	}
	if e != nil {
		return nil, feeStorageError("issue", e)
	}
	if selection.FeePlanID != in.FeePlanID || selection.Occurrence != in.Occurrence || base64.RawURLEncoding.EncodeToString(old) != in.PreviewDigest {
		return nil, stalePreview
	}
	s, review, e := f.snapshot(ctx, selection, false)
	if e != nil {
		return nil, e
	}
	digest, e := billDigest(s)
	if e != nil {
		return nil, e
	}
	if !review.Ready || !bytes.Equal(digest, old) {
		return nil, stalePreview
	}
	run := a.FeeBillRun{ID: value.NewID(), FeePlanID: in.FeePlanID, Occurrence: in.Occurrence, Status: "completed", TotalChunks: 1, CompletedChunks: 1, TotalEligibleCount: review.TotalEligibleCount, IssuedCount: review.TotalEligibleCount, SkippedCount: review.AlreadyBilledCount + review.NotEligibleCount + review.ProcessingRefusedCount, BilledAmount: review.TotalNetAmount, PostedOn: s.Posted.String(), Version: 1}
	f.c.Target = run.ID
	_, e = f.tx.Exec(ctx, `INSERT INTO fee_bill_run(id,plan_id,occurrence,preview_id,subject,total_chunks,completed_chunks,status,result) VALUES($1,$2,$3,$4,$5,1,1,'completed',$6)`, run.ID, run.FeePlanID, run.Occurrence, in.PreviewID, f.c.Subject, run)
	if e != nil {
		return nil, feeStorageError("issue", e)
	}
	ids := make([]value.ID, len(s.Lines))
	for i, line := range s.Lines {
		ids[i] = line.Student
		id, err := f.insertInvoice(ctx, s, line, &run.ID)
		if err != nil {
			return nil, err
		}
		run.InvoiceIDs = append(run.InvoiceIDs, id)
	}
	_, e = f.tx.Exec(ctx, `INSERT INTO fee_bill_run_chunk(id,run_id,chunk_index,student_ids,status,billed_amount,committed_at) VALUES($1,$2,1,$3,'completed',$4,$5)`, value.NewID(), run.ID, ids, run.BilledAmount, f.clock.Now())
	if e != nil {
		return nil, feeStorageError("issue", e)
	}
	if _, e = f.tx.Exec(ctx, `UPDATE fee_bill_run SET result=$2 WHERE id=$1`, run.ID, run); e != nil {
		return nil, feeStorageError("issue", e)
	}
	_, e = f.tx.Exec(ctx, `UPDATE fee_preview SET consumed_at=$2 WHERE id=$1`, in.PreviewID, f.clock.Now())
	return run, feeStorageError("issue", e)
}
func (f *feeTx) insertInvoice(ctx context.Context, s billSnapshot, line billLine, run *value.ID) (value.ID, error) {
	id := value.NewID()
	net := s.Term.Amount - line.Reduction
	var journal *value.ID
	if net > 0 {
		b := f.book()
		ar, e := b.EnsureAccount(ctx, f.tx, ledger.AccountSpec{Kind: ledger.KindFeeReceivable, Holder: ledger.HolderStudent, HolderID: line.Student})
		if e != nil {
			return id, e
		}
		income, e := b.EnsureAccount(ctx, f.tx, ledger.AccountSpec{Kind: ledger.KindFeeIncome, Holder: ledger.HolderUnit})
		if e != nil {
			return id, e
		}
		j, e := b.Post(ctx, f.tx, ledger.Journal{Source: ledger.SourceFeeInvoice, SourceRef: id, On: s.Posted, RecordedBy: f.c.Staff, Postings: []ledger.Posting{{Account: ar, Amount: net}, {Account: income, Amount: -net}}})
		if e != nil {
			return id, e
		}
		journal = &j
	}
	p := s.Plan
	_, e := f.tx.Exec(ctx, `INSERT INTO fee_invoice(id,student_id,school_year_id,plan_id,run_id,fee_code,kind,title,occurrence,eligible_on,issued_on,posted_on,due_on,early_issued,gross_amount,relief_amount,relief_id,journal_id,authority_record_id,authority_revision)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10::text::date,$11,$12,$13::text::date,$14,$15,$16,$17,$18,$19,$20)`, id, line.Student, p.SchoolYearID, p.ID, run, p.FeeCode, p.Kind, p.BillTitle(s.Term.Code), s.Term.Code, s.Term.EligibilityOn, s.Today, s.Posted, s.Term.DueOn, s.Early, s.Term.Amount, line.Reduction, optionalFeeID(line.Relief), journal, s.Authority, s.Revision)
	if e != nil {
		return id, feeStorageError("insert invoice", e)
	}
	if _, e = f.tx.Exec(ctx, `INSERT INTO fee_invoice_balance(id,invoice_id,paid_amount,credit_amount,balance) VALUES($1,$1,0,0,$2)`, id, net); e != nil {
		return id, feeStorageError("insert invoice", e)
	}
	origin := "plan"
	if s.Early {
		origin = "early_issue"
	}
	return id, f.publish(ctx, f.tx, "finance.fee_invoice_issued", map[string]any{"unit_id": s.Unit, "invoice_id": id, "school_year_id": p.SchoolYearID, "posted_on": s.Posted, "amount": net, "origin": origin})
}
func (f *feeTx) early(ctx context.Context, in a.FeeEarlyIssueCreate) (any, error) {
	if !in.RefundPolicyAcknowledged || len(in.Occurrences) == 0 || len(in.Occurrences) > 12 {
		return nil, a.FeeInvalid
	}
	out := a.FeeEarlyIssueResult{StudentID: in.StudentID, FeePlanID: in.FeePlanID}
	f.c.Target = in.FeePlanID
	for _, key := range in.Occurrences {
		s, review, e := f.snapshot(ctx, a.FeeBillSelection{FeePlanID: in.FeePlanID, Occurrence: key, ScopeMode: "students", StudentIDs: []value.ID{in.StudentID}}, true)
		if e != nil {
			return nil, e
		}
		if !review.Ready {
			return nil, a.FeeError("early-issue-not-allowed")
		}
		id, e := f.insertInvoice(ctx, s, s.Lines[0], nil)
		if e != nil {
			return nil, e
		}
		out.PostedOn = s.Posted.String()
		out.InvoiceIDs = append(out.InvoiceIDs, id)
		out.BilledAmount += review.TotalNetAmount
	}
	return out, nil
}
