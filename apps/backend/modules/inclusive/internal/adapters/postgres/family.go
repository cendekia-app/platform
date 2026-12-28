package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/inclusive/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/inclusive/internal/domain"
)

// ChildPlans asks functions that know the child of the request; the tables themselves are closed to families.
func (s Store) ChildPlans(ctx context.Context, since time.Time) (found []d.Plan, notes []d.Progress, err error) {
	err = db.InTenantTx(ctx, s.Pool, "read a child's plans", func(tx db.TenantTx) error {
		found, err = db.List(ctx, tx, "read shared plans", `SELECT id,state,version,assessed_on,strengths,barriers,needs,begins_on,review_on,goals,accommodations,shared_at,agreed_at,ended_at,end_reason
 FROM inclusive.family_plans($1)`, []any{since}, func(row pgx.CollectableRow) (d.Plan, error) {
			var p d.Plan
			return p, db.Doing("scan shared plan", row.Scan(&p.ID, &p.State, &p.Version, &p.AssessedOn, &p.Strengths, &p.Barriers, &p.Needs, &p.Begins, &p.Review, &p.Goals, &p.Accommodations, &p.SharedAt, &p.AgreedAt, &p.EndedAt, &p.EndReason))
		})
		if err != nil {
			return err
		}
		ids := make([]value.ID, len(found))
		for i, p := range found {
			ids[i] = p.ID
		}
		notes, err = db.List(ctx, tx, "read progress", `SELECT id,plan_id,goal_id,level,note,recorded_at FROM inclusive.family_progress($1)`, []any{ids}, func(row pgx.CollectableRow) (d.Progress, error) {
			var p d.Progress
			return p, db.Doing("scan progress", row.Scan(&p.ID, &p.Plan, &p.Goal, &p.Level, &p.Note, &p.At))
		})
		return err
	})
	return found, notes, err
}

// WithinFamily runs fn as the guardian of the request.
func (s Store) WithinFamily(ctx context.Context, fn func(a.FamilySession) error) error {
	return db.InTenantTx(ctx, s.Pool, "family plan transaction", func(tx db.TenantTx) error { return fn(session{s, tx}) })
}

func (s session) Answer(ctx context.Context, plan value.ID, version int32, agreed bool, note string, by value.ID, at time.Time) error {
	did, err := one(db.List(ctx, s.tx, "answer plan", `SELECT inclusive.family_answer($1,$2,$3,$4,$5,$6)`, []any{plan, agreed, note, by, at, version}, pgx.RowTo[bool]))
	if err == nil && !did {
		return d.ErrMovedOn
	}
	return err
}
