package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/course/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/course/internal/domain"
)

const (
	sessionColumns = `SELECT s.id,s.cohort_id,s.day,s.begins,s.minutes,s.mode,s.tutor_id,s.topic,s.place,s.version,s.cancelled_at IS NOT NULL,coalesce(s.reason,'')`
	sessions       = sessionColumns + ` FROM course.session s WHERE s.unit_id=tenancy.current_unit()`
	inOrder        = ` ORDER BY s.day,s.begins,s.id`
	// unmarked is true while somebody who was in the group that day has no attendance.
	unmarked = `EXISTS (SELECT 1 FROM course.learner l WHERE (l.unit_id,l.cohort_id)=(s.unit_id,s.cohort_id) AND l.joined_on<=s.day AND (l.left_on IS NULL OR l.left_on>s.day)
 AND NOT EXISTS (SELECT 1 FROM course.attendance m WHERE (m.unit_id,m.session_id,m.learner_id)=(s.unit_id,s.id,l.id)))`
)

func (s session) Sessions(ctx context.Context, cohort value.ID) ([]d.Session, error) {
	return db.List(ctx, s.tx, "read sessions", sessions+` AND s.cohort_id=$1`+inOrder, []any{cohort}, pgx.RowToStructByPos[d.Session])
}

func (s session) Lesson(ctx context.Context, id value.ID) (d.Session, error) {
	return one(db.List(ctx, s.tx, "read session", sessions+` AND s.id=$1 FOR UPDATE`, []any{id}, pgx.RowToStructByPos[d.Session]))
}

func (s session) Lessons(ctx context.Context, staff *value.ID, today, until value.Date) ([]a.LessonRow, error) {
	return db.List(ctx, s.tx, "read agenda", `SELECT x.*,c.name,p.name,
 (SELECT count(*)::integer FROM course.learner l WHERE l.unit_id=c.unit_id AND l.cohort_id=c.id AND l.joined_on<=x.day AND (l.left_on IS NULL OR l.left_on>x.day)) FROM (`+
		sessionColumns+`,`+unmarked+` AS unmarked FROM course.session s WHERE s.unit_id=tenancy.current_unit() AND s.cancelled_at IS NULL AND ($1::uuid IS NULL OR s.tutor_id=$1) AND s.day<=$3) x
 JOIN course.cohort c ON c.unit_id=tenancy.current_unit() AND c.id=x.cohort_id JOIN course.programme p ON (p.unit_id,p.id)=(c.unit_id,c.programme_id)
 WHERE x.day>=$2 OR x.unmarked ORDER BY x.day,x.begins,x.id LIMIT 1000`, []any{staff, today, until}, func(row pgx.CollectableRow) (a.LessonRow, error) {
		var r a.LessonRow
		return r, db.Doing("scan agenda", row.Scan(&r.ID, &r.Session.Cohort, &r.Day, &r.Begins, &r.Minutes, &r.Mode, &r.Tutor, &r.Topic, &r.Place, &r.Version, &r.Cancelled, &r.Reason, &r.Unmarked, &r.Cohort, &r.Programme, &r.Learners))
	})
}

func (s session) HoldTutor(ctx context.Context, staff value.ID) error {
	return s.hold(ctx, "tutor", staff)
}

func (s session) SessionsOf(ctx context.Context, tutor value.ID, from, to value.Date) ([]d.Session, error) {
	return db.List(ctx, s.tx, "read sessions of a tutor", sessions+` AND s.tutor_id=$1 AND s.day BETWEEN $2 AND $3 AND s.cancelled_at IS NULL`+inOrder, []any{tutor, from, to}, pgx.RowToStructByPos[d.Session])
}

func (s session) AddSessions(ctx context.Context, rows []d.Session, by value.ID, at time.Time) error {
	for _, x := range rows {
		if _, err := s.tx.Run(ctx, "plan session", `INSERT INTO course.session(id,cohort_id,day,begins,minutes,mode,tutor_id,topic,place,planned_by,planned_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`,
			x.ID, x.Cohort, x.Day, x.Begins, x.Minutes, x.Mode, x.Tutor, x.Topic, x.Place, by, at); err != nil {
			return err
		}
	}
	return nil
}

func (s session) CancelSession(ctx context.Context, id value.ID, reason string, by value.ID, at time.Time) error {
	_, err := s.tx.Run(ctx, "cancel session", `UPDATE course.session SET cancelled_at=$2,cancelled_by=$3,reason=$4 WHERE unit_id=tenancy.current_unit() AND id=$1`, id, at, by, reason)
	return err
}

func (s session) Marks(ctx context.Context, cohort value.ID) (d.Marks, error) {
	out := d.Marks{}
	_, err := db.List(ctx, s.tx, "read attendance", `SELECT m.session_id,m.learner_id,m.status FROM course.attendance m JOIN course.learner l ON (l.unit_id,l.id)=(m.unit_id,m.learner_id)
 WHERE m.unit_id=tenancy.current_unit() AND l.cohort_id=$1`, []any{cohort}, func(row pgx.CollectableRow) (struct{}, error) {
		var session, learner value.ID
		var status string
		err := row.Scan(&session, &learner, &status)
		if out[session] == nil {
			out[session] = map[value.ID]string{}
		}
		out[session][learner] = status
		return struct{}{}, db.Doing("scan attendance", err)
	})
	return out, err
}

func (s session) SaveMarks(ctx context.Context, id value.ID, version int32, marks map[value.ID]string, by value.ID, at time.Time) error {
	n, err := s.tx.Run(ctx, "record session", `UPDATE course.session SET version=version+1,recorded_by=$3,recorded_at=$4 WHERE unit_id=tenancy.current_unit() AND id=$1 AND version=$2`, id, version, by, at)
	if err != nil {
		return err
	}
	if n == 0 {
		now, err := s.Lesson(ctx, id)
		if err != nil {
			return err
		}
		return &d.VersionError{Current: now.Version}
	}
	ids, statuses := make([]value.ID, 0, len(marks)), make([]string, 0, len(marks))
	for learner, status := range marks {
		ids, statuses = append(ids, learner), append(statuses, status)
	}
	_, err = s.tx.Run(ctx, "save attendance", `INSERT INTO course.attendance(session_id,learner_id,status) SELECT $1,x.learner,x.status FROM unnest($2::uuid[],$3::text[]) AS x(learner,status)
 ON CONFLICT (unit_id,session_id,learner_id) DO UPDATE SET status=excluded.status`, id, ids, statuses)
	return err
}
