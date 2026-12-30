package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	a "github.com/cendekia-app/platform/apps/backend/modules/academic/internal/application"
)

// WithinFamily runs fn as the family of the request: the policies limit it to one child.
func (s Store) WithinFamily(ctx context.Context, fn func(a.FamilySession) error) error {
	return db.InTenantTx(ctx, s.Pool, "family's timetable", func(tx db.TenantTx) error { return fn(familySession{tx}) })
}

type familySession struct{ tx db.TenantTx }

func (s familySession) ChildWeek(ctx context.Context) ([]a.ChildLesson, error) {
	return db.List(ctx, s.tx, "read the week of a child", `SELECT l.weekday,l.number,(extract(epoch FROM h.starts_at)/60)::int,(extract(epoch FROM h.ends_at)/60)::int,s.name,coalesce(g.name,'')
 FROM academic.lesson l
 JOIN academic.lesson_hour h ON (h.unit_id,h.school_year_id,h.weekday,h.number)=(l.unit_id,l.school_year_id,l.weekday,l.number)
 JOIN academic.teaching t ON (t.unit_id,t.id)=(l.unit_id,l.teaching_id)
 JOIN academic.subject s ON (s.unit_id,s.id)=(t.unit_id,t.subject_id)
 LEFT JOIN academic.pupil_group g ON (g.unit_id,g.id)=(l.unit_id,l.group_id)
 WHERE l.unit_id=tenancy.family_unit() ORDER BY l.weekday,l.number,s.name LIMIT 200`, nil, func(row pgx.CollectableRow) (a.ChildLesson, error) {
		var x a.ChildLesson
		err := row.Scan(&x.Weekday, &x.Number, &x.From, &x.To, &x.Subject, &x.Group)
		return x, db.Doing("scan lesson of a child", err)
	})
}
