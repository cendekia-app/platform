package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/affairs/internal/domain"
)

const achievementQuery = `SELECT v.id,v.title,v.organiser,v.level,v.field,v.achieved_on,v.recorded_by,v.created_at,v.version,
 (SELECT array_agg(p.student_id ORDER BY p.student_id) FROM affairs.achievement_pupil p WHERE (p.unit_id,p.achievement_id)=(v.unit_id,v.id)),
 (SELECT array_agg(p.class_name ORDER BY p.student_id) FROM affairs.achievement_pupil p WHERE (p.unit_id,p.achievement_id)=(v.unit_id,v.id))
 FROM affairs.achievement v WHERE v.unit_id=` + db.ReadableUnit

func scanAchievement(row pgx.CollectableRow) (d.Achievement, error) {
	var v d.Achievement
	var students []value.ID
	var classes []string
	err := row.Scan(&v.ID, &v.Title, &v.Organiser, &v.Level, &v.Field, &v.AchievedOn, &v.RecordedBy, &v.CreatedAt, &v.Version, &students, &classes)
	v.Pupils = make([]d.Achiever, len(students))
	for i, id := range students {
		v.Pupils[i] = d.Achiever{Student: id, ClassName: classes[i]}
	}
	return v, db.Doing("scan achievement", err)
}

func (s session) list(ctx context.Context, rest string, args ...any) ([]d.Achievement, error) {
	return db.List(ctx, s.tx, "read achievements", achievementQuery+rest, args, scanAchievement)
}

func (s session) AchievementsPage(ctx context.Context, before value.ID, limit int) ([]d.Achievement, error) {
	return s.list(ctx, ` AND ($1::uuid=`+nobody+` OR v.id<$1) ORDER BY v.id DESC LIMIT $2`, before, limit)
}

func (s session) AchievementsOf(ctx context.Context, student value.ID) ([]d.Achievement, error) {
	return s.list(ctx, ` AND EXISTS (SELECT FROM affairs.achievement_pupil p WHERE (p.unit_id,p.achievement_id)=(v.unit_id,v.id) AND p.student_id=$1)
 ORDER BY v.achieved_on DESC,v.id DESC LIMIT 200`, student)
}

func (s session) Achievement(ctx context.Context, id value.ID, lock bool) (d.Achievement, error) {
	rest := ` AND v.id=$1`
	if lock {
		rest += ` FOR UPDATE OF v`
	}
	return first(s.list(ctx, rest, id))
}

func (s session) setAchievers(ctx context.Context, v d.Achievement) error {
	students, classes := make([]value.ID, len(v.Pupils)), make([]string, len(v.Pupils))
	for i, p := range v.Pupils {
		students[i], classes[i] = p.Student, p.ClassName
	}
	if _, err := s.tx.Run(ctx, "clear achievers", `DELETE FROM affairs.achievement_pupil WHERE unit_id=tenancy.current_unit() AND achievement_id=$1`, v.ID); err != nil {
		return err
	}
	_, err := s.tx.Run(ctx, "save achievers", `INSERT INTO affairs.achievement_pupil(achievement_id,student_id,class_name) SELECT $1,u,c FROM unnest($2::uuid[],$3::text[]) AS x(u,c)`, v.ID, students, classes)
	return err
}

func (s session) AddAchievement(ctx context.Context, v d.Achievement, key value.Submission) (value.ID, bool, error) {
	n, err := s.tx.Run(ctx, "add achievement", `INSERT INTO affairs.achievement(id,title,organiser,level,field,achieved_on,recorded_by,submission_key,request_hash,created_at)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) ON CONFLICT (unit_id,recorded_by,submission_key) DO NOTHING`,
		v.ID, v.Title, v.Organiser, v.Level, v.Field, v.AchievedOn, v.RecordedBy, key.Key, key.Hash[:], v.CreatedAt)
	if err != nil {
		return v.ID, false, err
	}
	if n > 0 {
		err = s.setAchievers(ctx, v)
		return v.ID, true, err
	}
	return s.added(ctx, n, v.ID, `SELECT id,request_hash FROM affairs.achievement WHERE unit_id=tenancy.current_unit() AND recorded_by=$1 AND submission_key=$2`, v.RecordedBy, key)
}

func (s session) SaveAchievement(ctx context.Context, v d.Achievement) error {
	n, err := s.tx.Run(ctx, "save achievement", `UPDATE affairs.achievement SET title=$2,organiser=$3,level=$4,field=$5,achieved_on=$6,version=$7
 WHERE unit_id=tenancy.current_unit() AND id=$1 AND version=$7-1`, v.ID, v.Title, v.Organiser, v.Level, v.Field, v.AchievedOn, v.Version)
	if err := saved(n, err, v.Version); err != nil {
		return err
	}
	return s.setAchievers(ctx, v)
}

func (s session) RemoveAchievement(ctx context.Context, id value.ID) error {
	_, err := s.tx.Run(ctx, "remove achievement", `DELETE FROM affairs.achievement WHERE unit_id=tenancy.current_unit() AND id=$1`, id)
	return err
}
