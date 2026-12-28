// Package postgres keeps questions, papers and answers under the caller's tenant scope.
package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	a "github.com/cendekia-app/platform/apps/backend/modules/exam/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/exam/internal/domain"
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
	tx pgx.Tx
}

func (s session) Send(ctx context.Context, m a.Marks) (int, error) {
	return s.SendMarks(ctx, s.tx, m)
}

func (s Store) Within(ctx context.Context, write bool, fn func(a.Session) error) error {
	if write && s.Audit == nil {
		return d.ErrUnavailable
	}
	err := pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		return fn(session{s, tx})
	})
	if err != nil {
		return fmt.Errorf("exam transaction: %w", err)
	}
	return nil
}

func failed(what string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", what, err)
}

// readable names the caller's unit in a read, where tenancy.current_unit() is NULL for a read-only scope.
const readable = "(SELECT coalesce(tenancy.current_unit(),(tenancy.readable_units())[1]))"

func (s session) exec(ctx context.Context, what, query string, args ...any) (int64, error) {
	tag, err := s.tx.Exec(ctx, query, args...)
	return tag.RowsAffected(), failed(what, err)
}

func collect[T any](ctx context.Context, s session, what, query string, args []any, scan pgx.RowToFunc[T]) ([]T, error) {
	rows, err := s.tx.Query(ctx, query, args...)
	if err != nil {
		return nil, failed(what, err)
	}
	out, err := pgx.CollectRows(rows, scan)
	return out, failed(what, err)
}

const questionColumns = "q.id,q.author_id,q.subject_id,q.grade,q.topic,q.indicator,q.kind,q.content,q.shared,q.archived,q.created_at,q.version"

func scanQuestion(row pgx.CollectableRow) (d.Question, error) {
	var q d.Question
	err := row.Scan(&q.ID, &q.Author, &q.Subject, &q.Grade, &q.Topic, &q.Indicator, &q.Kind, &q.Content, &q.Shared, &q.Archived, &q.CreatedAt, &q.Version)
	return q, failed("scan question", err)
}

// pattern matches a word anywhere, with the signs of LIKE taken literally.
func pattern(search string) string {
	if search = strings.TrimSpace(search); search == "" {
		return ""
	}
	return "%" + strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(search) + "%"
}

func (s session) Questions(ctx context.Context, f a.QuestionFilter) ([]d.Question, error) {
	return collect(ctx, s, "read questions", `SELECT `+questionColumns+` FROM exam.question q WHERE q.unit_id=`+readable+`
 AND (q.author_id=$1 OR NOT $2 AND ($3 OR q.shared AND q.subject_id=ANY($4::uuid[])))
 AND ($5::uuid[] IS NULL OR q.id=ANY($5)) AND ($6::uuid='00000000-0000-0000-0000-000000000000' OR q.subject_id=$6)
 AND ($7='' OR q.grade=$7) AND ($8='' OR q.kind=$8) AND ($9='' OR q.topic ILIKE $9 OR q.content->>'text' ILIKE $9)
 AND ($10 OR q.archived=$11) AND ($12::uuid='00000000-0000-0000-0000-000000000000' OR q.id<$12) ORDER BY q.id DESC LIMIT $13`,
		[]any{f.Reader.Staff, f.Mine, f.Reader.All, f.Subjects, f.IDs, f.Subject, f.Grade, f.Kind, pattern(f.Search), f.WithArchived, f.Archived, f.Before, f.Limit}, scanQuestion)
}

func (s session) AddQuestions(ctx context.Context, rows []d.Question, key value.Submission) (bool, error) {
	first := rows[0]
	if _, err := s.exec(ctx, "expire question submission", `UPDATE exam.question SET submission_key=NULL, submitted=NULL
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
			return false, failed("add question", errors.Join(err, results.Close()))
		}
		added += tag.RowsAffected()
	}
	if err := results.Close(); err != nil {
		return false, failed("add questions", err)
	}
	if added != 0 && added != int64(len(rows)) {
		return false, d.ErrKeyReused
	}
	return added > 0, nil
}

func (s session) QuestionsByKey(ctx context.Context, author value.ID, key value.Submission) ([]d.Question, error) {
	return collect(ctx, s, "read questions of a key", `SELECT request_hash,submitted FROM exam.question WHERE unit_id=tenancy.current_unit()
 AND author_id=$1 AND submission_key=$2 ORDER BY ordinal`, []any{author, key.Key}, func(row pgx.CollectableRow) (d.Question, error) {
		var hash []byte
		var q d.Question
		if err := row.Scan(&hash, &q); err != nil {
			return q, failed("read submitted question", err)
		}
		if !key.Matches(hash) {
			return q, d.ErrKeyReused
		}
		return q, nil
	})
}

func (s session) SaveQuestion(ctx context.Context, q d.Question) error {
	n, err := s.exec(ctx, "save question", `UPDATE exam.question SET subject_id=$2,grade=$3,topic=$4,indicator=$5,kind=$6,content=$7,shared=$8,archived=$9,version=$10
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
	return p, failed("scan paper", err)
}

func (s session) Papers(ctx context.Context, f a.PaperFilter) ([]d.Paper, error) {
	lock := ""
	if f.Lock {
		lock = " FOR UPDATE"
	}
	return collect(ctx, s, "read papers", `SELECT `+paperColumns+` FROM exam.paper p WHERE p.unit_id=`+readable+`
 AND (p.author_id=$1 OR $2 OR p.shared AND p.status='final' AND p.subject_id=ANY($3::uuid[]))
 AND ($4::uuid='00000000-0000-0000-0000-000000000000' OR p.id=$4) AND ($5::uuid='00000000-0000-0000-0000-000000000000' OR p.id<$5)
 ORDER BY p.id DESC LIMIT $6`+lock, []any{f.Reader.Staff, f.Reader.All, f.Subjects, f.ID, f.Before, f.Limit}, scanPaper)
}

func (s session) AddPaper(ctx context.Context, p d.Paper, key string) (bool, error) {
	n, err := s.exec(ctx, "add paper", `INSERT INTO exam.paper(id,author_id,subject_id,grade,title,minutes,instructions,shared,submission_key,created_at)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) ON CONFLICT (unit_id,author_id,submission_key) DO NOTHING`,
		p.ID, p.Author, p.Subject, p.Grade, p.Title, p.Minutes, p.Instructions, p.Shared, key, p.CreatedAt)
	return n > 0, err
}

func (s session) PaperByKey(ctx context.Context, author value.ID, key string) (d.Paper, error) {
	rows, err := collect(ctx, s, "read paper of a key", `SELECT `+paperColumns+` FROM exam.paper p WHERE p.unit_id=tenancy.current_unit() AND p.author_id=$1 AND p.submission_key=$2`,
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
	return collect(ctx, s, "read paper items", `SELECT i.id,i.points,i.frozen,`+questionColumns+` FROM exam.paper_item i
 JOIN exam.question q ON (q.unit_id,q.id)=(i.unit_id,i.question_id) WHERE i.unit_id=`+readable+` AND i.paper_id=$1 ORDER BY i.position`, []any{paper},
		func(row pgx.CollectableRow) (d.Item, error) {
			var i d.Item
			var f *frozen
			q := &i.Question
			err := row.Scan(&i.ID, &i.Points, &f, &q.ID, &q.Author, &q.Subject, &q.Grade, &q.Topic, &q.Indicator, &q.Kind, &q.Content, &q.Shared, &q.Archived, &q.CreatedAt, &q.Version)
			if f != nil {
				q.Topic, q.Indicator, q.Kind, q.Content = f.Topic, f.Indicator, f.Kind, f.Content
			}
			return i, failed("scan paper item", err)
		})
}

func (s session) SavePaper(ctx context.Context, p *d.Paper) error {
	return failed("save paper", s.tx.QueryRow(ctx, `UPDATE exam.paper SET grade=$2,title=$3,minutes=$4,instructions=$5,shared=$6,status=$7,version=version+1
 WHERE unit_id=tenancy.current_unit() AND id=$1 RETURNING version`, p.ID, p.Grade, p.Title, p.Minutes, p.Instructions, p.Shared, p.Status).Scan(&p.Version))
}

func (s session) SaveItems(ctx context.Context, p d.Paper) error {
	n := len(p.Items)
	ids, questions, points := make([]value.ID, n), make([]value.ID, n), make([]int32, n)
	for i, x := range p.Items {
		ids[i], questions[i], points[i] = x.ID, x.Question.ID, x.Points
	}
	if _, err := s.exec(ctx, "remove paper items", `DELETE FROM exam.paper_item WHERE unit_id=tenancy.current_unit() AND paper_id=$1 AND id<>ALL($2::uuid[])`, p.ID, ids); err != nil {
		return err
	}
	_, err := s.exec(ctx, "save paper items", `INSERT INTO exam.paper_item(id,paper_id,question_id,points,position)
 SELECT i,$1,q,s,n FROM unnest($2::uuid[],$3::uuid[],$4::int[]) WITH ORDINALITY AS x(i,q,s,n)
 ON CONFLICT (id) DO UPDATE SET points=excluded.points,position=excluded.position`, p.ID, ids, questions, points)
	return err
}

func (s session) Freeze(ctx context.Context, p d.Paper, on bool) error {
	if !on {
		_, err := s.exec(ctx, "open paper items", `UPDATE exam.paper_item SET frozen=NULL WHERE unit_id=tenancy.current_unit() AND paper_id=$1`, p.ID)
		return err
	}
	ids, copies := make([]value.ID, len(p.Items)), make([]string, len(p.Items))
	for i, x := range p.Items {
		c, err := json.Marshal(frozen{x.Question.Topic, x.Question.Indicator, x.Question.Kind, x.Question.Content})
		if err != nil {
			return failed("copy question", err)
		}
		ids[i], copies[i] = x.ID, string(c)
	}
	_, err := s.exec(ctx, "freeze paper items", `UPDATE exam.paper_item i SET frozen=x.c::jsonb FROM unnest($1::uuid[],$2::text[]) AS x(i,c)
 WHERE i.unit_id=tenancy.current_unit() AND i.id=x.i`, ids, copies)
	return err
}

func (s session) RemovePaper(ctx context.Context, id value.ID) error {
	_, err := s.exec(ctx, "remove paper", `DELETE FROM exam.paper WHERE unit_id=tenancy.current_unit() AND id=$1`, id)
	return err
}

const sittingColumns = "s.id,s.paper_id,s.teaching_id,s.class_group_id,s.semester_id,s.held_on,s.version,s.sent_version,s.sent_at"

func sittingInto(s *d.Sitting) []any {
	return []any{&s.ID, &s.Paper, &s.Teaching, &s.Class, &s.Semester, &s.HeldOn, &s.Version, &s.SentVersion, &s.SentAt}
}

func (s session) Sittings(ctx context.Context, papers []value.ID) ([]a.Progress, error) {
	return collect(ctx, s, "read sittings", `SELECT `+sittingColumns+`,(SELECT count(*)::int FROM exam.attempt t WHERE (t.unit_id,t.sitting_id)=(s.unit_id,s.id))
 FROM exam.sitting s WHERE s.unit_id=`+readable+` AND s.paper_id=ANY($1::uuid[]) ORDER BY s.held_on,s.id`, []any{papers},
		func(row pgx.CollectableRow) (a.Progress, error) {
			var p a.Progress
			err := row.Scan(append(sittingInto(&p.Sitting), &p.Started)...)
			return p, failed("scan sitting", err)
		})
}

func (s session) Sitting(ctx context.Context, id value.ID, lock bool) (d.Sitting, error) {
	query := `SELECT ` + sittingColumns + ` FROM exam.sitting s WHERE s.unit_id=` + readable + ` AND s.id=$1`
	if lock {
		query += " FOR UPDATE"
	}
	var out d.Sitting
	err := s.tx.QueryRow(ctx, query, id).Scan(sittingInto(&out)...)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, d.ErrNotFound
	}
	return out, failed("read sitting", err)
}

func (s session) AddSitting(ctx context.Context, x d.Sitting) (bool, error) {
	n, err := s.exec(ctx, "add sitting", `INSERT INTO exam.sitting(id,paper_id,teaching_id,class_group_id,semester_id,held_on) VALUES($1,$2,$3,$4,$5,$6)
 ON CONFLICT (unit_id,paper_id,teaching_id) DO NOTHING`, x.ID, x.Paper, x.Teaching, x.Class, x.Semester, x.HeldOn)
	return n > 0, err
}

func (s session) RemoveSitting(ctx context.Context, id value.ID) error {
	_, err := s.exec(ctx, "remove sitting", `DELETE FROM exam.sitting WHERE unit_id=tenancy.current_unit() AND id=$1`, id)
	return err
}

func (s session) SaveSitting(ctx context.Context, x *d.Sitting) error {
	return failed("save sitting", s.tx.QueryRow(ctx, `UPDATE exam.sitting SET version=version+1,sent_version=$2,sent_at=$3
 WHERE unit_id=tenancy.current_unit() AND id=$1 RETURNING version`, x.ID, x.SentVersion, x.SentAt).Scan(&x.Version))
}

func (s session) Results(ctx context.Context, sitting value.ID) (map[value.ID]d.Result, error) {
	out := map[value.ID]d.Result{}
	_, err := collect(ctx, s, "read answers", `SELECT t.student_id,t.absent,r.item_id,r.answer,r.points FROM exam.attempt t
 LEFT JOIN exam.response r ON (r.unit_id,r.sitting_id,r.student_id)=(t.unit_id,t.sitting_id,t.student_id)
 WHERE t.unit_id=`+readable+` AND t.sitting_id=$1`, []any{sitting}, func(row pgx.CollectableRow) (struct{}, error) {
		var student value.ID
		var absent bool
		var item *value.ID
		var answer *string
		var points *int32
		if err := row.Scan(&student, &absent, &item, &answer, &points); err != nil {
			return struct{}{}, failed("scan answer", err)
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
	return failed("save answers", s.tx.SendBatch(ctx, batch).Close())
}

func (s session) Record(ctx context.Context, c a.Change) error {
	e := audit.Entry{Action: c.Action, TargetType: c.Target, TargetID: c.ID}
	for _, field := range slices.Sorted(maps.Keys(c.Fields)) {
		v, err := json.Marshal(c.Fields[field])
		if err != nil {
			return failed("audit exam", err)
		}
		e.Changes = append(e.Changes, audit.Change{Field: field, New: v})
	}
	return failed("audit exam", s.Audit.Record(ctx, s.tx, e))
}
