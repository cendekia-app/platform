package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/preschool/internal/domain"
)

func (s session) ClassDay(ctx context.Context, class value.ID, day value.Date) (d.ClassDay, error) {
	out := d.ClassDay{Class: class, Day: day}
	days, err := db.List(ctx, s.tx, "read class day", `SELECT id,activity,sent_at,updated_at,version FROM preschool.class_day
 WHERE unit_id=tenancy.current_unit() AND class_group_id=$1 AND day=$2`, []any{class, day}, func(row pgx.CollectableRow) (d.ClassDay, error) {
		c := out
		return c, db.Doing("scan class day", row.Scan(&c.ID, &c.Activity, &c.Sent, &c.UpdatedAt, &c.Version))
	})
	if err != nil || len(days) == 0 {
		return out, err
	}
	out = days[0]
	out.Notes, err = db.List(ctx, s.tx, "read child notes", `SELECT student_id,note,coalesce(meal,''),coalesce(mood,'') FROM preschool.child_note
 WHERE unit_id=tenancy.current_unit() AND class_day_id=$1 ORDER BY student_id`, []any{out.ID}, pgx.RowToStructByPos[d.ChildNote])
	return out, err
}

// SaveClassDay stores version c.Version over the one before it.
func (s session) SaveClassDay(ctx context.Context, c d.ClassDay, by value.ID) error {
	n, err := s.tx.Run(ctx, "save class day", `INSERT INTO preschool.class_day AS x (id,class_group_id,day,activity,sent_at,updated_at,updated_by,version) VALUES($1,$2,$3,$4,$5,$6,$7,$8)
 ON CONFLICT (unit_id,class_group_id,day) DO UPDATE SET activity=excluded.activity,sent_at=excluded.sent_at,updated_at=excluded.updated_at,updated_by=excluded.updated_by,version=excluded.version
 WHERE x.version=excluded.version-1`, c.ID, c.Class, c.Day, c.Activity, c.Sent, c.UpdatedAt, by, c.Version)
	if err != nil {
		return err
	}
	if n == 0 {
		return &d.VersionError{Current: c.Version}
	}
	students, notes, meals, moods := make([]value.ID, len(c.Notes)), make([]string, len(c.Notes)), make([]string, len(c.Notes)), make([]string, len(c.Notes))
	for i, x := range c.Notes {
		students[i], notes[i], meals[i], moods[i] = x.Student, x.Note, x.Meal, x.Mood
	}
	_, err = s.tx.Run(ctx, "save child notes", `INSERT INTO preschool.child_note(class_day_id,student_id,note,meal,mood)
 SELECT $1,s,n,nullif(e,''),nullif(m,'') FROM unnest($2::uuid[],$3::text[],$4::text[],$5::text[]) AS x(s,n,e,m)
 ON CONFLICT (unit_id,class_day_id,student_id) DO UPDATE SET note=excluded.note,meal=excluded.meal,mood=excluded.mood`, c.ID, students, notes, meals, moods)
	return err
}
