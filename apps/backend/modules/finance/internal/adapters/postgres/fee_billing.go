package postgres

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

type billLine struct {
	Student, Relief    value.ID
	Placement, Current FeePupil
	Reduction          value.Rupiah
	ReliefVersion      int32
}
type billSnapshot struct {
	Plan                     a.FeePlan
	Year                     a.FeeYear
	Term                     a.FeeInstallmentTerm
	Today, Posted            value.Date
	Authority, Subject, Unit value.ID
	Revision                 int32
	Lines                    []billLine
	Early                    bool
}
type cohortReader interface {
	Cohort(context.Context, pgx.Tx, value.ID, []value.ID, value.Date) ([]value.ID, error)
}

func (f *feeTx) snapshot(ctx context.Context, in a.FeeBillSelection, early bool) (billSnapshot, a.FeeBillPreview, error) {
	var snap billSnapshot
	out := a.FeeBillPreview{Rows: []a.FeeBillPreviewRow{}}
	p, e := f.loadPlan(ctx, in.FeePlanID)
	if e != nil {
		return snap, out, e
	}
	if p.Status != "published" {
		return snap, out, a.FeeConflict
	}
	posted, e := f.book().OpenDayShared(ctx, f.tx)
	if e != nil {
		return snap, out, e
	}
	rule, e := f.rule(ctx, p.Kind, posted, false, false)
	if e != nil {
		return snap, out, e
	}
	y, e := f.Basis.Year(ctx, f.tx, p.SchoolYearID)
	if e != nil {
		return snap, out, e
	}

	t, e := f.billingTerm(p, y, in, early, posted)
	if e != nil {
		return snap, out, e
	}
	out.EligibleOn, out.DueOn = t.EligibilityOn, t.DueOn
	eligible, e := value.ParseDate(t.EligibilityOn)
	if e != nil {
		return snap, out, e
	}
	if early {
		eligible = f.today
	}
	ids, e := f.candidates(ctx, p, in, eligible)
	if e != nil {
		return snap, out, e
	}
	scope, _ := tenancy.From(ctx)
	snap = billSnapshot{Plan: p.FeePlan, Term: t, Year: y, Today: f.today, Posted: posted, Unit: scope.Unit, Subject: f.c.Subject, Authority: rule.AuthorityRecordID, Revision: rule.Revision, Early: early}
	return f.evaluate(ctx, p, snap, out, ids, eligible)
}
func (f *feeTx) billingTerm(p planRecord, y a.FeeYear, in a.FeeBillSelection, early bool, posted value.Date) (a.FeeInstallmentTerm, error) {
	dates, e := a.FeeDates(p.FeePlan, y)
	t, ok := dates[in.Occurrence]
	if e != nil || !ok || y.Status != "active" || early != (t.EligibilityOn > f.today.String()) {
		return t, a.FeeInvalid
	}
	if early && p.Kind != "spp" && len(p.Schedule.Installments) == 0 {
		return t, a.FeeError("early-issue-not-allowed")
	}
	earliest := max(f.today.String(), posted.String())
	if early {
		// An early bill keeps its scheduled date, so no family is reminded ahead of time.
		if t.DueOn < earliest {
			return t, a.FeeDueEarly
		}
		return t, nil
	}
	t.DueOn, e = a.BillDueOn(in.DueOn, t.DueOn, earliest, y.End)
	return t, e
}
func (f *feeTx) candidates(ctx context.Context, p planRecord, in a.FeeBillSelection, eligible value.Date) ([]value.ID, error) {
	var e error
	ids := slices.Clone(in.StudentIDs)
	switch in.ScopeMode {
	case "students":
		if len(ids) == 0 || len(in.ClassGroupIDs) > 0 {
			return nil, a.FeeInvalid
		}
	case "class_groups", "plan_eligible":
		if len(ids) > 0 || (in.ScopeMode == "class_groups") != (len(in.ClassGroupIDs) > 0) {
			return nil, a.FeeInvalid
		}
		source, ok := f.Basis.(cohortReader)
		if !ok {
			return nil, a.FeeDependency
		}
		ids, e = source.Cohort(ctx, f.tx, p.SchoolYearID, in.ClassGroupIDs, eligible)
		if e != nil {
			return nil, e
		}
	default:
		return nil, a.FeeInvalid
	}
	if len(ids) > maxRunPupils {
		return nil, a.FeeDependency
	}
	slices.SortFunc(ids, func(x, y value.ID) int { return bytes.Compare(x[:], y[:]) })
	return ids, nil
}
func (f *feeTx) evaluate(ctx context.Context, p planRecord, snap billSnapshot, out a.FeeBillPreview, ids []value.ID, eligible value.Date) (billSnapshot, a.FeeBillPreview, error) {
	t := snap.Term
	for i, id := range ids {
		if id == (value.ID{}) || i > 0 && id == ids[i-1] {
			return snap, out, a.FeeInvalid
		}
		line, status, err := f.billable(ctx, p, id, t, eligible)
		if err != nil {
			return snap, out, err
		}
		row := a.FeeBillPreviewRow{StudentID: id, RowStatus: status}
		switch status {
		case "processing_refused":
			out.ProcessingRefusedCount++
		case "already_billed":
			out.AlreadyBilledCount++
		case "not_eligible":
			out.NotEligibleCount++
		case "eligible":
			net := t.Amount - line.Reduction
			late := !line.Placement.Active && p.Kind == "spp"
			row.LateJoiner = &late
			row.GrossAmount = &t.Amount
			row.ReliefAmount = &line.Reduction
			row.NetAmount = &net
			snap.Lines = append(snap.Lines, line)
			out.TotalEligibleCount++
			out.TotalNetAmount += net
		}
		out.Rows = append(out.Rows, row)
	}
	if err := f.nameRows(ctx, out.Rows, ids); err != nil {
		return snap, out, err
	}
	out.Ready = len(snap.Lines) > 0
	if out.Ready {
		out.ChunkCount = chunksOf(out.TotalEligibleCount)
	}
	return snap, out, nil
}

// nameRows names the pupils whose data may be used.
func (f *feeTx) nameRows(ctx context.Context, rows []a.FeeBillPreviewRow, ids []value.ID) error {
	names, ok := f.Basis.(feeNames)
	if !ok {
		return nil
	}
	found, err := names.Names(ctx, ids)
	if err != nil {
		return err
	}
	for i, row := range rows {
		if name := found[row.StudentID]; name != "" && row.RowStatus != "processing_refused" {
			rows[i].StudentDisplay = &name
		}
	}
	return nil
}

func (f *feeTx) eligiblePupil(l billLine, p planRecord, eligible value.Date, t a.FeeInstallmentTerm) bool {
	child := l.Placement
	if !child.Active {
		late := p.Kind == "spp" && l.Current.EnrolledOn.After(eligible) && !l.Current.EnrolledOn.After(f.today) && l.Current.EnrolledOn.String()[:7] == t.Code
		if !late && p.Kind != "admission" {
			return false
		}
		child = l.Current
	}
	return child.Active && child.matches(p.TargetScope) && child.owes(p.Kind)
}

// owes reports whether a one-off fee fits the pupil: admission for the new, re-enrolment for the rest, neither when unknown.
func (p FeePupil) owes(kind string) bool {
	switch kind {
	case "admission":
		return p.FirstAdmission && !p.AdmissionUnknown
	case "reenrolment":
		return !p.FirstAdmission && !p.AdmissionUnknown
	}
	return true
}
func (f *feeTx) billable(ctx context.Context, p planRecord, id value.ID, t a.FeeInstallmentTerm, eligible value.Date) (billLine, string, error) {
	l := billLine{Student: id}
	var e error
	l.Placement, e = f.Basis.Child(ctx, f.tx, id, p.SchoolYearID, eligible)
	if e != nil {
		return l, "", e
	}
	l.Current, e = f.Basis.Child(ctx, f.tx, id, p.SchoolYearID, f.today)
	if e != nil {
		return l, "", e
	}
	if !l.Current.Permitted {
		return l, "processing_refused", nil
	}
	if !f.eligiblePupil(l, p, eligible, t) {
		return l, "not_eligible", nil
	}
	var duplicate bool
	e = f.tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM fee_invoice i JOIN fee_plan p ON i.plan_id=p.id
 WHERE i.student_id=$1 AND i.school_year_id=$2 AND i.fee_code=$3 AND (i.occurrence=$4 OR (i.kind IN ('admission','reenrolment') AND p.schedule<>$5::jsonb)))`, id, p.SchoolYearID, p.FeeCode, t.Code, p.Schedule).Scan(&duplicate)
	if e != nil {
		return l, "", feeStorageError("billable", e)
	}
	if duplicate {
		return l, "already_billed", nil
	}
	var terms a.FeeReliefTerms
	e = f.tx.QueryRow(ctx, `SELECT r.id,r.version,r.terms FROM fee_relief_occurrence o JOIN fee_relief r ON r.id=o.relief_id
 WHERE o.student_id=$1 AND o.school_year_id=$2 AND o.fee_code=$3 AND o.occurrence=$4 AND o.status='active'`, id, p.SchoolYearID, p.FeeCode, t.Code).Scan(&l.Relief, &l.ReliefVersion, &terms)
	if errors.Is(e, pgx.ErrNoRows) {
		return l, "eligible", nil
	}
	if e != nil {
		return l, "", feeStorageError("billable", e)
	}
	l.Reduction, e = terms.Reduction(t.Amount)
	return l, "eligible", e
}
func billDigest(s billSnapshot) ([]byte, error) {
	b, e := json.Marshal(s)
	if e != nil {
		return nil, feeStorageError("bill digest", e)
	}
	digest := sha256.Sum256(b)
	return digest[:], nil
}
func (f *feeTx) preview(ctx context.Context, in a.FeeBillSelection) (any, error) {
	s, out, e := f.snapshot(ctx, in, false)
	if e != nil {
		return nil, e
	}
	digest, e := billDigest(s)
	if e != nil {
		return nil, e
	}
	out.PreviewID = value.NewID()
	out.ExpiresAt = f.clock.Now().Add(15 * time.Minute)
	out.PreviewDigest = base64.RawURLEncoding.EncodeToString(digest)
	f.c.Target = out.PreviewID
	if out.OpenRun, e = f.openRun(ctx, in.FeePlanID, in.Occurrence); e != nil {
		return nil, e
	}
	_, e = f.tx.Exec(ctx, `INSERT INTO fee_preview(id,subject,kind,selection,snapshot,digest,expires_at) VALUES($1,$2,'bill_run',$3,$4,$5,$6)`, out.PreviewID, f.c.Subject, in, s, digest, out.ExpiresAt)
	return out, feeStorageError("preview", e)
}
