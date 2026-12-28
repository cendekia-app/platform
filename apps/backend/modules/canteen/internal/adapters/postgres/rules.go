package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/canteen/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/canteen/internal/domain"
)

// Rules are empty with version 0 until somebody saves them.
func (s session) Rules(ctx context.Context) (a.Rules, error) {
	out, err := one(db.List(ctx, s.tx, "read rules", `SELECT daily_limit,version FROM canteen.rules WHERE unit_id=tenancy.current_unit()`, nil, func(row pgx.CollectableRow) (a.Rules, error) {
		var r a.Rules
		return r, db.Doing("scan rules", row.Scan(&r.Limit, &r.Version))
	}))
	if err != nil && !errors.Is(err, d.ErrNotFound) {
		return out, err
	}
	out.Keepers, err = db.List(ctx, s.tx, "read keepers", `SELECT staff_id FROM canteen.keeper WHERE unit_id=tenancy.current_unit() AND until IS NULL ORDER BY since,staff_id`, nil, pgx.RowTo[value.ID])
	return out, err
}

func (s session) SaveRules(ctx context.Context, r a.Rules, by value.ID, at time.Time) error {
	sql := `UPDATE canteen.rules SET daily_limit=$1,version=$2 WHERE unit_id=tenancy.current_unit() AND version=$2-1`
	if r.Version == 1 {
		sql = `INSERT INTO canteen.rules(daily_limit,version) VALUES($1,$2) ON CONFLICT DO NOTHING`
	}
	n, err := s.tx.Run(ctx, "save rules", sql, r.Limit, r.Version)
	if err != nil {
		return err
	}
	if n == 0 {
		now, err := s.Rules(ctx)
		if err != nil {
			return err
		}
		return &d.VersionError{Current: now.Version}
	}
	if _, err := s.tx.Run(ctx, "end keepers", `UPDATE canteen.keeper SET until=$2,until_by=$3 WHERE unit_id=tenancy.current_unit() AND until IS NULL AND NOT staff_id=ANY($1::uuid[])`, r.Keepers, at, by); err != nil {
		return err
	}
	for _, id := range r.Keepers {
		if _, err := s.tx.Run(ctx, "name keeper", `INSERT INTO canteen.keeper(id,staff_id,since,since_by) VALUES($1,$2,$3,$4) ON CONFLICT (unit_id,staff_id) WHERE until IS NULL DO NOTHING`, value.NewID(), id, at, by); err != nil {
			return err
		}
	}
	return nil
}

func (s session) SaveLimit(ctx context.Context, student value.ID, limit *value.Rupiah, setBy string, by value.ID, at time.Time) error {
	_, err := s.tx.Run(ctx, "save limit", `INSERT INTO canteen.spending_limit(unit_id,student_id,daily_limit,set_by,account_id,set_at) VALUES(coalesce(tenancy.current_unit(),tenancy.family_unit()),$1,$2,$3,$4,$5)
 ON CONFLICT (unit_id,student_id) DO UPDATE SET daily_limit=excluded.daily_limit,set_by=excluded.set_by,account_id=excluded.account_id,set_at=excluded.set_at`, student, limit, setBy, by, at)
	return err
}

const corrections = `SELECT id,movement_id,reason,requested_by,requested_at,state,decided_by,decided_at FROM canteen.correction WHERE unit_id=tenancy.current_unit()`

func (s session) AddCorrection(ctx context.Context, c d.Correction) error {
	_, err := s.tx.Run(ctx, "ask correction", `INSERT INTO canteen.correction(id,movement_id,reason,requested_by,requested_at) VALUES($1,$2,$3,$4,$5)`, c.ID, c.Movement, c.Reason, c.RequestedBy, c.RequestedAt)
	if broke(err, "correction_open") {
		return d.ErrAsked
	}
	return err
}

func (s session) Correction(ctx context.Context, id value.ID) (d.Correction, error) {
	return one(db.List(ctx, s.tx, "read correction", corrections+` AND id=$1`, []any{id}, pgx.RowToStructByPos[d.Correction]))
}

func (s session) Corrections(ctx context.Context, since time.Time) ([]d.Correction, error) {
	return db.List(ctx, s.tx, "read corrections", corrections+` AND (state='asked' OR decided_at>=$1) ORDER BY state<>'asked',requested_at DESC,id LIMIT 500`, []any{since}, pgx.RowToStructByPos[d.Correction])
}

func (s session) Decide(ctx context.Context, c d.Correction) error {
	n, err := s.tx.Run(ctx, "decide correction", `UPDATE canteen.correction SET state=$2,decided_by=$3,decided_at=$4 WHERE unit_id=tenancy.current_unit() AND id=$1 AND state='asked'`, c.ID, c.State, c.DecidedBy, c.DecidedAt)
	if err == nil && n == 0 {
		return d.ErrDecided
	}
	return err
}
