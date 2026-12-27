package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/learning/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/learning/internal/domain"
)

const assignmentColumns = "g.id,g.teaching_id,g.class_group_id,g.semester_id,g.title,g.topic,g.instructions,g.given_on,g.due_on,g.scored,g.recorded,g.created_at,g.version,g.sent_version,g.sent_at"

func into(g *d.Assignment) []any {
	return []any{&g.ID, &g.Teaching, &g.Class, &g.Semester, &g.Title, &g.Topic, &g.Instructions, &g.GivenOn, &g.DueOn, &g.Scored, &g.Recorded, &g.CreatedAt, &g.Version, &g.SentVersion, &g.SentAt}
}

const progressColumns = assignmentColumns + `,(count(*) FILTER (WHERE w.state IN ('handed_in','late')))::int,(count(*) FILTER (WHERE w.state='missing'))::int,
 (count(*) FILTER (WHERE w.state IN ('handed_in','late') AND w.score IS NULL AND g.scored))::int`

const progressFrom = ` FROM learning.assignment g LEFT JOIN learning.submission w ON (w.unit_id,w.assignment_id)=(g.unit_id,g.id) `

func scanProgress(row pgx.CollectableRow) (a.Progress, error) {
	var p a.Progress
	err := row.Scan(append(into(&p.Assignment), &p.HandedIn, &p.Missing, &p.Unscored)...)
	return p, db.Doing("scan assignment", err)
}

func (s session) Assignments(ctx context.Context, f a.AssignmentFilter) ([]a.Progress, error) {
	return db.List(ctx, s.tx, "read assignments", `SELECT `+progressColumns+progressFrom+`WHERE g.unit_id=`+db.ReadableUnit+`
 AND ($1 OR g.teaching_id=ANY($2::uuid[])) AND g.semester_id=$3 AND ($4::uuid=`+nobody+` OR g.id<$4) GROUP BY g.id ORDER BY g.id DESC LIMIT $5`,
		[]any{f.All, f.Teaching, f.Semester, f.Before, f.Limit}, scanProgress)
}

func (s session) AssignmentsByKey(ctx context.Context, teaching []value.ID, key string) ([]a.Progress, error) {
	return db.List(ctx, s.tx, "read assignments of a key", `SELECT `+progressColumns+progressFrom+`WHERE g.unit_id=tenancy.current_unit()
 AND g.teaching_id=ANY($1::uuid[]) AND g.submission_key=$2 GROUP BY g.id ORDER BY g.id`, []any{teaching, key}, scanProgress)
}

func (s session) Assignment(ctx context.Context, id value.ID, lock bool) (d.Assignment, error) {
	query := `SELECT ` + assignmentColumns + ` FROM learning.assignment g WHERE g.unit_id=` + db.ReadableUnit + ` AND g.id=$1`
	if lock {
		query += " FOR UPDATE"
	}
	var out d.Assignment
	err := s.tx.QueryRow(ctx, query, id).Scan(into(&out)...)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, d.ErrNotFound
	}
	return out, db.Doing("read assignment", err)
}

func (s session) AddAssignments(ctx context.Context, rows []d.Assignment, key string) (int, error) {
	added := 0
	for _, g := range rows {
		n, err := s.tx.Run(ctx, "add assignment", `INSERT INTO learning.assignment(id,teaching_id,class_group_id,semester_id,title,topic,instructions,given_on,due_on,scored,submission_key,created_at)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12) ON CONFLICT (unit_id,teaching_id,submission_key) DO NOTHING`,
			g.ID, g.Teaching, g.Class, g.Semester, g.Title, g.Topic, g.Instructions, g.GivenOn, g.DueOn, g.Scored, key, g.CreatedAt)
		if err != nil {
			return added, err
		}
		added += int(n)
	}
	return added, nil
}

func (s session) SaveAssignment(ctx context.Context, g *d.Assignment) error {
	return db.Doing("save assignment", s.tx.QueryRow(ctx, `UPDATE learning.assignment SET title=$2,topic=$3,instructions=$4,given_on=$5,due_on=$6,scored=$7,sent_version=$8,sent_at=$9,recorded=$10,version=version+1
 WHERE unit_id=tenancy.current_unit() AND id=$1 RETURNING version`, g.ID, g.Title, g.Topic, g.Instructions, g.GivenOn, g.DueOn, g.Scored, g.SentVersion, g.SentAt, g.Recorded).Scan(&g.Version))
}

func (s session) RemoveAssignment(ctx context.Context, id value.ID) error {
	_, err := s.tx.Run(ctx, "remove assignment", `DELETE FROM learning.assignment WHERE unit_id=tenancy.current_unit() AND id=$1`, id)
	return err
}

func (s session) Work(ctx context.Context, assignment value.ID) (map[value.ID]d.Work, error) {
	rows, err := db.List(ctx, s.tx, "read work", `SELECT student_id,state,score FROM learning.submission WHERE unit_id=`+db.ReadableUnit+` AND assignment_id=$1`, []any{assignment},
		func(row pgx.CollectableRow) (d.Work, error) {
			var w d.Work
			err := row.Scan(&w.Student, &w.State, &w.Score)
			return w, db.Doing("scan work", err)
		})
	out := make(map[value.ID]d.Work, len(rows))
	for _, w := range rows {
		out[w.Student] = w
	}
	return out, err
}

func (s session) SaveWork(ctx context.Context, assignment value.ID, rows []d.Work) error {
	var gone, students []value.ID
	var states []string
	var scores []*int32
	for _, w := range rows {
		if w.State == "" {
			gone = append(gone, w.Student)
			continue
		}
		students, states, scores = append(students, w.Student), append(states, w.State), append(scores, w.Score)
	}
	if len(gone) > 0 {
		if _, err := s.tx.Run(ctx, "clear work", `DELETE FROM learning.submission WHERE unit_id=tenancy.current_unit() AND assignment_id=$1 AND student_id=ANY($2::uuid[])`, assignment, gone); err != nil {
			return err
		}
	}
	_, err := s.tx.Run(ctx, "save work", `INSERT INTO learning.submission(assignment_id,student_id,state,score) SELECT $1,u,t,n FROM unnest($2::uuid[],$3::text[],$4::int[]) AS x(u,t,n)
 ON CONFLICT (unit_id,assignment_id,student_id) DO UPDATE SET state=excluded.state,score=excluded.score`, assignment, students, states, scores)
	return err
}
