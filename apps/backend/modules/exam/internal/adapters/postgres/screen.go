package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/exam/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/exam/internal/domain"
)

func (s session) Seats(ctx context.Context, sitting value.ID, answers bool) (map[value.ID]d.Seat, error) {
	rows, err := db.List(ctx, s.tx, "read seats", `SELECT t.student_id,t.started_at,t.ends_at,t.finished_at,NOT exam.seat_open(t.ends_at,t.finished_at),
 greatest(0,ceil(extract(epoch FROM t.ends_at-now())))::int,t.away,
 (SELECT count(*)::int FROM exam.seat_event v WHERE (v.unit_id,v.sitting_id,v.student_id)=(t.unit_id,t.sitting_id,t.student_id) AND v.kind NOT IN ('left','windowed','held','released')),
 coalesce(t.seen_at>now()-interval '1 minute',false),t.held_at,t.seed,
 (count(*) FILTER (WHERE w.answer NOT IN ('','-')))::int,
 CASE WHEN $2 THEN coalesce(jsonb_object_agg(w.item_id,w.answer) FILTER (WHERE w.item_id IS NOT NULL),'{}') ELSE '{}' END
 FROM exam.seat t LEFT JOIN exam.screen_answer w ON (w.unit_id,w.sitting_id,w.student_id)=(t.unit_id,t.sitting_id,t.student_id)
 WHERE t.unit_id=`+db.ReadableUnit+` AND t.sitting_id=$1 GROUP BY t.unit_id,t.sitting_id,t.student_id`, []any{sitting, answers},
		func(row pgx.CollectableRow) (d.Seat, error) {
			var x d.Seat
			return x, db.Doing("scan seat", row.Scan(&x.Student, &x.StartedAt, &x.EndsAt, &x.FinishedAt, &x.Over, &x.SecondsLeft, &x.Away, &x.Signals, &x.Connected, &x.HeldAt, &x.Seed, &x.Answered, &x.Answers))
		})
	out := make(map[value.ID]d.Seat, len(rows))
	for _, x := range rows {
		out[x.Student] = x
	}
	return out, err
}

func (s session) Extend(ctx context.Context, sitting, student value.ID, minutes int32) error {
	_, err := s.tx.Run(ctx, "extend exam time", `INSERT INTO exam.seat(sitting_id,student_id,started_at,ends_at,seed)
 VALUES($1,$2,now(),now()+make_interval(mins=>$3),floor(random()*2147483647)::int)
 ON CONFLICT (unit_id,sitting_id,student_id) DO UPDATE SET ends_at=greatest(seat.ends_at,now())+make_interval(mins=>$3),finished_at=NULL`, sitting, student, minutes)
	return err
}

// Release lets a pupil go on after the exam was locked.
func (s session) Release(ctx context.Context, sitting, student value.ID) (bool, error) {
	n, err := s.tx.Run(ctx, "release exam", `UPDATE exam.seat SET held_at=NULL WHERE unit_id=tenancy.current_unit() AND sitting_id=$1 AND student_id=$2 AND held_at IS NOT NULL`, sitting, student)
	if err != nil || n == 0 {
		return false, err
	}
	_, err = s.tx.Run(ctx, "note release", `INSERT INTO exam.seat_event(id,sitting_id,student_id,kind,happened_at) VALUES($1,$2,$3,'released',now())`, value.NewID(), sitting, student)
	return true, err
}

func (s session) Events(ctx context.Context, sitting, student value.ID) ([]d.SeatEvent, error) {
	return db.List(ctx, s.tx, "read events of a seat", `SELECT id,kind,seconds,happened_at FROM exam.seat_event
 WHERE unit_id=`+db.ReadableUnit+` AND sitting_id=$1 AND student_id=$2 ORDER BY happened_at DESC,id LIMIT 600`, []any{sitting, student}, func(row pgx.CollectableRow) (d.SeatEvent, error) {
		var x d.SeatEvent
		return x, db.Doing("scan event of a seat", row.Scan(&x.ID, &x.Kind, &x.Seconds, &x.HappenedAt))
	})
}

func (s session) SaveMarks(ctx context.Context, sitting value.ID, marks map[value.ID]int32) error {
	students, values := make([]value.ID, 0, len(marks)), make([]int32, 0, len(marks))
	for student, mark := range marks {
		students, values = append(students, student), append(values, mark)
	}
	_, err := s.tx.Run(ctx, "save marks of seats", `UPDATE exam.seat t SET mark=x.m FROM unnest($2::uuid[],$3::int[]) AS x(u,m)
 WHERE t.unit_id=tenancy.current_unit() AND t.sitting_id=$1 AND t.student_id=x.u`, sitting, students, values)
	return err
}

// WithinFamily runs fn as the signed-in pupil. The tables with keys are closed to this role.
func (s Store) WithinFamily(ctx context.Context, fn func(a.PupilSession) error) error {
	if s.Audit == nil {
		return d.ErrUnavailable
	}
	return db.InTenantTx(ctx, s.Pool, "pupil's exam", func(tx db.TenantTx) error { return fn(pupilSession{session{s, tx}}) })
}

type pupilSession struct{ session }

func (s pupilSession) Exams(ctx context.Context) ([]a.PupilExam, error) {
	return db.List(ctx, s.tx, "read exams of a pupil", `SELECT sitting_id,teaching_id,title,minutes,instructions,questions,opens_at,closes_at,shuffled,seed,state,coalesce(seconds_left,0),ends_at,finished_at,mark,guard,held
 FROM exam.family_exams()`, nil, func(row pgx.CollectableRow) (a.PupilExam, error) {
		var x a.PupilExam
		return x, db.Doing("scan exam of a pupil", row.Scan(&x.ID, &x.Teaching, &x.Title, &x.Minutes, &x.Instructions, &x.Questions, &x.Opens, &x.Closes, &x.Shuffled, &x.Seed, &x.State, &x.SecondsLeft, &x.EndsAt, &x.FinishedAt, &x.Mark, &x.Guard, &x.Held))
	})
}

func (s pupilSession) Start(ctx context.Context, sitting, device value.ID, code string) (string, error) {
	var how string
	err := s.tx.QueryRow(ctx, `SELECT exam.family_start($1,$2,$3)`, sitting, code, device).Scan(&how)
	return how, db.Doing("start exam", err)
}

func (s pupilSession) Questions(ctx context.Context, sitting, device, item value.ID) ([]a.Asked, error) {
	var only *value.ID
	if item != (value.ID{}) {
		only = &item
	}
	return db.List(ctx, s.tx, "read questions of a pupil", `SELECT item_id,points,kind,content,matches,answer FROM exam.family_questions($1,$2,$3)`, []any{sitting, only, device},
		func(row pgx.CollectableRow) (a.Asked, error) {
			var q a.Asked
			return q, db.Doing("scan question of a pupil", row.Scan(&q.Item, &q.Points, &q.Kind, &q.Content, &q.Matches, &q.Answer))
		})
}

func (s pupilSession) File(ctx context.Context, sitting, device, id value.ID) (d.File, error) {
	out := d.File{ID: id}
	err := s.tx.QueryRow(ctx, `SELECT media_type,bytes FROM exam.family_file($1,$2,$3)`, sitting, id, device).Scan(&out.Type, &out.Bytes)
	return out, found("read file of a pupil", err)
}

func (s pupilSession) Answer(ctx context.Context, sitting, item value.ID, answer string) error {
	_, err := s.tx.Run(ctx, "save answer of a pupil", `INSERT INTO exam.screen_answer(unit_id,sitting_id,student_id,item_id,answer,saved_at)
 VALUES(tenancy.family_unit(),$1,tenancy.family_pupil(),$2,$3,now())
 ON CONFLICT (unit_id,sitting_id,student_id,item_id) DO UPDATE SET answer=excluded.answer,saved_at=excluded.saved_at`, sitting, item, answer)
	// The policy refuses a row once the seat is closed.
	var refused *pgconn.PgError
	if errors.As(err, &refused) && refused.Code == "42501" {
		return d.ErrClosed
	}
	return err
}

const ownSeat = ` WHERE unit_id=tenancy.family_unit() AND sitting_id=$1 AND student_id=tenancy.family_pupil() AND exam.seat_open(ends_at,finished_at)`

func (s pupilSession) Presence(ctx context.Context, sitting, device value.ID, events []a.Happened) (a.Presence, error) {
	if events == nil {
		events = []a.Happened{}
	}
	var out a.Presence
	err := s.tx.QueryRow(ctx, `SELECT standing,leaves FROM exam.family_presence($1,$2,$3)`, sitting, device, events).Scan(&out.Standing, &out.Leaves)
	return out, db.Doing("note presence", err)
}

func (s pupilSession) Finish(ctx context.Context, sitting, device value.ID) (bool, error) {
	n, err := s.tx.Run(ctx, "finish exam", `UPDATE exam.seat SET finished_at=now()`+ownSeat+` AND device=$2`, sitting, device)
	return n > 0, err
}
