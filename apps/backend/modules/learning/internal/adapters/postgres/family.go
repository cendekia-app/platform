package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/learning/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/learning/internal/domain"
)

// WithinFamily runs fn as the family of the request: the policies limit it to one child.
func (s Store) WithinFamily(ctx context.Context, fn func(a.FamilySession) error) error {
	if s.Audit == nil {
		return d.ErrUnavailable
	}
	return db.InTenantTx(ctx, s.Pool, "family's assignments", func(tx db.TenantTx) error { return fn(familySession{session{s, tx}}) })
}

type familySession struct{ session }

func (s familySession) Tasks(ctx context.Context, since, today value.Date) ([]a.Task, error) {
	return db.List(ctx, s.tx, "read assignments of a child", `SELECT g.id,g.teaching_id,g.title,g.topic,g.instructions,g.given_on,g.due_on,g.scored,g.on_screen,
 coalesce(w.state,''),w.score,coalesce(w.note,''),n.body,n.handed_in_at FROM learning.assignment g
 LEFT JOIN learning.submission w ON (w.unit_id,w.assignment_id,w.student_id)=(g.unit_id,g.id,tenancy.family_child())
 LEFT JOIN learning.answer n ON (n.unit_id,n.assignment_id,n.student_id)=(g.unit_id,g.id,tenancy.family_child())
 WHERE g.unit_id=tenancy.family_unit() AND g.due_on>=$1 AND g.given_on<=$2 ORDER BY g.due_on,g.id LIMIT 500`, []any{since, today},
		func(row pgx.CollectableRow) (a.Task, error) {
			var t a.Task
			var text *string
			var at *time.Time
			err := row.Scan(&t.ID, &t.Teaching, &t.Title, &t.Topic, &t.Instructions, &t.GivenOn, &t.DueOn, &t.Scored, &t.OnScreen, &t.Work.State, &t.Work.Score, &t.Work.Note, &text, &at)
			if text != nil {
				t.Answer = &d.Answer{Text: *text, At: *at}
			}
			return t, db.Doing("scan assignment of a child", err)
		})
}

func (s familySession) HandIn(ctx context.Context, assignment value.ID, x d.Answer) error {
	_, err := s.tx.Run(ctx, "hand in", `INSERT INTO learning.answer(unit_id,assignment_id,student_id,body,handed_in_at)
 VALUES(tenancy.family_unit(),$1,tenancy.family_pupil(),$2,$3)
 ON CONFLICT (unit_id,assignment_id,student_id) DO UPDATE SET body=excluded.body,handed_in_at=excluded.handed_in_at`, assignment, x.Text, x.At)
	// The policy refuses a row once the teacher recorded something.
	var refused *pgconn.PgError
	if errors.As(err, &refused) && refused.Code == "42501" {
		return d.ErrClosed
	}
	return err
}
