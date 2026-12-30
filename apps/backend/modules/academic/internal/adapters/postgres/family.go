package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/academic/internal/application"
)

// WithinFamily runs fn as the family of the request: the policies limit it to one child.
func (s Store) WithinFamily(ctx context.Context, fn func(a.FamilySession) error) error {
	return db.InTenantTx(ctx, s.Pool, "family's timetable", func(tx db.TenantTx) error { return fn(familySession{tx}) })
}

type familySession struct{ tx db.TenantTx }

func (s familySession) ChildWeek(ctx context.Context, monday value.Date) ([]a.ChildLesson, error) {
	return db.List(ctx, s.tx, "read the week of a child", `SELECT l.weekday,l.number,(extract(epoch FROM h.starts_at)/60)::int,(extract(epoch FROM h.ends_at)/60)::int,s.name,coalesce(g.name,''),l.room,coalesce(c.status,'')
 FROM academic.lesson l
 JOIN academic.lesson_hour h ON (h.unit_id,h.school_year_id,h.weekday,h.number)=(l.unit_id,l.school_year_id,l.weekday,l.number)
 JOIN academic.teaching t ON (t.unit_id,t.id)=(l.unit_id,l.teaching_id)
 JOIN academic.subject s ON (s.unit_id,s.id)=(t.unit_id,t.subject_id)
 LEFT JOIN academic.pupil_group g ON (g.unit_id,g.id)=(l.unit_id,l.group_id)
 LEFT JOIN academic.lesson_cover c ON (c.unit_id,c.teaching_id)=(l.unit_id,l.teaching_id)
 AND c.group_id IS NOT DISTINCT FROM l.group_id AND c.lesson_day=$1::date+(l.weekday-1)
 AND l.number BETWEEN c.first_hour AND c.last_hour AND c.status<>'regular'
 WHERE l.unit_id=tenancy.family_unit() ORDER BY l.weekday,l.number,s.name LIMIT 200`, []any{monday}, func(row pgx.CollectableRow) (a.ChildLesson, error) {
		var x a.ChildLesson
		err := row.Scan(&x.Weekday, &x.Number, &x.From, &x.To, &x.Subject, &x.Group, &x.Room, &x.Change)
		return x, db.Doing("scan lesson of a child", err)
	})
}
