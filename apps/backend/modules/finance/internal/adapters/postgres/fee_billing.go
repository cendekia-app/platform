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

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/jackc/pgx/v5"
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
	dates, e := a.FeeDates(p.FeePlan, y)
	t, ok := dates[in.Occurrence]
	if e != nil || !ok || y.Status != "active" || early != (t.EligibilityOn > f.today.String()) {
		return snap, out, a.FeeInvalid
	}
	if early && p.Kind != "spp" && len(p.Schedule.Installments) == 0 {
		return snap, out, a.FeeError("early-issue-not-allowed")
	}
	if in.DueOn != nil {
		if _, err := value.ParseDate(*in.DueOn); err != nil || *in.DueOn < t.DueOn || *in.DueOn > y.End {
			return snap, out, a.FeeInvalid
		}
		t.DueOn = *in.DueOn
	}
	if t.DueOn < max(f.today.String(), posted.String()) {
		return snap, out, a.FeeInvalid
	}
	out.EligibleOn, out.DueOn = t.EligibilityOn, t.DueOn
	eligible, e := value.ParseDate(t.EligibilityOn)
	if e != nil {
		return snap, out, e
	}
	if early {
		eligible = f.today
	}
	ids := slices.Clone(in.StudentIDs)
	switch in.ScopeMode {
	case "students":
		if len(ids) == 0 || len(in.ClassGroupIDs) > 0 {
			return snap, out, a.FeeInvalid
		}
	case "class_groups", "plan_eligible":
		if len(ids) > 0 || (in.ScopeMode == "class_groups") != (len(in.ClassGroupIDs) > 0) {
			return snap, out, a.FeeInvalid
		}
		source, ok := f.Basis.(cohortReader)
		if !ok {
			return snap, out, a.FeeDependency
		}
		ids, e = source.Cohort(ctx, f.tx, p.SchoolYearID, in.ClassGroupIDs, eligible)
		if e != nil {
			return snap, out, e
		}
	default:
		return snap, out, a.FeeInvalid
	}
	if len(ids) > 200 {
		return snap, out, a.FeeDependency
	}
	slices.SortFunc(ids, func(x, y value.ID) int { return bytes.Compare(x[:], y[:]) })
	scope, _ := tenancy.From(ctx)
	snap = billSnapshot{Plan: p.FeePlan, Term: t, Year: y, Today: f.today, Posted: posted, Unit: scope.Unit, Subject: f.c.Subject, Authority: rule.AuthorityRecordID, Revision: rule.Revision, Early: early}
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
	out.Ready = len(snap.Lines) > 0
	if out.Ready {
		out.ChunkCount = 1
	}
	return snap, out, nil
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
	child := l.Placement
	if !child.Active {
		late := p.Kind == "spp" && l.Current.EnrolledOn.After(eligible) && !l.Current.EnrolledOn.After(f.today) && l.Current.EnrolledOn.String()[:7] == t.Code
		if !late && p.Kind != "admission" {
			return l, "not_eligible", nil
		}
		child = l.Current
	}
	if !child.Active || !child.matches(p.TargetScope) || p.Kind == "admission" && !child.FirstAdmission || p.Kind == "reenrolment" && child.FirstAdmission {
		return l, "not_eligible", nil
	}
	var duplicate bool
	e = f.tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM fee_invoice i JOIN fee_plan p ON i.plan_id=p.id
 WHERE i.student_id=$1 AND i.school_year_id=$2 AND i.fee_code=$3 AND (i.occurrence=$4 OR (i.kind IN ('admission','reenrolment') AND p.schedule<>$5::jsonb)))`, id, p.SchoolYearID, p.FeeCode, t.Code, p.Schedule).Scan(&duplicate)
	if e != nil {
		return l, "", e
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
		return l, "", e
	}
	l.Reduction, e = terms.Reduction(t.Amount)
	return l, "eligible", e
}
func billDigest(s billSnapshot) ([]byte, error) {
	b, e := json.Marshal(s)
	if e != nil {
		return nil, e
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
	_, e = f.tx.Exec(ctx, `INSERT INTO fee_preview(id,subject,kind,selection,snapshot,digest,expires_at) VALUES($1,$2,'bill_run',$3,$4,$5,$6)`, out.PreviewID, f.c.Subject, in, s, digest, out.ExpiresAt)
	return out, e
}
