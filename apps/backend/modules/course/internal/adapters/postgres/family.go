package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/course/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/course/internal/domain"
)

// ChildCourses asks functions that know the child of the request; the tables themselves are closed to families.
func (s Store) ChildCourses(ctx context.Context) (out []a.ChildCourse, err error) {
	scores := map[value.ID]map[value.ID]int32{}
	var lessons []childSession
	var papers []d.Certificate
	err = db.InTenantTx(ctx, s.Pool, "read a child's courses", func(tx db.TenantTx) error {
		if out, err = db.List(ctx, tx, "read groups of a child", `SELECT id,joined_on,left_on,cohort_id,cohort,starts_on,ends_on,programme,kind,materials,pass,share,credits FROM course.family_courses()`, nil, scanChildCourse); err != nil {
			return err
		}
		if lessons, err = db.List(ctx, tx, "read sessions of a child", `SELECT learner_id,id,day,begins,minutes,mode,topic,place,version,status FROM course.family_sessions()`, nil, scanChildSession); err != nil {
			return err
		}
		if _, err = db.List(ctx, tx, "read scores of a child", `SELECT learner_id,material_id,score FROM course.family_scores()`, nil, scoreInto(scores)); err != nil {
			return err
		}
		papers, err = db.List(ctx, tx, "read certificates of a child", `SELECT id,learner_id,number,kind,issued_on,content,false,'' FROM course.family_certificates()`, nil, pgx.RowToStructByPos[d.Certificate])
		return err
	})
	for i := range out {
		c := &out[i]
		c.Scores = scores[c.Learner.ID]
		for _, x := range lessons {
			if x.learner == c.Learner.ID {
				c.Sessions = append(c.Sessions, x.Session)
				c.Marks[x.ID] = x.status
			}
		}
		for _, p := range papers {
			if p.Learner == c.Learner.ID {
				c.Certificate = &p
			}
		}
	}
	return out, err
}

func scanChildCourse(row pgx.CollectableRow) (a.ChildCourse, error) {
	c := a.ChildCourse{Marks: map[value.ID]string{}}
	p := &c.Programme
	return c, db.Doing("scan group of a child", row.Scan(&c.Learner.ID, &c.Learner.Joined, &c.Learner.Left, &c.Cohort.ID, &c.Cohort.Name, &c.Cohort.Starts, &c.Cohort.Ends, &p.Name, &p.Kind, &p.Materials, &p.Pass, &p.Share, &p.Credits))
}

type childSession struct {
	d.Session
	learner value.ID
	status  string
}

func scanChildSession(row pgx.CollectableRow) (childSession, error) {
	var x childSession
	return x, db.Doing("scan session of a child", row.Scan(&x.learner, &x.ID, &x.Day, &x.Begins, &x.Minutes, &x.Mode, &x.Topic, &x.Place, &x.Version, &x.status))
}
