package postgres

import (
	"context"
	"slices"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

type revocation struct {
	a.FeeReliefRevokeCreate
	Status, Decision                             string
	Subject, Staff, CheckerSubject, CheckerStaff value.ID
}
type reliefRecord struct {
	a.FeeRelief
	subject, staff, authority value.ID
	revision                  int32
	rev                       *revocation
}

const reliefSelect = `SELECT id,plan_id,student_id,from_occurrence,through_occurrence,reason,evidence_reference,terms,status,version,created_at,decision_reason,maker_subject,maker_staff,authority_record_id,authority_revision,revocation FROM fee_relief`

func scanRelief(row pgx.Row) (reliefRecord, error) {
	var r reliefRecord
	err := row.Scan(&r.ID, &r.FeePlanID, &r.StudentID, &r.FromOccurrence, &r.ThroughOccurrence, &r.Reason, &r.EvidenceReference, &r.Terms, &r.Status, &r.Version, &r.CreatedAt, &r.DecisionReason, &r.subject, &r.staff, &r.authority, &r.revision, &r.rev)
	if v := r.rev; v != nil {
		r.RevocationStatus = &v.Status
		r.RevokedFromOccurrence = &v.EffectiveFromOccurrence
		r.RevocationReason = &v.Reason
		r.RevocationEvidenceReference = &v.EvidenceReference
	}
	return r, feeStorageError("scan relief", err)
}
func (f *feeTx) loadRelief(ctx context.Context, id value.ID) (reliefRecord, error) {
	return scanRelief(f.tx.QueryRow(ctx, reliefSelect+" WHERE id=$1 FOR UPDATE", id))
}
func (f *feeTx) relief(ctx context.Context) (any, error) {
	c := f.c
	var r reliefRecord
	var e error
	proposal := c.Operation == "proposeFeeRelief"
	if proposal {
		in := c.Input.(a.FeeReliefCreate)
		r.FeeRelief = a.FeeRelief{ID: value.NewID(), FeePlanID: in.FeePlanID, StudentID: in.StudentID, FromOccurrence: in.FromOccurrence, ThroughOccurrence: in.ThroughOccurrence, Terms: in.Terms, Reason: in.Reason, EvidenceReference: in.EvidenceReference}
		f.c.Target = r.ID
	} else {
		r, e = f.loadRelief(ctx, c.Target)
		if e != nil {
			return nil, e
		}
		if c.Version != r.Version {
			return nil, a.FeeVersion
		}
	}
	revoke := c.Operation == "proposeFeeReliefRevocation" || c.Operation == "decideFeeReliefRevocation"
	if e = r.transition(c, proposal, revoke); e != nil {
		return nil, e
	}
	d, deciding := c.Input.(a.FeeDecision)
	if d.Decision != "reject" {
		if e = f.checkRelief(ctx, &r, proposal, revoke, deciding); e != nil {
			return nil, e
		}
	}
	return f.persistRelief(ctx, r, proposal, revoke)
}
func (r *reliefRecord) transition(c a.FeeCommand, proposal, revoke bool) error {
	if revoke {
		if r.Status != "approved" && r.Status != "partially_revoked" {
			return a.FeeConflict
		}
		if c.Operation == "proposeFeeReliefRevocation" {
			if r.rev != nil && r.rev.Status == "proposed" {
				return a.FeeConflict
			}
			r.rev = &revocation{FeeReliefRevokeCreate: c.Input.(a.FeeReliefRevokeCreate), Subject: c.Subject, Staff: c.Staff, Status: "proposed"}
		} else if r.rev == nil || r.rev.Status != "proposed" {
			return a.FeeConflict
		}
	} else if !proposal && r.Status != "proposed" {
		return a.FeeConflict
	}
	return r.checkDecision(c, revoke)
}
func (r *reliefRecord) checkDecision(c a.FeeCommand, revoke bool) error {
	d, deciding := c.Input.(a.FeeDecision)
	if deciding {
		subject, staff := r.subject, r.staff
		if revoke {
			subject, staff = r.rev.Subject, r.rev.Staff
		}
		if subject == c.Subject || staff == c.Staff {
			return a.FeeMaker
		}
		if d.Decision != "approve" && d.Decision != "reject" {
			return a.FeeInvalid
		}
	}
	return nil
}
func (f *feeTx) checkRelief(ctx context.Context, r *reliefRecord, proposal, revoke, deciding bool) error {
	p, err := f.loadPlan(ctx, r.FeePlanID)
	if err != nil {
		return err
	}
	if p.Status != "published" {
		return a.FeeConflict
	}
	// A relief is granted under one signed rule. Stopping it stays possible after the foundation signs a newer one.
	if !revoke {
		rule, err := f.rule(ctx, p.Kind, f.today, false, false)
		if err != nil {
			return err
		}
		if !proposal && (r.authority != rule.AuthorityRecordID || r.revision != rule.Revision) {
			return a.FeeConflict
		}
		r.authority, r.revision = rule.AuthorityRecordID, rule.Revision
	}
	child, err := f.Basis.Child(ctx, f.tx, r.StudentID, p.SchoolYearID, f.today)
	if err != nil {
		return err
	}
	if !child.Permitted {
		return a.FeeError("child-processing-refused")
	}
	if !child.matches(p.TargetScope) {
		return a.FeeConflict
	}
	y, err := f.Basis.Year(ctx, f.tx, p.SchoolYearID)
	if err != nil {
		return err
	}
	dates, err := a.FeeDates(p.FeePlan, y)
	if err != nil {
		return err
	}
	return f.applyRange(ctx, r, p, dates, revoke, deciding)
}
func (f *feeTx) applyRange(ctx context.Context, r *reliefRecord, p planRecord, dates map[string]a.FeeInstallmentTerm, revoke, deciding bool) error {
	from, to := r.FromOccurrence, r.ThroughOccurrence
	if revoke {
		from = r.rev.EffectiveFromOccurrence
	}
	if from < r.FromOccurrence || from > to || dates[from].Code == "" || dates[to].Code == "" {
		return a.FeeInvalid
	}
	keys, err := r.rangeKeys(dates, from, to)
	if err != nil {
		return err
	}
	if err = f.checkBilled(ctx, r, p, keys, from, revoke); err != nil {
		return err
	}
	if deciding && !revoke {
		for _, k := range keys {
			if _, err = f.tx.Exec(ctx, `INSERT INTO fee_relief_occurrence(id,relief_id,student_id,school_year_id,fee_code,occurrence,status) VALUES ($1,$2,$3,$4,$5,$6,'active')`, value.NewID(), r.ID, r.StudentID, p.SchoolYearID, p.FeeCode, k); err != nil {
				return feeStorageError("apply range", err)
			}
		}
	} else if deciding {
		if _, err = f.tx.Exec(ctx, `UPDATE fee_relief_occurrence SET status='revoked' WHERE relief_id=$1 AND occurrence=ANY($2) AND status='active'`, r.ID, keys); err != nil {
			return feeStorageError("apply range", err)
		}
		r.Status = "partially_revoked"
		if from == r.FromOccurrence {
			r.Status = "revoked"
		}
	}
	return nil
}
func (r *reliefRecord) rangeKeys(dates map[string]a.FeeInstallmentTerm, from, to string) ([]string, error) {
	var keys []string
	for k, t := range dates {
		if k >= from && k <= to {
			if _, err := r.Terms.Reduction(t.Amount); err != nil {
				return nil, err
			}
			keys = append(keys, k)
		}
	}
	if len(keys) > 12 {
		return nil, a.FeeInvalid
	}
	slices.Sort(keys)
	return keys, nil
}
func (f *feeTx) checkBilled(ctx context.Context, r *reliefRecord, p planRecord, keys []string, from string, revoke bool) error {
	var billed, overlap, active bool
	err := f.tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM fee_invoice WHERE student_id=$1 AND school_year_id=$2 AND fee_code=$3 AND occurrence=ANY($4)),
 EXISTS(SELECT 1 FROM fee_relief_occurrence WHERE student_id=$1 AND school_year_id=$2 AND fee_code=$3 AND occurrence=ANY($4) AND status='active'),
 EXISTS(SELECT 1 FROM fee_relief_occurrence WHERE relief_id=$5 AND occurrence=$6 AND status='active')`, r.StudentID, p.SchoolYearID, p.FeeCode, keys, r.ID, from).Scan(&billed, &overlap, &active)
	if err != nil {
		return feeStorageError("check billed", err)
	}
	if billed || (!revoke && overlap) || (revoke && !active) {
		return a.FeeConflict
	}
	return nil
}
func (f *feeTx) persistRelief(ctx context.Context, r reliefRecord, proposal, revoke bool) (any, error) {
	c := f.c
	var e error
	d, deciding := c.Input.(a.FeeDecision)
	switch {
	case proposal:
		_, e = f.tx.Exec(ctx, `INSERT INTO fee_relief(id,plan_id,student_id,from_occurrence,through_occurrence,terms,evidence_reference,reason,maker_subject,maker_staff,status,authority_record_id,authority_revision)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,'proposed',$11,$12)`, r.ID, r.FeePlanID, r.StudentID, r.FromOccurrence, r.ThroughOccurrence, r.Terms, r.EvidenceReference, r.Reason, c.Subject, c.Staff, r.authority, r.revision)
	case revoke:
		if deciding {
			r.rev.Status = decisionStatus(d)
			r.rev.CheckerSubject = c.Subject
			r.rev.CheckerStaff = c.Staff
			r.rev.Decision = d.DecisionReason
		}
		_, e = f.tx.Exec(ctx, `UPDATE fee_relief SET status=$2,revocation=$3,version=version+1 WHERE id=$1`, r.ID, r.Status, r.rev)
	default:
		_, e = f.tx.Exec(ctx, `UPDATE fee_relief SET status=$2,checker_subject=$3,checker_staff=$4,decision_reason=$5,version=version+1 WHERE id=$1`, r.ID, decisionStatus(d), c.Subject, c.Staff, d.DecisionReason)
	}
	if e != nil {
		return nil, feeStorageError("persist relief", e)
	}
	r, e = f.loadRelief(ctx, r.ID)
	return r.FeeRelief, e
}
func decisionStatus(d a.FeeDecision) string {
	if d.Decision == "approve" {
		return "approved"
	}
	return "rejected"
}
func (p FeePupil) matches(s *a.FeePlanScope) bool {
	return s == nil || (len(s.GradeLevelIDs) == 0 || slices.Contains(s.GradeLevelIDs, p.Grade)) && (len(s.AdmissionYearIDs) == 0 || slices.Contains(s.AdmissionYearIDs, p.AdmissionYear))
}
