package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/affairs/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/affairs/internal/domain"
)

func (s session) Policy(ctx context.Context, lock bool) (d.Policy, error) {
	query := `SELECT rules,steps,version FROM affairs.conduct_policy WHERE unit_id=` + db.ReadableUnit
	if lock {
		query += " FOR UPDATE"
	}
	p := d.Policy{Rules: []d.Rule{}, Steps: []d.Step{}, Version: 1}
	err := s.tx.QueryRow(ctx, query).Scan(&p.Rules, &p.Steps, &p.Version)
	if isNone(err) {
		return p, nil
	}
	return p, db.Doing("read school rules", err)
}

func (s session) SavePolicy(ctx context.Context, p d.Policy) error {
	n, err := s.tx.Run(ctx, "save school rules", `INSERT INTO affairs.conduct_policy AS c (rules,steps,version) VALUES($1,$2,$3)
 ON CONFLICT (unit_id) DO UPDATE SET rules=excluded.rules,steps=excluded.steps,version=excluded.version WHERE c.version=excluded.version-1`, p.Rules, p.Steps, p.Version)
	return saved(n, err, p.Version)
}

const incidentColumns = `i.id,i.student_id,i.class_group_id,i.class_name,i.school_year_id,i.happened_on,i.rule_id,i.rule_title,i.points,i.note,
 i.recorded_by,i.created_at,coalesce(i.outcome,''),i.guidance,i.concluded_by,i.concluded_at,i.version`

func scanIncident(row pgx.CollectableRow) (d.Incident, error) {
	var i d.Incident
	err := row.Scan(&i.ID, &i.Student, &i.Class, &i.ClassName, &i.SchoolYear, &i.HappenedOn, &i.Rule.ID, &i.Rule.Title, &i.Rule.Points, &i.Note,
		&i.RecordedBy, &i.CreatedAt, &i.Outcome, &i.Guidance, &i.ConcludedBy, &i.ConcludedAt, &i.Version)
	return i, db.Doing("scan report", err)
}

func (s session) Incidents(ctx context.Context, f a.IncidentFilter) ([]d.Incident, error) {
	return db.List(ctx, s.tx, "read reports", `SELECT `+incidentColumns+` FROM affairs.incident i WHERE i.unit_id=`+db.ReadableUnit+`
 AND ($1 OR i.recorded_by=$2 OR i.class_group_id=ANY(coalesce($3::uuid[],'{}')) OR $4 AND i.outcome IS DISTINCT FROM 'unfounded')
 AND ($5::uuid=`+nobody+` OR i.student_id=$5) AND ($6='' OR ($6='open')=(i.outcome IS NULL)) AND ($7::uuid=`+nobody+` OR i.id<$7)
 ORDER BY i.id DESC LIMIT $8`,
		[]any{f.Reader.All, f.Reader.Staff, f.Reader.Classes, f.Reader.Counsellor, f.Student, f.State, f.Before, f.Limit}, scanIncident)
}

func (s session) Incident(ctx context.Context, id value.ID) (d.Incident, error) {
	return first(db.List(ctx, s.tx, "read report", `SELECT `+incidentColumns+` FROM affairs.incident i WHERE i.unit_id=tenancy.current_unit() AND i.id=$1 FOR UPDATE`, []any{id}, scanIncident))
}

func (s session) AddIncident(ctx context.Context, i d.Incident, key value.Submission) (value.ID, bool, error) {
	n, err := s.tx.Run(ctx, "add report", `INSERT INTO affairs.incident(id,student_id,class_group_id,class_name,school_year_id,happened_on,rule_id,rule_title,points,note,recorded_by,submission_key,request_hash,created_at)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14) ON CONFLICT (unit_id,recorded_by,submission_key) DO NOTHING`,
		i.ID, i.Student, i.Class, i.ClassName, i.SchoolYear, i.HappenedOn, i.Rule.ID, i.Rule.Title, i.Rule.Points, i.Note, i.RecordedBy, key.Key, key.Hash[:], i.CreatedAt)
	if err != nil {
		return i.ID, false, err
	}
	return s.added(ctx, n, i.ID, `SELECT id,request_hash FROM affairs.incident WHERE unit_id=tenancy.current_unit() AND recorded_by=$1 AND submission_key=$2`, i.RecordedBy, key)
}

func (s session) SaveIncident(ctx context.Context, i d.Incident) error {
	n, err := s.tx.Run(ctx, "save report", `UPDATE affairs.incident SET student_id=$2,class_group_id=$3,class_name=$4,school_year_id=$5,happened_on=$6,rule_id=$7,rule_title=$8,points=$9,note=$10,
 outcome=nullif($11,''),guidance=$12,concluded_by=$13,concluded_at=$14,version=$15 WHERE unit_id=tenancy.current_unit() AND id=$1 AND version=$15-1`,
		i.ID, i.Student, i.Class, i.ClassName, i.SchoolYear, i.HappenedOn, i.Rule.ID, i.Rule.Title, i.Rule.Points, i.Note, i.Outcome, i.Guidance, i.ConcludedBy, i.ConcludedAt, i.Version)
	return saved(n, err, i.Version)
}
