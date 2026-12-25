package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/consolidation/internal/domain"
)

const (
	auditQuery   = `SELECT id,unit_id,school_id,subject,checked_from,checked_to,starts_on,ends_on,lead,closed_on,conclusion,version FROM consolidation.audit`
	findingQuery = `SELECT id,audit_id,unit_id,school_id,title,condition,criterion,cause,effect,recommendation,weight,due_on,state,sent_on,answer,answered_on,reason,version FROM consolidation.finding`
)

func scanAudit(row pgx.CollectableRow) (d.Audit, error) {
	var a d.Audit
	err := row.Scan(&a.ID, &a.Office, &a.School, &a.Subject, &a.CheckedFrom, &a.CheckedTo, &a.StartsOn, &a.EndsOn, &a.Lead, &a.ClosedOn, &a.Conclusion, &a.Version)
	return a, db.Doing("scan audit", err)
}

func (s session) Audits(ctx context.Context) ([]d.Audit, error) {
	return db.List(ctx, s.tx, "read audits", auditQuery+` ORDER BY id DESC LIMIT 200`, nil, scanAudit)
}

func (s session) Audit(ctx context.Context, id value.ID) (d.Audit, error) {
	return one(db.List(ctx, s.tx, "read audit", auditQuery+` WHERE id=$1`, []any{id}, scanAudit))
}

func (s session) HoldAudit(ctx context.Context, id value.ID) (d.Audit, error) {
	return one(db.List(ctx, s.tx, "hold audit", auditQuery+` WHERE id=$1 FOR UPDATE`, []any{id}, scanAudit))
}

func (s session) AddAudit(ctx context.Context, a d.Audit, key string) (value.ID, bool, error) {
	n, err := s.tx.Run(ctx, "add audit", `INSERT INTO consolidation.audit(id,school_id,subject,checked_from,checked_to,starts_on,ends_on,lead,submission_key) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)
 ON CONFLICT ON CONSTRAINT audit_key DO NOTHING`, a.ID, a.School, a.Subject, a.CheckedFrom, a.CheckedTo, a.StartsOn, a.EndsOn, a.Lead, key)
	return s.added(ctx, n, err, a.ID, `SELECT id FROM consolidation.audit WHERE unit_id=tenancy.current_unit() AND submission_key=$1`, key)
}

func (s session) SaveAudit(ctx context.Context, a d.Audit) error {
	n, err := s.tx.Run(ctx, "save audit", `UPDATE consolidation.audit SET subject=$2,checked_from=$3,checked_to=$4,starts_on=$5,ends_on=$6,lead=$7,closed_on=$8,conclusion=$9,version=$10
 WHERE id=$1 AND unit_id=tenancy.current_unit() AND version=$10-1`, a.ID, a.Subject, a.CheckedFrom, a.CheckedTo, a.StartsOn, a.EndsOn, a.Lead, a.ClosedOn, a.Conclusion, a.Version)
	return saved(n, err, a.Version)
}

func scanFinding(row pgx.CollectableRow) (d.Finding, error) {
	var f d.Finding
	err := row.Scan(&f.ID, &f.Audit, &f.Office, &f.School, &f.Title, &f.Condition, &f.Criterion, &f.Cause, &f.Effect, &f.Recommendation, &f.Weight, &f.DueOn, &f.State, &f.SentOn, &f.Answer, &f.AnsweredOn, &f.Reason, &f.Version)
	return f, db.Doing("scan finding", err)
}

func (s session) Findings(ctx context.Context, audits ...value.ID) ([]d.Finding, error) {
	return db.List(ctx, s.tx, "read findings", findingQuery+` WHERE audit_id=ANY($1) ORDER BY id`, []any{audits}, scanFinding)
}

func (s session) Finding(ctx context.Context, id value.ID) (d.Finding, error) {
	return one(db.List(ctx, s.tx, "read finding", findingQuery+` WHERE id=$1`, []any{id}, scanFinding))
}

func (s session) AddFinding(ctx context.Context, f d.Finding, key string) (value.ID, bool, error) {
	n, err := s.tx.Run(ctx, "add finding", `INSERT INTO consolidation.finding(id,audit_id,school_id,title,condition,criterion,cause,effect,recommendation,weight,due_on,submission_key)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12) ON CONFLICT ON CONSTRAINT finding_key DO NOTHING`,
		f.ID, f.Audit, f.School, f.Title, f.Condition, f.Criterion, f.Cause, f.Effect, f.Recommendation, f.Weight, f.DueOn, key)
	return s.added(ctx, n, err, f.ID, `SELECT id FROM consolidation.finding WHERE unit_id=tenancy.current_unit() AND submission_key=$1`, key)
}

func (s session) SaveFinding(ctx context.Context, f d.Finding) error {
	n, err := s.tx.Run(ctx, "save finding", `UPDATE consolidation.finding SET title=$2,condition=$3,criterion=$4,cause=$5,effect=$6,recommendation=$7,weight=$8,due_on=$9,state=$10,sent_on=$11,answer=$12,answered_on=$13,reason=$14,version=$15
 WHERE id=$1 AND version=$15-1`, f.ID, f.Title, f.Condition, f.Criterion, f.Cause, f.Effect, f.Recommendation, f.Weight, f.DueOn, f.State, f.SentOn, f.Answer, f.AnsweredOn, f.Reason, f.Version)
	return saved(n, err, f.Version)
}
