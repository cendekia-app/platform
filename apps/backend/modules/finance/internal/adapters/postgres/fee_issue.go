package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

// insertInvoices posts and writes one bill per line, in order. A bill that relief brings to zero moves no money and has no journal.
func (f *feeTx) insertInvoices(ctx context.Context, s billSnapshot, lines []billLine, run *value.ID) ([]value.ID, error) {
	ids := make([]value.ID, len(lines))
	for i := range lines {
		ids[i] = value.NewID()
	}
	journals, e := f.postInvoices(ctx, s, lines, ids)
	if e != nil {
		return nil, e
	}
	rows := &pgx.Batch{}
	for i, line := range lines {
		if e := f.queueInvoice(rows, s, line, ids[i], run, journals[ids[i]]); e != nil {
			return nil, e
		}
	}
	return ids, feeStorageError("insert invoices", f.tx.SendBatch(ctx, rows).Close())
}

// postInvoices records what each pupil owes and returns the journal of each bill that is not zero.
func (f *feeTx) postInvoices(ctx context.Context, s billSnapshot, lines []billLine, ids []value.ID) (map[value.ID]*value.ID, error) {
	var owing []value.ID
	for _, line := range lines {
		if s.Term.Amount > line.Reduction {
			owing = append(owing, line.Student)
		}
	}
	out := make(map[value.ID]*value.ID, len(owing))
	if len(owing) == 0 {
		return out, nil
	}
	b := f.book()
	income, e := b.EnsureAccount(ctx, f.tx, ledger.AccountSpec{Kind: ledger.KindFeeIncome, Holder: ledger.HolderUnit})
	if e != nil {
		return nil, e
	}
	receivable, e := b.EnsureAccounts(ctx, f.tx, ledger.KindFeeReceivable, ledger.HolderStudent, owing)
	if e != nil {
		return nil, e
	}
	journals := make([]ledger.Journal, 0, len(owing))
	for i, line := range lines {
		if net := s.Term.Amount - line.Reduction; net > 0 {
			journals = append(journals, ledger.Journal{Source: ledger.SourceFeeInvoice, SourceRef: ids[i], On: s.Posted, RecordedBy: f.c.Staff, Postings: []ledger.Posting{{Account: receivable[line.Student], Amount: net}, {Account: income, Amount: -net}}})
		}
	}
	posted, e := b.PostAll(ctx, f.tx, journals)
	if e != nil {
		return nil, e
	}
	for i, j := range journals {
		out[j.SourceRef] = &posted[i]
	}
	return out, nil
}

func (f *feeTx) queueInvoice(rows *pgx.Batch, s billSnapshot, line billLine, id value.ID, run, journal *value.ID) error {
	net := s.Term.Amount - line.Reduction
	p := s.Plan
	rows.Queue(`INSERT INTO fee_invoice(id,student_id,school_year_id,plan_id,run_id,fee_code,kind,title,occurrence,eligible_on,issued_on,posted_on,due_on,early_issued,gross_amount,relief_amount,relief_id,journal_id,authority_record_id,authority_revision)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10::text::date,$11,$12,$13::text::date,$14,$15,$16,$17,$18,$19,$20)`, id, line.Student, p.SchoolYearID, p.ID, run, p.FeeCode, p.Kind, p.BillTitle(s.Term.Code), s.Term.Code, s.Term.EligibilityOn, s.Today, s.Posted, s.Term.DueOn, s.Early, s.Term.Amount, line.Reduction, optionalFeeID(line.Relief), journal, s.Authority, s.Revision)
	rows.Queue(`INSERT INTO fee_invoice_balance(id,invoice_id,paid_amount,credit_amount,balance) VALUES($1,$1,0,0,$2)`, id, net)
	origin := "plan"
	if s.Early {
		origin = "early_issue"
	}
	issued, e := event.New("finance.fee_invoice_issued", s.Unit, f.clock.Now(), map[string]any{"unit_id": s.Unit, "invoice_id": id, "school_year_id": p.SchoolYearID, "posted_on": s.Posted, "amount": net, "origin": origin})
	if e != nil {
		return e
	}
	event.Queue(rows, "finance", issued)
	return nil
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
		ids, e := f.insertInvoices(ctx, s, s.Lines[:1], nil)
		if e != nil {
			return nil, e
		}
		out.PostedOn = s.Posted.String()
		out.InvoiceIDs = append(out.InvoiceIDs, ids...)
		out.BilledAmount += review.TotalNetAmount
	}
	return out, nil
}
