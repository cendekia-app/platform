package postgres

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"slices"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

const (
	stalePreview a.FeeError = "preview-stale"
	activeRun    a.FeeError = "bill-run-active"
	runTooLarge  a.FeeError = "bill-run-too-large"
	// chunkPupils is how many pupils one request bills. It holds the unit's fee income account until it commits, so a small
	// chunk keeps a payment or another posting from waiting long (spec 0019 allows 200).
	chunkPupils  = 50
	maxRunPupils = 2000
)

type runChunk struct {
	ID       value.ID
	Students []value.ID
}

func chunksOf(pupils int32) int32 {
	return (pupils + chunkPupils - 1) / chunkPupils
}

// issue starts a run and commits its first chunk. The run rests as paused until each further chunk is resumed, one
// transaction per chunk, so a stopped run never holds locks and never loses what it issued.
func (f *feeTx) issue(ctx context.Context, in a.FeeBillIssue) (any, error) {
	open, e := f.openRun(ctx, in.FeePlanID, in.Occurrence)
	if e != nil {
		return nil, e
	}
	if open != nil {
		return nil, activeRun
	}
	s, review, e := f.reviewed(ctx, in)
	if e != nil {
		return nil, e
	}
	if !review.Ready {
		return nil, stalePreview
	}
	run := a.FeeBillRun{ID: value.NewID(), FeePlanID: in.FeePlanID, Occurrence: in.Occurrence, Status: "paused", TotalChunks: review.ChunkCount, TotalEligibleCount: review.TotalEligibleCount, SkippedCount: skipped(review), PostedOn: s.Posted.String(), Version: 1}
	f.c.Target = run.ID
	_, e = f.tx.Exec(ctx, `INSERT INTO fee_bill_run(id,plan_id,occurrence,preview_id,subject,total_chunks,completed_chunks,status,result) VALUES($1,$2,$3,$4,$5,$6,0,$7,$8)`, run.ID, run.FeePlanID, run.Occurrence, in.PreviewID, f.c.Subject, run.TotalChunks, run.Status, run)
	if e != nil {
		return nil, feeStorageError("issue", e)
	}
	if e = f.planChunks(ctx, run.ID, s.Lines); e != nil {
		return nil, e
	}
	return f.commitNext(ctx, run, in.PreviewID, s)
}

// resume commits the next chunk. Without a new preview the chunk must still match what the treasurer reviewed; with one,
// the new preview replaces every chunk that is not committed yet.
func (f *feeTx) resume(ctx context.Context, in a.FeeBillRunResume) (any, error) {
	var run a.FeeBillRun
	var preview value.ID
	if e := f.tx.QueryRow(ctx, `SELECT result,preview_id FROM fee_bill_run WHERE id=$1 FOR UPDATE`, f.c.Target).Scan(&run, &preview); e != nil {
		return nil, feeStorageError("resume", e)
	}
	if run.Version != f.c.Version {
		return nil, a.FeeVersion
	}
	if run.Status != "paused" {
		return nil, a.FeeConflict
	}
	run.Version++
	if in.PreviewID == nil && in.PreviewDigest == nil {
		s, e := f.sealedChunk(ctx, run, preview)
		if e != nil {
			return nil, e
		}
		return f.commitNext(ctx, run, preview, s)
	}
	if in.PreviewID == nil || in.PreviewDigest == nil {
		return nil, a.FeeInvalid
	}
	s, review, e := f.reviewed(ctx, a.FeeBillIssue{FeePlanID: run.FeePlanID, Occurrence: run.Occurrence, PreviewID: *in.PreviewID, PreviewDigest: *in.PreviewDigest})
	if e != nil {
		return nil, e
	}
	if run.IssuedCount+review.TotalEligibleCount > maxRunPupils {
		return nil, runTooLarge
	}
	run.SkippedCount, e = f.skippedOnResume(ctx, run.ID, review)
	if e != nil {
		return nil, e
	}
	if _, e = f.tx.Exec(ctx, `UPDATE fee_bill_run_chunk SET status='superseded' WHERE run_id=$1 AND status='pending'`, run.ID); e != nil {
		return nil, feeStorageError("resume", e)
	}
	run.TotalChunks = run.CompletedChunks + review.ChunkCount
	run.TotalEligibleCount = run.IssuedCount + review.TotalEligibleCount
	if e = f.planChunks(ctx, run.ID, s.Lines); e != nil {
		return nil, e
	}
	return f.commitNext(ctx, run, *in.PreviewID, s)
}

func skipped(p a.FeeBillPreview) int32 {
	return p.AlreadyBilledCount + p.NotEligibleCount + p.ProcessingRefusedCount
}

// A fresh selection can cover different classes. Exclude only pupils it skips who already have a bill from this run.
func (f *feeTx) skippedOnResume(ctx context.Context, run value.ID, review a.FeeBillPreview) (int32, error) {
	ids := make([]value.ID, 0, skipped(review))
	for _, row := range review.Rows {
		if row.RowStatus != "eligible" {
			ids = append(ids, row.StudentID)
		}
	}
	if len(ids) == 0 {
		return 0, nil
	}
	var issued int32
	err := f.tx.QueryRow(ctx, `SELECT count(*) FROM fee_invoice WHERE run_id=$1 AND student_id=ANY($2)`, run, ids).Scan(&issued)
	if err != nil {
		return 0, feeStorageError("count bills in refreshed selection", err)
	}
	return skipped(review) - issued, nil
}

// openRun finds the unfinished run for one plan and period, if any.
func (f *feeTx) openRun(ctx context.Context, plan value.ID, occurrence string) (*a.FeeBillRun, error) {
	var run a.FeeBillRun
	e := f.tx.QueryRow(ctx, `SELECT result FROM fee_bill_run WHERE plan_id=$1 AND occurrence=$2 AND status IN ('running','paused')`, plan, occurrence).Scan(&run)
	if errors.Is(e, pgx.ErrNoRows) {
		return nil, nil //nolint:nilnil // No unfinished run is a normal answer.
	}
	run.InvoiceIDs = nil
	return &run, feeStorageError("open run", e)
}

// reviewed uses up the caller's preview after proving that nothing it showed has changed.
func (f *feeTx) reviewed(ctx context.Context, in a.FeeBillIssue) (billSnapshot, a.FeeBillPreview, error) {
	var old []byte
	var selection a.FeeBillSelection
	e := f.tx.QueryRow(ctx, `SELECT selection,digest FROM fee_preview WHERE id=$1 AND subject=$2 AND kind='bill_run' AND consumed_at IS NULL AND expires_at>$3 FOR UPDATE`, in.PreviewID, f.c.Subject, f.clock.Now()).Scan(&selection, &old)
	if errors.Is(e, pgx.ErrNoRows) {
		return billSnapshot{}, a.FeeBillPreview{}, stalePreview
	}
	if e != nil {
		return billSnapshot{}, a.FeeBillPreview{}, feeStorageError("reviewed", e)
	}
	if selection.FeePlanID != in.FeePlanID || selection.Occurrence != in.Occurrence || base64.RawURLEncoding.EncodeToString(old) != in.PreviewDigest {
		return billSnapshot{}, a.FeeBillPreview{}, stalePreview
	}
	s, review, e := f.snapshot(ctx, selection, false)
	if e != nil {
		return s, review, e
	}
	digest, e := billDigest(s)
	if e != nil {
		return s, review, e
	}
	if !bytes.Equal(digest, old) {
		return s, review, stalePreview
	}
	_, e = f.tx.Exec(ctx, `UPDATE fee_preview SET consumed_at=$2 WHERE id=$1`, in.PreviewID, f.clock.Now())
	return s, review, feeStorageError("reviewed", e)
}

// sealedChunk rebuilds the next chunk and refuses it when the day, plan, authority or any pupil differs from the preview.
func (f *feeTx) sealedChunk(ctx context.Context, run a.FeeBillRun, preview value.ID) (billSnapshot, error) {
	var sealed billSnapshot
	var selection a.FeeBillSelection
	if e := f.tx.QueryRow(ctx, `SELECT selection,snapshot FROM fee_preview WHERE id=$1`, preview).Scan(&selection, &sealed); e != nil {
		return sealed, feeStorageError("sealed chunk", e)
	}
	chunk, found, e := f.nextChunk(ctx, run.ID)
	if e != nil {
		return sealed, e
	}
	if !found {
		return sealed, a.FeeConflict
	}
	selection.ScopeMode, selection.ClassGroupIDs, selection.StudentIDs = "students", nil, chunk.Students
	now, _, e := f.snapshot(ctx, selection, false)
	if e != nil {
		return now, e
	}
	sealed.Lines = linesOf(sealed.Lines, chunk.Students)
	was, e := billDigest(sealed)
	if e != nil {
		return now, e
	}
	is, e := billDigest(now)
	if e != nil {
		return now, e
	}
	if !bytes.Equal(was, is) {
		return now, stalePreview
	}
	return now, nil
}

func linesOf(lines []billLine, students []value.ID) []billLine {
	out := make([]billLine, 0, len(students))
	for _, line := range lines {
		if slices.Contains(students, line.Student) {
			out = append(out, line)
		}
	}
	return out
}

func (f *feeTx) planChunks(ctx context.Context, run value.ID, lines []billLine) error {
	for part := range slices.Chunk(lines, chunkPupils) {
		ids := make([]value.ID, len(part))
		for i, line := range part {
			ids[i] = line.Student
		}
		if _, e := f.tx.Exec(ctx, `INSERT INTO fee_bill_run_chunk(id,run_id,chunk_index,student_ids,status,billed_amount)
 SELECT $1,$2,coalesce(max(chunk_index),0)+1,$3,'pending',0 FROM fee_bill_run_chunk WHERE run_id=$2`, value.NewID(), run, ids); e != nil {
			return feeStorageError("plan chunks", e)
		}
	}
	return nil
}

func (f *feeTx) nextChunk(ctx context.Context, run value.ID) (runChunk, bool, error) {
	var c runChunk
	e := f.tx.QueryRow(ctx, `SELECT id,student_ids FROM fee_bill_run_chunk WHERE run_id=$1 AND status='pending' ORDER BY chunk_index LIMIT 1`, run).Scan(&c.ID, &c.Students)
	if errors.Is(e, pgx.ErrNoRows) {
		return c, false, nil
	}
	return c, e == nil, feeStorageError("next chunk", e)
}

// commitNext issues the next chunk's bills and closes the run after the last one.
func (f *feeTx) commitNext(ctx context.Context, run a.FeeBillRun, preview value.ID, s billSnapshot) (any, error) {
	chunk, found, e := f.nextChunk(ctx, run.ID)
	if e != nil {
		return nil, e
	}
	if found {
		var billed value.Rupiah
		lines := linesOf(s.Lines, chunk.Students)
		ids, e := f.insertInvoices(ctx, s, lines, &run.ID)
		if e != nil {
			return nil, e
		}
		run.InvoiceIDs = append(run.InvoiceIDs, ids...)
		for _, line := range lines {
			run.IssuedCount++
			billed += s.Term.Amount - line.Reduction
		}
		if _, e = f.tx.Exec(ctx, `UPDATE fee_bill_run_chunk SET status='completed',billed_amount=$2,committed_at=$3 WHERE id=$1`, chunk.ID, billed, f.clock.Now()); e != nil {
			return nil, feeStorageError("commit chunk", e)
		}
		run.BilledAmount += billed
		run.CompletedChunks++
		run.PostedOn = s.Posted.String()
	}
	if run.CompletedChunks == run.TotalChunks {
		run.Status = "completed"
	}
	_, e = f.tx.Exec(ctx, `UPDATE fee_bill_run SET result=$2,status=$3,completed_chunks=$4,total_chunks=$5,version=$6,preview_id=$7 WHERE id=$1`, run.ID, run, run.Status, run.CompletedChunks, run.TotalChunks, run.Version, preview)
	return run, feeStorageError("commit chunk", e)
}
