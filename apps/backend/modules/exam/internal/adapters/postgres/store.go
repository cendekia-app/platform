// Package postgres keeps questions, papers and answers under the caller's tenant scope.
package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	a "github.com/cendekia-app/platform/apps/backend/modules/exam/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/exam/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/grading"
)

// Trail records a write in the caller's transaction.
type Trail interface {
	Record(context.Context, pgx.Tx, audit.Entry) error
}

type Store struct {
	SendMarks func(context.Context, pgx.Tx, a.Marks) (int, error)
	Pool      *pgxpool.Pool
	Audit     Trail
}

type session struct {
	Store
	tx db.TenantTx
}

func (s session) Rubrics() grading.RubricUses { return grading.Rubrics(s.tx) }

func (s session) Send(ctx context.Context, m a.Marks) (int, error) {
	return s.SendMarks(ctx, s.tx, m)
}

func (s Store) Within(ctx context.Context, write bool, fn func(a.Session) error) error {
	if write && s.Audit == nil {
		return d.ErrUnavailable
	}
	return db.InTenantTx(ctx, s.Pool, "exam transaction", func(tx db.TenantTx) error { return fn(session{s, tx}) })
}

const nobody = "'00000000-0000-0000-0000-000000000000'"

const questionColumns = "q.id,q.author_id,q.subject_id,q.grade,q.topic,q.indicator,q.kind,q.content,q.shared,q.archived,q.created_at,q.version"

func scanQuestion(row pgx.CollectableRow) (d.Question, error) {
	var q d.Question
	err := row.Scan(&q.ID, &q.Author, &q.Subject, &q.Grade, &q.Topic, &q.Indicator, &q.Kind, &q.Content, &q.Shared, &q.Archived, &q.CreatedAt, &q.Version)
	return q, db.Doing("scan question", err)
}

func (s session) Questions(ctx context.Context, f a.QuestionFilter) ([]d.Question, error) {
	return db.List(ctx, s.tx, "read questions", `SELECT `+questionColumns+` FROM exam.question q WHERE q.unit_id=`+db.ReadableUnit+`
 AND (q.author_id=$1 OR NOT $2 AND ($3 OR q.shared AND q.subject_id=ANY($4::uuid[])))
 AND ($5::uuid[] IS NULL OR q.id=ANY($5)) AND ($6::uuid=`+nobody+` OR q.subject_id=$6)
 AND ($7='' OR q.grade=$7) AND ($8='' OR q.kind=$8) AND ($9='' OR q.topic ILIKE $9 OR q.content->>'text' ILIKE $9)
 AND ($10 OR q.archived=$11) AND ($12::uuid=`+nobody+` OR q.id<$12) ORDER BY q.id DESC LIMIT $13`,
		[]any{f.Reader.Staff, f.Mine, f.Reader.All, f.Subjects, f.IDs, f.Subject, f.Grade, f.Kind, db.Containing(f.Search), f.WithArchived, f.Archived, f.Before, f.Limit}, scanQuestion)
}

func (s session) AddQuestions(ctx context.Context, rows []d.Question, key value.Submission) (bool, error) {
	first := rows[0]
	if _, err := s.tx.Run(ctx, "expire question submission", `UPDATE exam.question SET submission_key=NULL, submitted=NULL
 WHERE unit_id=tenancy.current_unit() AND author_id=$1 AND submission_key=$2 AND created_at <= $3`, first.Author, key.Key, key.ExpireThrough(first.CreatedAt)); err != nil {
		return false, err
	}
	batch := &pgx.Batch{}
	for i, q := range rows {
		batch.Queue(`INSERT INTO exam.question(id,author_id,subject_id,grade,topic,indicator,kind,content,shared,submission_key,ordinal,created_at,request_hash,submitted)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14) ON CONFLICT (unit_id,author_id,submission_key,ordinal) DO NOTHING`,
			q.ID, q.Author, q.Subject, q.Grade, q.Topic, q.Indicator, q.Kind, q.Content, q.Shared, key.Key, i, q.CreatedAt, key.Hash[:], q)
	}
	results := s.tx.SendBatch(ctx, batch)
	var added int64
	for range rows {
		tag, err := results.Exec()
		if err != nil {
			return false, db.Doing("add question", errors.Join(err, results.Close()))
		}
		added += tag.RowsAffected()
	}
	if err := results.Close(); err != nil {
		return false, db.Doing("add questions", err)
	}
	if added != 0 && added != int64(len(rows)) {
		return false, d.ErrKeyReused
	}
	return added > 0, nil
}

func (s session) QuestionsByKey(ctx context.Context, author value.ID, key value.Submission) ([]d.Question, error) {
	return db.List(ctx, s.tx, "read questions of a key", `SELECT request_hash,submitted FROM exam.question WHERE unit_id=tenancy.current_unit()
 AND author_id=$1 AND submission_key=$2 ORDER BY ordinal`, []any{author, key.Key}, func(row pgx.CollectableRow) (d.Question, error) {
		var hash []byte
		var q d.Question
		if err := row.Scan(&hash, &q); err != nil {
			return q, db.Doing("read submitted question", err)
		}
		if !key.Matches(hash) {
			return q, d.ErrKeyReused
		}
		return q, nil
	})
}

func (s session) SaveQuestion(ctx context.Context, q d.Question) error {
	n, err := s.tx.Run(ctx, "save question", `UPDATE exam.question SET subject_id=$2,grade=$3,topic=$4,indicator=$5,kind=$6,content=$7,shared=$8,archived=$9,version=$10
 WHERE unit_id=tenancy.current_unit() AND id=$1 AND version=$10-1`, q.ID, q.Subject, q.Grade, q.Topic, q.Indicator, q.Kind, q.Content, q.Shared, q.Archived, q.Version)
	if err == nil && n == 0 {
		return &d.VersionError{Current: q.Version}
	}
	return err
}

const paperColumns = "p.id,p.author_id,p.subject_id,p.grade,p.title,p.minutes,p.instructions,p.shared,p.status,p.created_at,p.version"

func scanPaper(row pgx.CollectableRow) (d.Paper, error) {
	var p d.Paper
	err := row.Scan(&p.ID, &p.Author, &p.Subject, &p.Grade, &p.Title, &p.Minutes, &p.Instructions, &p.Shared, &p.Status, &p.CreatedAt, &p.Version)
	return p, db.Doing("scan paper", err)
}

func (s session) Papers(ctx context.Context, f a.PaperFilter) ([]d.Paper, error) {
	lock := ""
	if f.Lock {
		lock = " FOR UPDATE"
	}
	return db.List(ctx, s.tx, "read papers", `SELECT `+paperColumns+` FROM exam.paper p WHERE p.unit_id=`+db.ReadableUnit+`
 AND (p.author_id=$1 OR $2 OR p.shared AND p.status='final' AND p.subject_id=ANY($3::uuid[]))
 AND ($4::uuid=`+nobody+` OR p.id=$4) AND ($5::uuid=`+nobody+` OR p.id<$5)
 ORDER BY p.id DESC LIMIT $6`+lock, []any{f.Reader.Staff, f.Reader.All, f.Subjects, f.ID, f.Before, f.Limit}, scanPaper)
}

func (s session) AddPaper(ctx context.Context, p d.Paper, key string) (bool, error) {
	n, err := s.tx.Run(ctx, "add paper", `INSERT INTO exam.paper(id,author_id,subject_id,grade,title,minutes,instructions,shared,submission_key,created_at)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) ON CONFLICT (unit_id,author_id,submission_key) DO NOTHING`,
		p.ID, p.Author, p.Subject, p.Grade, p.Title, p.Minutes, p.Instructions, p.Shared, key, p.CreatedAt)
	return n > 0, err
}

func (s session) PaperByKey(ctx context.Context, author value.ID, key string) (d.Paper, error) {
	rows, err := db.List(ctx, s.tx, "read paper of a key", `SELECT `+paperColumns+` FROM exam.paper p WHERE p.unit_id=tenancy.current_unit() AND p.author_id=$1 AND p.submission_key=$2`,
		[]any{author, key}, scanPaper)
	if err != nil || len(rows) == 0 {
		return d.Paper{}, errors.Join(err, d.ErrNotFound)
	}
	return rows[0], nil
}

// frozen is the part of a question that a final paper keeps.
type frozen struct {
	Topic     string    `json:"topic"`
	Indicator string    `json:"indicator,omitempty"`
	Kind      string    `json:"kind"`
	Content   d.Content `json:"content"`
}

func (s session) Items(ctx context.Context, paper value.ID) ([]d.Item, error) {
	return db.List(ctx, s.tx, "read paper items", `SELECT i.id,i.points,i.frozen,`+questionColumns+` FROM exam.paper_item i
 JOIN exam.question q ON (q.unit_id,q.id)=(i.unit_id,i.question_id) WHERE i.unit_id=`+db.ReadableUnit+` AND i.paper_id=$1 ORDER BY i.position`, []any{paper},
		func(row pgx.CollectableRow) (d.Item, error) {
			var i d.Item
			var f *frozen
			q := &i.Question
			err := row.Scan(&i.ID, &i.Points, &f, &q.ID, &q.Author, &q.Subject, &q.Grade, &q.Topic, &q.Indicator, &q.Kind, &q.Content, &q.Shared, &q.Archived, &q.CreatedAt, &q.Version)
			if f != nil {
				q.Topic, q.Indicator, q.Kind, q.Content = f.Topic, f.Indicator, f.Kind, f.Content
			}
			return i, db.Doing("scan paper item", err)
		})
}

func (s session) SavePaper(ctx context.Context, p *d.Paper) error {
	return db.Doing("save paper", s.tx.QueryRow(ctx, `UPDATE exam.paper SET grade=$2,title=$3,minutes=$4,instructions=$5,shared=$6,status=$7,version=version+1
 WHERE unit_id=tenancy.current_unit() AND id=$1 RETURNING version`, p.ID, p.Grade, p.Title, p.Minutes, p.Instructions, p.Shared, p.Status).Scan(&p.Version))
}

func (s session) SaveItems(ctx context.Context, p d.Paper) error {
	n := len(p.Items)
	ids, questions, points := make([]value.ID, n), make([]value.ID, n), make([]int32, n)
	for i, x := range p.Items {
		ids[i], questions[i], points[i] = x.ID, x.Question.ID, x.Points
	}
	if _, err := s.tx.Run(ctx, "remove paper items", `DELETE FROM exam.paper_item WHERE unit_id=tenancy.current_unit() AND paper_id=$1 AND id<>ALL($2::uuid[])`, p.ID, ids); err != nil {
		return err
	}
	_, err := s.tx.Run(ctx, "save paper items", `INSERT INTO exam.paper_item(id,paper_id,question_id,points,position)
 SELECT i,$1,q,s,n FROM unnest($2::uuid[],$3::uuid[],$4::int[]) WITH ORDINALITY AS x(i,q,s,n)
 ON CONFLICT (id) DO UPDATE SET points=excluded.points,position=excluded.position`, p.ID, ids, questions, points)
	return err
}

func (s session) Freeze(ctx context.Context, p d.Paper, on bool) error {
	if !on {
		_, err := s.tx.Run(ctx, "open paper items", `UPDATE exam.paper_item SET frozen=NULL WHERE unit_id=tenancy.current_unit() AND paper_id=$1`, p.ID)
		return err
	}
	ids, copies := make([]value.ID, len(p.Items)), make([]string, len(p.Items))
	for i, x := range p.Items {
		c, err := json.Marshal(frozen{x.Question.Topic, x.Question.Indicator, x.Question.Kind, x.Question.Content})
		if err != nil {
			return db.Doing("copy question", err)
		}
		ids[i], copies[i] = x.ID, string(c)
	}
	_, err := s.tx.Run(ctx, "freeze paper items", `UPDATE exam.paper_item i SET frozen=x.c::jsonb FROM unnest($1::uuid[],$2::text[]) AS x(i,c)
 WHERE i.unit_id=tenancy.current_unit() AND i.id=x.i`, ids, copies)
	return err
}

func (s session) RemovePaper(ctx context.Context, id value.ID) error {
	_, err := s.tx.Run(ctx, "remove paper", `DELETE FROM exam.paper WHERE unit_id=tenancy.current_unit() AND id=$1`, id)
	return err
}

const sittingColumns = `s.id,s.paper_id,s.teaching_id,s.class_group_id,s.semester_id,s.held_on,s.version,s.sent_version,s.sent_at,
 CASE WHEN s.on_screen THEN jsonb_build_object('Opens',s.opens_at,'Closes',s.closes_at,'Shuffled',s.shuffled,'Guard',s.guard,'Code',exam.code_at(s.code,s.id,s.guard,now())) END`

func sittingInto(s *d.Sitting) []any {
	return []any{&s.ID, &s.Paper, &s.Teaching, &s.Class, &s.Semester, &s.HeldOn, &s.Version, &s.SentVersion, &s.SentAt, &s.Screen}
}

func (s session) Sittings(ctx context.Context, papers []value.ID) ([]a.Progress, error) {
	return db.List(ctx, s.tx, "read sittings", `SELECT `+sittingColumns+`,(SELECT count(*)::int FROM (SELECT t.student_id FROM exam.attempt t WHERE (t.unit_id,t.sitting_id)=(s.unit_id,s.id)
 UNION SELECT t.student_id FROM exam.seat t WHERE (t.unit_id,t.sitting_id)=(s.unit_id,s.id)) x)
 FROM exam.sitting s WHERE s.unit_id=`+db.ReadableUnit+` AND s.paper_id=ANY($1::uuid[]) ORDER BY s.held_on,s.id`, []any{papers},
		func(row pgx.CollectableRow) (a.Progress, error) {
			var p a.Progress
			err := row.Scan(append(sittingInto(&p.Sitting), &p.Started)...)
			return p, db.Doing("scan sitting", err)
		})
}

func (s session) Sitting(ctx context.Context, id value.ID, lock bool) (d.Sitting, error) {
	query := `SELECT ` + sittingColumns + ` FROM exam.sitting s WHERE s.unit_id=` + db.ReadableUnit + ` AND s.id=$1`
	if lock {
		query += " FOR UPDATE"
	}
	var out d.Sitting
	err := s.tx.QueryRow(ctx, query, id).Scan(sittingInto(&out)...)
	return out, found("read sitting", err)
}

// screenColumns are empty for a sitting on paper.
type screenColumns struct {
	on, shuffled  bool
	opens, closes *time.Time
	code          *string
	guard         string
}

func onScreen(x d.Sitting) screenColumns {
	if x.Screen == nil {
		return screenColumns{guard: d.Unguarded}
	}
	return screenColumns{on: true, shuffled: x.Screen.Shuffled, opens: &x.Screen.Opens, closes: &x.Screen.Closes, code: &x.Screen.Code, guard: x.Screen.Guard}
}

func (s session) AddSitting(ctx context.Context, x d.Sitting) (bool, error) {
	hours := onScreen(x)
	n, err := s.tx.Run(ctx, "add sitting", `INSERT INTO exam.sitting(id,paper_id,teaching_id,class_group_id,semester_id,held_on,on_screen,opens_at,closes_at,shuffled,code,guard)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12) ON CONFLICT (unit_id,paper_id,teaching_id) DO NOTHING`,
		x.ID, x.Paper, x.Teaching, x.Class, x.Semester, x.HeldOn, hours.on, hours.opens, hours.closes, hours.shuffled, hours.code, hours.guard)
	return n > 0, err
}

func (s session) RemoveSitting(ctx context.Context, id value.ID) error {
	_, err := s.tx.Run(ctx, "remove sitting", `DELETE FROM exam.sitting WHERE unit_id=tenancy.current_unit() AND id=$1`, id)
	return err
}

func (s session) SaveSitting(ctx context.Context, x *d.Sitting) error {
	hours := onScreen(*x)
	return db.Doing("save sitting", s.tx.QueryRow(ctx, `UPDATE exam.sitting SET version=version+1,sent_version=$2,sent_at=$3,held_on=$4,on_screen=$5,opens_at=$6,closes_at=$7,shuffled=$8,code=CASE WHEN $5 THEN coalesce(code,$9) END,guard=$10
 WHERE unit_id=tenancy.current_unit() AND id=$1 RETURNING version`, x.ID, x.SentVersion, x.SentAt, x.HeldOn, hours.on, hours.opens, hours.closes, hours.shuffled, hours.code, hours.guard).Scan(&x.Version))
}

func (s session) Results(ctx context.Context, sitting value.ID) (map[value.ID]d.Result, error) {
	out := map[value.ID]d.Result{}
	_, err := db.List(ctx, s.tx, "read answers", `SELECT t.student_id,t.absent,r.item_id,r.answer,r.points FROM exam.attempt t
 LEFT JOIN exam.response r ON (r.unit_id,r.sitting_id,r.student_id)=(t.unit_id,t.sitting_id,t.student_id)
 WHERE t.unit_id=`+db.ReadableUnit+` AND t.sitting_id=$1`, []any{sitting}, func(row pgx.CollectableRow) (struct{}, error) {
		var student value.ID
		var absent bool
		var item *value.ID
		var answer *string
		var points *int32
		if err := row.Scan(&student, &absent, &item, &answer, &points); err != nil {
			return struct{}{}, db.Doing("scan answer", err)
		}
		r, ok := out[student]
		if !ok {
			r = d.Result{Student: student, Absent: absent, Responses: map[value.ID]d.Response{}}
			out[student] = r
		}
		if item != nil {
			r.Responses[*item] = d.Response{Item: *item, Answer: *answer, Points: *points}
		}
		return struct{}{}, nil
	})
	return out, err
}

func (s session) SaveResults(ctx context.Context, sitting value.ID, changes []a.PupilAnswers) error {
	batch := &pgx.Batch{}
	for _, c := range changes {
		batch.Queue(`INSERT INTO exam.attempt(sitting_id,student_id,absent) VALUES($1,$2,$3)
 ON CONFLICT (unit_id,sitting_id,student_id) DO UPDATE SET absent=excluded.absent`, sitting, c.Student, c.Absent)
		if c.Absent {
			batch.Queue(`DELETE FROM exam.response WHERE unit_id=tenancy.current_unit() AND sitting_id=$1 AND student_id=$2`, sitting, c.Student)
			continue
		}
		if len(c.Clear) > 0 {
			batch.Queue(`DELETE FROM exam.response WHERE unit_id=tenancy.current_unit() AND sitting_id=$1 AND student_id=$2 AND item_id=ANY($3::uuid[])`, sitting, c.Student, c.Clear)
		}
		if n := len(c.Save); n > 0 {
			items, answers, points := make([]value.ID, n), make([]string, n), make([]int32, n)
			for i, r := range c.Save {
				items[i], answers[i], points[i] = r.Item, r.Answer, r.Points
			}
			batch.Queue(`INSERT INTO exam.response(sitting_id,student_id,item_id,answer,points)
 SELECT $1,$2,i,w,p FROM unnest($3::uuid[],$4::text[],$5::int[]) AS x(i,w,p)
 ON CONFLICT (unit_id,sitting_id,student_id,item_id) DO UPDATE SET answer=excluded.answer,points=excluded.points`, sitting, c.Student, items, answers, points)
		}
	}
	return db.Doing("save answers", s.tx.SendBatch(ctx, batch).Close())
}

func (s session) Record(ctx context.Context, c a.Change) error {
	changes, err := audit.NewValues(c.Fields)
	if err != nil {
		return db.Doing("audit exam", err)
	}
	return db.Doing("audit exam", s.Audit.Record(ctx, s.tx, audit.Entry{Action: c.Action, TargetType: c.Target, TargetID: c.ID, Changes: changes}))
}
