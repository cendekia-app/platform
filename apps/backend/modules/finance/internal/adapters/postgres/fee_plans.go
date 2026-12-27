package postgres

import (
	"context"
	"slices"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

const feePlanSelect = `SELECT id,school_year_id,fee_code,kind,title,amount,scope,schedule,status,version,created_at,published_on::text,archived_on::text,authors,authority_record_id,authority_revision FROM fee_plan`

type planRecord struct {
	a.FeePlan
	authors   []value.ID
	authority value.ID
	revision  int32
}

func scanPlan(row pgx.Row) (planRecord, error) {
	var p planRecord
	e := row.Scan(&p.ID, &p.SchoolYearID, &p.FeeCode, &p.Kind, &p.Title, &p.Amount, &p.TargetScope, &p.Schedule, &p.Status, &p.Version, &p.CreatedAt, &p.PublishedOn, &p.ArchivedOn, &p.authors, &p.authority, &p.revision)
	return p, feeStorageError("scan plan", e)
}
func (f *feeTx) loadPlan(ctx context.Context, id value.ID) (planRecord, error) {
	return scanPlan(f.tx.QueryRow(ctx, feePlanSelect+" WHERE id=$1 FOR UPDATE", id))
}
func (f *feeTx) plan(ctx context.Context) (any, error) {
	c := f.c
	var p planRecord
	if c.Operation == "createFeePlan" {
		in := c.Input.(a.FeePlanCreate)
		p.FeePlan = a.FeePlan{ID: value.NewID(), SchoolYearID: in.SchoolYearID, FeeCode: in.FeeCode, Kind: in.Kind, Title: in.Title, Amount: in.Amount, TargetScope: in.TargetScope, Schedule: in.Schedule, Status: "draft"}
		f.c.Target = p.ID
	} else {
		old, e := f.loadPlan(ctx, c.Target)
		if e != nil {
			return nil, e
		}
		p = old
		if c.Version != p.Version {
			return nil, a.FeeVersion
		}
		if c.Operation == "archiveFeePlan" {
			if p.Status != "published" {
				return nil, a.FeeConflict
			}
			if _, e = f.tx.Exec(ctx, "UPDATE fee_plan SET status='archived',archived_on=$2,version=version+1 WHERE id=$1", p.ID, f.today); e != nil {
				return nil, feeStorageError("plan", e)
			}
			p, e = f.loadPlan(ctx, p.ID)
			return p.FeePlan, e
		}
		if p.Status != "draft" {
			return nil, a.FeeConflict
		}
		if c.Operation == "publishFeePlan" {
			if slices.Contains(p.authors, c.Subject) || slices.Contains(p.authors, c.Staff) {
				return nil, a.FeeMaker
			}
		} else {
			if e := p.patch(c.Input.(a.FeePlanPatch)); e != nil {
				return nil, e
			}
		}
	}
	return f.savePlan(ctx, p)
}
func (p *planRecord) patch(in a.FeePlanPatch) error {
	if in.Title == nil && in.Amount == nil && in.TargetScope == nil && in.Schedule == nil {
		return a.FeeInvalid
	}
	if in.Title != nil {
		p.Title = *in.Title
	}
	if in.Amount != nil {
		p.Amount = *in.Amount
	}
	if in.TargetScope != nil {
		p.TargetScope = in.TargetScope
	}
	if in.Schedule != nil {
		p.Schedule = *in.Schedule
	}
	return nil
}
func (f *feeTx) checkOverlap(ctx context.Context, p planRecord) error {
	rows, e := f.tx.Query(ctx, "SELECT scope FROM fee_plan WHERE school_year_id=$1 AND fee_code=$2 AND status<>'archived' AND id<>$3", p.SchoolYearID, p.FeeCode, p.ID)
	if e != nil {
		return feeStorageError("check overlap", e)
	}
	defer rows.Close()
	for rows.Next() {
		var scope *a.FeePlanScope
		if e = rows.Scan(&scope); e != nil {
			return feeStorageError("check overlap", e)
		}
		if a.FeeOverlap(p.TargetScope, scope) {
			return a.FeeError("plan-scope-overlap")
		}
	}
	if e = rows.Err(); e != nil {
		return feeStorageError("check overlap", e)
	}
	return nil
}
func (f *feeTx) savePlan(ctx context.Context, p planRecord) (any, error) {
	c := f.c
	rule, e := f.rule(ctx, p.Kind, f.today, false, false)
	if e != nil {
		return nil, e
	}
	y, e := f.Basis.Year(ctx, f.tx, p.SchoolYearID)
	if e != nil {
		return nil, e
	}
	if _, e = a.FeeDates(p.FeePlan, y); e != nil {
		return nil, e
	}
	if e = f.checkOverlap(ctx, p); e != nil {
		return nil, e
	}
	authors := []value.ID{c.Subject, c.Staff}
	switch c.Operation {
	case "createFeePlan":
		_, e = f.tx.Exec(ctx, `INSERT INTO fee_plan(id,school_year_id,fee_code,kind,title,amount,scope,schedule,authors,maker_subject,maker_staff,status,authority_record_id,authority_revision)
 VALUES ($1,$2,$3,$4,$5,$6,coalesce($7::jsonb,'{}'),$8,$9,$10,$11,'draft',$12,$13)`, p.ID, p.SchoolYearID, p.FeeCode, p.Kind, p.Title, p.Amount, p.TargetScope, p.Schedule, authors, c.Subject, c.Staff, rule.AuthorityRecordID, rule.Revision)
	case "updateFeePlan":
		_, e = f.tx.Exec(ctx, `UPDATE fee_plan SET title=$2,amount=$3,scope=coalesce($4::jsonb,'{}'),schedule=$5,authors=authors||$6::uuid[],version=version+1,authority_record_id=$7,authority_revision=$8 WHERE id=$1`, p.ID, p.Title, p.Amount, p.TargetScope, p.Schedule, authors, rule.AuthorityRecordID, rule.Revision)
	case "publishFeePlan":
		if p.authority != rule.AuthorityRecordID || p.revision != rule.Revision {
			return nil, a.FeeConflict
		}
		_, e = f.tx.Exec(ctx, `UPDATE fee_plan SET status='published',published_on=$2,checker_subject=$3,checker_staff=$4,version=version+1 WHERE id=$1`, p.ID, f.today, c.Subject, c.Staff)
	}
	if e != nil {
		return nil, feeStorageError("save plan", e)
	}
	p, e = f.loadPlan(ctx, p.ID)
	return p.FeePlan, e
}
func (f *feeTx) listPlans(ctx context.Context) (any, error) {
	switch q := f.c.Input.(type) {
	case a.FeePlanQuery:
		cursor, e := feeCursor(q.Cursor)
		if e != nil {
			return nil, e
		}
		rows, e := f.tx.Query(ctx, feePlanSelect+` WHERE ($1::uuid IS NULL OR school_year_id=$1) AND ($2::text='' OR status=$2) AND ($3::uuid IS NULL OR id<$3) ORDER BY id DESC LIMIT $4`, optionalFeeID(q.SchoolYearID), q.Status, optionalFeeID(cursor), q.Limit+1)
		if e != nil {
			return nil, feeStorageError("list plans", e)
		}
		defer rows.Close()
		page := a.FeePlanPage{Items: []a.FeePlan{}}
		for rows.Next() {
			p, err := scanPlan(rows)
			if err != nil {
				return nil, err
			}
			if f.page(p.ID, q.Limit, &page.NextCursor) {
				break
			}
			page.Items = append(page.Items, p.FeePlan)
		}
		return page, feeStorageError("list plans", rows.Err())
	case a.FeeReliefQuery:
		cursor, e := feeCursor(q.Cursor)
		if e != nil {
			return nil, e
		}
		rows, e := f.tx.Query(ctx, reliefSelect+` WHERE ($1::uuid IS NULL OR plan_id=$1) AND ($2::text='' OR status=$2 OR $2='proposed' AND revocation->>'Status'='proposed') AND ($3::uuid IS NULL OR id<$3) AND ($4::uuid IS NULL OR student_id=$4) ORDER BY id DESC LIMIT $5`, optionalFeeID(q.FeePlanID), q.Status, optionalFeeID(cursor), optionalFeeID(q.StudentID), q.Limit+1)
		if e != nil {
			return nil, feeStorageError("list plans", e)
		}
		defer rows.Close()
		page := a.FeeReliefPage{Items: []a.FeeRelief{}}
		for rows.Next() {
			r, err := scanRelief(rows)
			if err != nil {
				return nil, err
			}
			if f.page(r.ID, q.Limit, &page.NextCursor) {
				break
			}
			page.Items = append(page.Items, r.FeeRelief)
		}
		rows.Close()
		if e = rows.Err(); e != nil {
			return nil, feeStorageError("list plans", e)
		}
		return page, f.nameReliefs(ctx, page.Items)
	}
	return nil, a.FeeInvalid
}
func optionalFeeID(id value.ID) *value.ID {
	if id == (value.ID{}) {
		return nil
	}
	return &id
}
func feeCursor(s string) (value.ID, error) {
	if s == "" {
		return value.ID{}, nil
	}
	id, e := value.ParseID(s)
	if e != nil {
		return id, a.FeeInvalid
	}
	return id, nil
}
func (f *feeTx) page(id value.ID, limit int32, next **string) bool {
	if n := len(f.targets); n > 0 && n >= int(limit) {
		s := f.targets[n-1].String()
		*next = &s
		return true
	}
	f.targets = append(f.targets, id)
	return false
}
