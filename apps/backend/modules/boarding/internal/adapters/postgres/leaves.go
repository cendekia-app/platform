package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/boarding/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/boarding/internal/domain"
)

const leaves = `SELECT id,student_id,holiday_id,kind,reason,begins_on,due_at,company,companion_name,companion_relationship,guardian_id,coalesce(given_via,''),state,note,asked_at,went_at,back_at
 FROM boarding.leave WHERE unit_id=` + scopedUnit

func scanLeave(row pgx.CollectableRow) (d.Leave, error) {
	var l d.Leave
	err := row.Scan(&l.ID, &l.Student, &l.Holiday, &l.Kind, &l.Reason, &l.Begins, &l.Due, &l.Company, &l.Companion.Name, &l.Companion.Relationship, &l.Guardian, &l.Via, &l.State, &l.Note, &l.AskedAt, &l.WentAt, &l.BackAt)
	return l, db.Doing("scan leave", err)
}

// oneLeave gives a guardian the same answer for a leave of another child as for none.
func (s session) oneLeave(ctx context.Context, what, where string, args ...any) (d.Leave, error) {
	return one(db.List(ctx, s.tx, what, leaves+where, args, scanLeave))
}

// Leaves keeps a pupil who came back early from a long holiday until that holiday is over.
func (s session) Leaves(ctx context.Context, since time.Time) ([]d.Leave, error) {
	return db.List(ctx, s.tx, "read leaves", leaves+` AND (state='outside' OR state IN ('asked','approved') AND due_at>=$1
 OR state IN ('refused','cancelled','returned') AND coalesce(back_at,cancelled_at,decided_at)>=$1
 OR state='returned' AND due_at>=$1) ORDER BY asked_at DESC,id`, []any{since}, scanLeave)
}

func (s session) Leave(ctx context.Context, id value.ID) (d.Leave, error) {
	return s.oneLeave(ctx, "read leave", ` AND id=$1`, id)
}

func (s session) LeaveByKey(ctx context.Context, student value.ID, key string) (d.Leave, error) {
	if _, err := s.tx.Run(ctx, "hold leaves of a pupil", `SELECT pg_advisory_xact_lock(hashtextextended('boarding.leave:'||$1::text,0))`, student.String()); err != nil {
		return d.Leave{}, err
	}
	return s.oneLeave(ctx, "read leave of a key", ` AND student_id=$1 AND submission_key=$2`, student, key)
}

func (s session) AddLeave(ctx context.Context, l d.Leave, by value.ID, key string) error {
	if _, err := s.tx.Run(ctx, "end unused leave", `UPDATE boarding.leave SET state='cancelled',cancelled_by=$2,cancelled_at=$3
 WHERE unit_id=`+scopedUnit+` AND student_id=$1 AND state IN ('asked','approved') AND due_at<=$3`, l.Student, by, l.AskedAt); err != nil {
		return err
	}
	var gone *value.ID
	if l.WentAt != nil {
		gone = &by
	}
	_, err := s.tx.Run(ctx, "add leave", `INSERT INTO boarding.leave(id,unit_id,student_id,kind,reason,begins_on,due_at,company,companion_name,companion_relationship,guardian_id,given_via,state,submission_key,asked_by,asked_at,went_by,went_at,holiday_id,identity_checked)
 VALUES($1,`+scopedUnit+`,$2,$3,$4,$5,$6,$7,$8,$9,$10,nullif($11,''),$12,$13,$14,$15,$16,$17,$18,$19)`, l.ID, l.Student, l.Kind, l.Reason, l.Begins, l.Due, l.Company, l.Companion.Name, l.Companion.Relationship,
		l.Guardian, l.Via, l.State, key, by, l.AskedAt, gone, l.WentAt, l.Holiday, l.Checked)
	return openTwice(err)
}

func openTwice(err error) error {
	if broke(err, "leave_waiting", "leave_outside") {
		return d.ErrLeaveOpen
	}
	return err
}

// steps are the columns that each new state fills: $3 is who, $4 is when.
var steps = map[string]string{
	d.Approved:  "decided_by=$3,decided_at=$4,note=$5",
	d.Refused:   "decided_by=$3,decided_at=$4,note=$5",
	d.Cancelled: "cancelled_by=$3,cancelled_at=$4",
	d.Outside:   "went_by=$3,went_at=$4,identity_checked=$5",
	d.Returned:  "back_by=$3,back_at=$4",
}

func (s session) MoveLeave(ctx context.Context, l d.Leave, m a.Mark) error {
	args := []any{l.ID, l.State, m.By, m.At}
	switch m.To {
	case d.Approved, d.Refused:
		args = append(args, m.Note)
	case d.Outside:
		args = append(args, m.Checked)
	}
	n, err := s.tx.Run(ctx, "move leave", `UPDATE boarding.leave SET state='`+m.To+`',`+steps[m.To]+` WHERE unit_id=`+scopedUnit+` AND id=$1 AND state=$2`, args...)
	if err == nil && n == 0 {
		return d.ErrMovedOn
	}
	return openTwice(err)
}
