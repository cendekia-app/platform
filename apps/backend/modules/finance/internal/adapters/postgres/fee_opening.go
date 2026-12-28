package postgres

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

const duplicateArrear a.FeeError = "opening-arrear-duplicate"

// openingReview is what a treasurer saw. The digest covers all of it, so any later change asks for a new preview.
type openingReview struct {
	Subject, Authority value.ID
	Revision           int32
	Cutoff             string
	Rows               []a.FeeOpeningArrearRowInput
	Status             []string
}

func (f *feeTx) opening(ctx context.Context) (any, error) {
	switch in := f.c.Input.(type) {
	case a.FeeOpeningPreviewCreate:
		return f.previewOpening(ctx, in)
	case a.FeeOpeningBatchCreate:
		return f.proposeOpening(ctx, in)
	case a.FeeOpeningBatchQuery:
		return f.listOpenings(ctx, in)
	case a.FeeDecision:
		return f.decideOpening(ctx, in)
	}
	return nil, a.FeeInvalid
}

// reviewOpening checks every carried-over debt. The unit needs approval for fees and for opening its books.
func (f *feeTx) reviewOpening(ctx context.Context, subject value.ID, cutoff string, rows []a.FeeOpeningArrearRowInput) (openingReview, a.FeeOpeningPreview, error) {
	review := openingReview{Subject: subject, Cutoff: cutoff, Rows: rows}
	out := a.FeeOpeningPreview{CutoffOn: cutoff, Rows: make([]a.FeeOpeningPreviewRow, 0, len(rows))}
	if f.Basis == nil {
		return review, out, a.FeeUnauthorised
	}
	on, e := value.ParseDate(cutoff)
	if e != nil || on.After(f.today) || len(rows) == 0 || len(rows) > 200 {
		return review, out, a.FeeInvalid
	}
	rule, e := f.Basis.FeeAuthority(ctx, f.tx, f.today)
	if e != nil {
		return review, out, e
	}
	review.Authority, review.Revision = rule.AuthorityRecordID, rule.Revision
	seen := map[string]bool{}
	allowed := false
	out.Ready = true
	for _, row := range rows {
		status, err := f.arrearStatus(ctx, rule, cutoff, row, seen)
		if err != nil {
			return review, out, err
		}
		allowed = allowed || status != "kind_not_authorised"
		if status == "valid" {
			out.TotalAmount += row.Amount
		} else {
			out.Ready = false
		}
		review.Status = append(review.Status, status)
		out.Rows = append(out.Rows, a.FeeOpeningPreviewRow{StudentID: row.StudentID, LegacyReference: row.LegacyReference, RowStatus: status, Amount: row.Amount})
	}
	if !allowed {
		return review, out, a.FeeUnauthorised
	}
	return review, out, nil
}

func (f *feeTx) arrearStatus(ctx context.Context, rule org.FeeAuthority, cutoff string, row a.FeeOpeningArrearRowInput, seen map[string]bool) (string, error) {
	switch e := a.CheckFeeRule(rule, f.today, row.UnderlyingKind, true, true); {
	case errors.Is(e, a.FeeUnauthorised):
		return "kind_not_authorised", nil
	case e != nil:
		return "", e
	}
	if !owedBy(row, cutoff) {
		return "invalid_date", nil
	}
	child, e := f.Basis.Child(ctx, f.tx, row.StudentID, row.SchoolYearID, f.today)
	if errors.Is(e, a.FeeNotFound) {
		return "not_found", nil
	}
	if e != nil {
		return "", e
	}
	if !child.Permitted {
		return "processing_refused", nil
	}
	key := row.StudentID.String() + "/" + strings.ToUpper(row.LegacyReference) // "L-1" and "l-1" name one debt
	var recorded bool
	if e = f.tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM fee_invoice WHERE student_id=$1 AND upper(legacy_reference)=upper($2))`, row.StudentID, row.LegacyReference).Scan(&recorded); e != nil {
		return "", feeStorageError("arrear status", e)
	}
	if recorded || seen[key] {
		return "duplicate_reference", nil
	}
	seen[key] = true
	return "valid", nil
}

func owedBy(row a.FeeOpeningArrearRowInput, cutoff string) bool {
	due, e := value.ParseDate(row.OriginalDueOn)
	return e == nil && due.String() <= cutoff && row.Amount > 0
}

func openingDigest(r openingReview) ([]byte, error) {
	raw, e := json.Marshal(r)
	if e != nil {
		return nil, feeStorageError("opening digest", e)
	}
	digest := sha256.Sum256(raw)
	return digest[:], nil
}

func (f *feeTx) previewOpening(ctx context.Context, in a.FeeOpeningPreviewCreate) (any, error) {
	review, out, e := f.reviewOpening(ctx, f.c.Subject, in.CutoffOn, in.Rows)
	if e != nil {
		return nil, e
	}
	digest, e := openingDigest(review)
	if e != nil {
		return nil, e
	}
	out.PreviewID = value.NewID()
	out.PreviewDigest = base64.RawURLEncoding.EncodeToString(digest)
	out.ExpiresAt = f.clock.Now().Add(15 * time.Minute)
	f.c.Target = out.PreviewID
	_, e = f.tx.Exec(ctx, `INSERT INTO fee_preview(id,subject,kind,selection,snapshot,digest,expires_at) VALUES($1,$2,'opening_arrear',$3,$4,$5,$6)`, out.PreviewID, f.c.Subject, in, review, digest, out.ExpiresAt)
	return out, feeStorageError("preview opening", e)
}

// refusedOpening names the first reason a batch cannot stand.
func refusedOpening(p a.FeeOpeningPreview) error {
	for _, row := range p.Rows {
		switch row.RowStatus {
		case "valid":
		case "duplicate_reference":
			return duplicateArrear
		case "processing_refused":
			return a.FeeError("child-processing-refused")
		case "kind_not_authorised":
			return a.FeeUnauthorised
		default:
			return a.FeeInvalid
		}
	}
	return nil
}

func (f *feeTx) proposeOpening(ctx context.Context, in a.FeeOpeningBatchCreate) (any, error) {
	var old []byte
	e := f.tx.QueryRow(ctx, `SELECT digest FROM fee_preview WHERE id=$1 AND subject=$2 AND kind='opening_arrear' AND consumed_at IS NULL AND expires_at>$3 FOR UPDATE`, in.PreviewID, f.c.Subject, f.clock.Now()).Scan(&old)
	if errors.Is(e, pgx.ErrNoRows) || e == nil && base64.RawURLEncoding.EncodeToString(old) != in.PreviewDigest {
		return nil, stalePreview
	}
	if e != nil {
		return nil, feeStorageError("propose opening", e)
	}
	review, checked, e := f.reviewOpening(ctx, f.c.Subject, in.CutoffOn, in.Rows)
	if e != nil {
		return nil, e
	}
	digest, e := openingDigest(review)
	if e != nil {
		return nil, e
	}
	if e = refusedOpening(checked); e != nil {
		return nil, e
	}
	if !bytes.Equal(digest, old) {
		return nil, stalePreview
	}
	id := value.NewID()
	f.c.Target = id
	if _, e = f.tx.Exec(ctx, `INSERT INTO fee_opening_arrear_batch(id,preview_id,cutoff_on,total_amount,evidence_reference,maker_subject,maker_staff,status,authority_record_id,authority_revision)
 VALUES($1,$2,$3::text::date,$4,$5,$6,$7,'proposed',$8,$9)`, id, in.PreviewID, in.CutoffOn, checked.TotalAmount, in.EvidenceReference, f.c.Subject, f.c.Staff, review.Authority, review.Revision); e != nil {
		return nil, feeStorageError("propose opening", e)
	}
	for _, row := range in.Rows {
		if _, e = f.tx.Exec(ctx, `INSERT INTO fee_opening_arrear_line(id,batch_id,student_id,school_year_id,underlying_kind,label,legacy_reference,original_due_on,amount)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8::text::date,$9)`, value.NewID(), id, row.StudentID, row.SchoolYearID, row.UnderlyingKind, row.Label, row.LegacyReference, row.OriginalDueOn, row.Amount); e != nil {
			return nil, feeStorageError("propose opening", e)
		}
	}
	if _, e = f.tx.Exec(ctx, `UPDATE fee_preview SET consumed_at=$2 WHERE id=$1`, in.PreviewID, f.clock.Now()); e != nil {
		return nil, feeStorageError("propose opening", e)
	}
	return f.openingBatch(ctx, id)
}

const openingSelect = `SELECT b.id,b.cutoff_on::text,b.evidence_reference,(SELECT count(*) FROM fee_opening_arrear_line l WHERE l.batch_id=b.id)::int,b.total_amount,b.status,b.decision_reason,
 (SELECT min(i.posted_on)::text FROM fee_invoice i WHERE i.opening_batch_id=b.id),b.version,b.created_at FROM fee_opening_arrear_batch b`

func scanOpening(row pgx.Row) (a.FeeOpeningBatch, error) {
	var b a.FeeOpeningBatch
	e := row.Scan(&b.ID, &b.CutoffOn, &b.EvidenceReference, &b.RowCount, &b.TotalAmount, &b.Status, &b.DecisionReason, &b.PostedOn, &b.Version, &b.CreatedAt)
	return b, feeStorageError("scan opening", e)
}

func (f *feeTx) listOpenings(ctx context.Context, q a.FeeOpeningBatchQuery) (any, error) {
	cursor, e := feeCursor(q.Cursor)
	if e != nil {
		return nil, e
	}
	rows, e := f.tx.Query(ctx, openingSelect+` WHERE ($1::text='' OR b.status=$1) AND ($2::uuid IS NULL OR b.id<$2) ORDER BY b.id DESC LIMIT $3`, q.Status, optionalFeeID(cursor), q.Limit+1)
	if e != nil {
		return nil, feeStorageError("list openings", e)
	}
	defer rows.Close()
	page := a.FeeOpeningBatchPage{Items: []a.FeeOpeningBatch{}}
	for rows.Next() {
		b, err := scanOpening(rows)
		if err != nil {
			return nil, err
		}
		if f.page(b.ID, q.Limit, &page.NextCursor) {
			break
		}
		page.Items = append(page.Items, b)
	}
	rows.Close()
	if e = rows.Err(); e != nil {
		return nil, feeStorageError("list openings", e)
	}
	return page, f.fillOpenings(ctx, page.Items)
}

func (f *feeTx) openingBatch(ctx context.Context, id value.ID) (any, error) {
	b, e := scanOpening(f.tx.QueryRow(ctx, openingSelect+" WHERE b.id=$1", id))
	if e != nil {
		return nil, e
	}
	out := []a.FeeOpeningBatch{b}
	e = f.fillOpenings(ctx, out)
	return out[0], e
}

// fillOpenings adds each batch's debts, naming only the pupils whose data may be used.
func (f *feeTx) fillOpenings(ctx context.Context, batches []a.FeeOpeningBatch) error {
	at := map[value.ID]int{}
	ids := make([]value.ID, len(batches))
	for i, b := range batches {
		at[b.ID], ids[i] = i, b.ID
		batches[i].Rows = []a.FeeOpeningBatchRow{}
	}
	rows, e := f.tx.Query(ctx, `SELECT batch_id,student_id,underlying_kind,label,legacy_reference,original_due_on::text,amount FROM fee_opening_arrear_line WHERE batch_id=ANY($1) ORDER BY id`, ids)
	if e != nil {
		return feeStorageError("fill openings", e)
	}
	defer rows.Close()
	var students []value.ID
	type place struct{ batch, row int }
	var places []place
	for rows.Next() {
		var batch, student value.ID
		var r a.FeeOpeningBatchRow
		if e = rows.Scan(&batch, &student, &r.UnderlyingKind, &r.Label, &r.LegacyReference, &r.OriginalDueOn, &r.Amount); e != nil {
			return feeStorageError("fill openings", e)
		}
		b := &batches[at[batch]]
		places = append(places, place{at[batch], len(b.Rows)})
		students = append(students, student)
		b.Rows = append(b.Rows, r)
	}
	rows.Close()
	if e = rows.Err(); e != nil {
		return feeStorageError("fill openings", e)
	}
	names, e := f.pupilNames(ctx, students)
	for i, p := range places {
		if name := names[students[i]]; name != "" {
			batches[p.batch].Rows[p.row].StudentDisplay = &name
		}
	}
	return e
}

func (f *feeTx) decideOpening(ctx context.Context, d a.FeeDecision) (any, error) {
	var subject, staff value.ID
	var status, cutoff string
	var version int32
	if e := f.tx.QueryRow(ctx, `SELECT maker_subject,maker_staff,status,cutoff_on::text,version FROM fee_opening_arrear_batch WHERE id=$1 FOR UPDATE`, f.c.Target).Scan(&subject, &staff, &status, &cutoff, &version); e != nil {
		return nil, feeStorageError("decide opening", e)
	}
	if subject == f.c.Subject || staff == f.c.Staff {
		return nil, a.FeeMaker
	}
	if version != f.c.Version {
		return nil, a.FeeVersion
	}
	if status != "proposed" || d.Decision != "approve" && d.Decision != "reject" {
		return nil, a.FeeConflict
	}
	if d.Decision == "approve" {
		if e := f.postOpening(ctx, subject, cutoff); e != nil {
			return nil, e
		}
	}
	if _, e := f.tx.Exec(ctx, `UPDATE fee_opening_arrear_batch SET status=$2,decision_reason=$3,checker_subject=$4,checker_staff=$5,version=version+1 WHERE id=$1`, f.c.Target, decisionStatus(d), d.DecisionReason, f.c.Subject, f.c.Staff); e != nil {
		return nil, feeStorageError("decide opening", e)
	}
	return f.openingBatch(ctx, f.c.Target)
}

type openingLine struct {
	ID value.ID
	a.FeeOpeningArrearRowInput
}

// postOpening checks the batch once more and turns each line into a bill set against the opening balance, never income.
func (f *feeTx) postOpening(ctx context.Context, maker value.ID, cutoff string) error {
	rows, e := f.tx.Query(ctx, `SELECT id,student_id,school_year_id,underlying_kind,label,legacy_reference,original_due_on::text,amount FROM fee_opening_arrear_line WHERE batch_id=$1 ORDER BY id`, f.c.Target)
	if e != nil {
		return feeStorageError("post opening", e)
	}
	lines, e := pgx.CollectRows(rows, func(row pgx.CollectableRow) (openingLine, error) {
		var l openingLine
		err := row.Scan(&l.ID, &l.StudentID, &l.SchoolYearID, &l.UnderlyingKind, &l.Label, &l.LegacyReference, &l.OriginalDueOn, &l.Amount)
		return l, feeStorageError("scan opening line", err)
	})
	if e != nil {
		return feeStorageError("post opening", e)
	}
	inputs := make([]a.FeeOpeningArrearRowInput, len(lines))
	for i, l := range lines {
		inputs[i] = l.FeeOpeningArrearRowInput
	}
	review, checked, e := f.reviewOpening(ctx, maker, cutoff, inputs)
	if e != nil {
		return e
	}
	if e = refusedOpening(checked); e != nil {
		return e
	}
	posted, e := f.book().OpenDayShared(ctx, f.tx)
	if e != nil {
		return e
	}
	for _, l := range lines {
		if e = f.insertArrear(ctx, l, review, posted); e != nil {
			return e
		}
	}
	return nil
}

func (f *feeTx) insertArrear(ctx context.Context, l openingLine, review openingReview, posted value.Date) error {
	id := value.NewID()
	b := f.book()
	ar, e := b.EnsureAccount(ctx, f.tx, ledger.AccountSpec{Kind: ledger.KindFeeReceivable, Holder: ledger.HolderStudent, HolderID: l.StudentID})
	if e != nil {
		return e
	}
	opening, e := b.EnsureAccount(ctx, f.tx, ledger.AccountSpec{Kind: ledger.KindOpeningBalance, Holder: ledger.HolderUnit})
	if e != nil {
		return e
	}
	journal, e := b.Post(ctx, f.tx, ledger.Journal{Source: ledger.SourceFeeOpeningArrear, SourceRef: id, On: posted, RecordedBy: f.c.Staff, Postings: []ledger.Posting{{Account: ar, Amount: l.Amount}, {Account: opening, Amount: -l.Amount}}})
	if e != nil {
		return e
	}
	if _, e = f.tx.Exec(ctx, `INSERT INTO fee_invoice(id,student_id,school_year_id,opening_batch_id,legacy_reference,fee_code,kind,title,occurrence,eligible_on,issued_on,posted_on,due_on,early_issued,gross_amount,relief_amount,journal_id,authority_record_id,authority_revision)
 VALUES($1,$2,$3,$4,$5,$6,'opening_arrear',$7,'once',$8::text::date,$9,$10,$8::text::date,false,$11,0,$12,$13,$14)`, id, l.StudentID, l.SchoolYearID, f.c.Target, l.LegacyReference, l.UnderlyingKind, l.Label, l.OriginalDueOn, f.today, posted, l.Amount, journal, review.Authority, review.Revision); e != nil {
		return feeStorageError("insert arrear", e)
	}
	if _, e = f.tx.Exec(ctx, `INSERT INTO fee_invoice_balance(id,invoice_id,paid_amount,credit_amount,balance) VALUES($1,$1,0,0,$2)`, id, l.Amount); e != nil {
		return feeStorageError("insert arrear", e)
	}
	if _, e = f.tx.Exec(ctx, `UPDATE fee_opening_arrear_line SET invoice_id=$2 WHERE id=$1`, l.ID, id); e != nil {
		return feeStorageError("insert arrear", e)
	}
	scope, _ := tenancy.From(ctx)
	return f.publish(ctx, f.tx, "finance.fee_invoice_issued", map[string]any{"unit_id": scope.Unit, "invoice_id": id, "school_year_id": l.SchoolYearID, "posted_on": posted, "amount": l.Amount, "origin": "opening_arrear"})
}
