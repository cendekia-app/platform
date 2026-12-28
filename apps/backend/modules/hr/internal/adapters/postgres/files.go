package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/hr/internal/domain"
)

func (s session) Employments(ctx context.Context, staff value.ID) ([]d.Employment, error) {
	return db.List(ctx, s.tx, "read employment", `SELECT staff_id,status,joined_on,education,certified,version FROM hr.employment
 WHERE unit_id=`+db.ReadableUnit+` AND ($1::uuid IS NULL OR staff_id=$1)`, []any{optional(staff)}, func(row pgx.CollectableRow) (d.Employment, error) {
		var e d.Employment
		var joined *value.Date
		err := row.Scan(&e.Staff, &e.Status, &joined, &e.Education, &e.Certified, &e.Version)
		if joined != nil {
			e.JoinedOn = *joined
		}
		return e, db.Doing("scan employment", err)
	})
}

func (s session) SaveEmployment(ctx context.Context, e d.Employment, by value.ID) error {
	n, err := s.tx.Run(ctx, "save employment", `INSERT INTO hr.employment AS e (staff_id,status,joined_on,education,certified,recorded_by,version) VALUES($1,$2,$3,$4,$5,$6,$7)
 ON CONFLICT (unit_id,staff_id) DO UPDATE SET (status,joined_on,education,certified,recorded_by,version)=
 (excluded.status,excluded.joined_on,excluded.education,excluded.certified,excluded.recorded_by,excluded.version) WHERE e.version=excluded.version-1`,
		e.Staff, e.Status, optionalDay(e.JoinedOn), e.Education, e.Certified, by, e.Version)
	return saved(n, err, e.Version)
}

func (s session) papers(ctx context.Context, condition string, args ...any) ([]d.Paper, error) {
	return db.List(ctx, s.tx, "read contracts", `SELECT id,staff_id,kind,number,duty,starts_on,ends_on,ended_on,end_reason,version FROM hr.contract
 WHERE unit_id=`+db.ReadableUnit+` AND `+condition, args, func(row pgx.CollectableRow) (d.Paper, error) {
		var p d.Paper
		var ends, ended *value.Date
		err := row.Scan(&p.ID, &p.Staff, &p.Kind, &p.Number, &p.Duty, &p.StartsOn, &ends, &ended, &p.EndReason, &p.Version)
		if ends != nil {
			p.EndsOn = *ends
		}
		if ended != nil {
			p.EndedOn = *ended
		}
		return p, db.Doing("scan contract", err)
	})
}

func (s session) Papers(ctx context.Context, staff value.ID) ([]d.Paper, error) {
	return s.papers(ctx, `($1::uuid IS NULL OR staff_id=$1) ORDER BY starts_on DESC,id DESC`, optional(staff))
}

func (s session) Paper(ctx context.Context, id value.ID) (d.Paper, error) {
	return only(s.papers(ctx, `id=$1`, id))
}

func (s session) AddPaper(ctx context.Context, p d.Paper, by value.ID, key string) (value.ID, bool, error) {
	n, err := s.tx.Run(ctx, "add contract", `INSERT INTO hr.contract(id,staff_id,kind,number,duty,starts_on,ends_on,recorded_by,submission_key) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)
 ON CONFLICT (unit_id,recorded_by,submission_key) DO NOTHING`, p.ID, p.Staff, p.Kind, p.Number, p.Duty, p.StartsOn, optionalDay(p.EndsOn), by, key)
	if err != nil || n == 1 {
		return p.ID, true, err
	}
	var first value.ID
	err = s.tx.QueryRow(ctx, `SELECT id FROM hr.contract WHERE unit_id=tenancy.current_unit() AND recorded_by=$1 AND submission_key=$2`, by, key).Scan(&first)
	return first, false, db.Doing("read contract of key", err)
}

func (s session) SavePaper(ctx context.Context, p d.Paper) error {
	n, err := s.tx.Run(ctx, "save contract", `UPDATE hr.contract SET kind=$2,number=$3,duty=$4,starts_on=$5,ends_on=$6,ended_on=$7,end_reason=$8,version=$9
 WHERE unit_id=tenancy.current_unit() AND id=$1 AND version=$9-1`,
		p.ID, p.Kind, p.Number, p.Duty, p.StartsOn, optionalDay(p.EndsOn), optionalDay(p.EndedOn), p.EndReason, p.Version)
	return saved(n, err, p.Version)
}
