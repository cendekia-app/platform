package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/hr/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/hr/internal/domain"
)

func (s session) Rules(ctx context.Context, lock bool) (d.LeaveRules, error) {
	query := `SELECT annual_days,after_months,version FROM hr.leave_rules WHERE unit_id=` + db.ReadableUnit
	if lock {
		query += " FOR UPDATE"
	}
	var r d.LeaveRules
	err := s.tx.QueryRow(ctx, query).Scan(&r.AnnualDays, &r.AfterMonths, &r.Version)
	if errors.Is(err, pgx.ErrNoRows) {
		return d.StartingRules(), nil
	}
	return r, db.Doing("read leave rules", err)
}

func (s session) SaveRules(ctx context.Context, r d.LeaveRules) error {
	n, err := s.tx.Run(ctx, "save leave rules", `INSERT INTO hr.leave_rules AS r (annual_days,after_months,version) VALUES($1,$2,$3)
 ON CONFLICT (unit_id) DO UPDATE SET (annual_days,after_months,version)=(excluded.annual_days,excluded.after_months,excluded.version) WHERE r.version=excluded.version-1`,
		r.AnnualDays, r.AfterMonths, r.Version)
	return saved(n, err, r.Version)
}

func (s session) leaves(ctx context.Context, condition string, args ...any) ([]d.Leave, error) {
	return db.List(ctx, s.tx, "read leave", `SELECT id,staff_id,kind,starts_on,ends_on,days,reason,substitute,state,requested_by,decided_by,note,version FROM hr.leave
 WHERE unit_id=`+db.ReadableUnit+` AND `+condition, args, func(row pgx.CollectableRow) (d.Leave, error) {
		var l d.Leave
		var decided *value.ID
		err := row.Scan(&l.ID, &l.Staff, &l.Kind, &l.StartsOn, &l.EndsOn, &l.Days, &l.Reason, &l.Substitute, &l.State, &l.RequestedBy, &decided, &l.Note, &l.Version)
		if decided != nil {
			l.DecidedBy = *decided
		}
		return l, db.Doing("scan leave", err)
	})
}

func (s session) Leaves(ctx context.Context, f a.LeaveFilter) ([]d.Leave, error) {
	return s.leaves(ctx, `($1='' OR state=$1) AND ($2::uuid IS NULL OR id<$2) AND ($3::uuid IS NULL OR staff_id=$3) ORDER BY id DESC LIMIT $4`, f.State, optional(f.Before), optional(f.Staff), f.Limit)
}

func (s session) LeavesOf(ctx context.Context, staff value.ID, since value.Date) ([]d.Leave, error) {
	return s.leaves(ctx, `staff_id=$1 AND ends_on>=$2 ORDER BY starts_on DESC,id DESC LIMIT 500`, staff, since)
}

func (s session) Leave(ctx context.Context, id value.ID, lock bool) (d.Leave, error) {
	condition := `id=$1`
	if lock {
		condition += " FOR UPDATE"
	}
	return only(s.leaves(ctx, condition, id))
}

func (s session) LeaveOf(ctx context.Context, by value.ID, key string) (d.Leave, error) {
	return only(s.leaves(ctx, `requested_by=$1 AND submission_key=$2`, by, key))
}

func (s session) AddLeave(ctx context.Context, l d.Leave, key string) error {
	_, err := s.tx.Run(ctx, "add leave", `INSERT INTO hr.leave(id,staff_id,kind,starts_on,ends_on,days,reason,substitute,requested_by,submission_key) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
		l.ID, l.Staff, l.Kind, l.StartsOn, l.EndsOn, l.Days, l.Reason, l.Substitute, l.RequestedBy, key)
	return err
}

func (s session) SaveLeave(ctx context.Context, l d.Leave) error {
	n, err := s.tx.Run(ctx, "save leave", `UPDATE hr.leave SET state=$2,note=$3,decided_by=$4,version=$5 WHERE unit_id=tenancy.current_unit() AND id=$1 AND version=$5-1`,
		l.ID, l.State, l.Note, optional(l.DecidedBy), l.Version)
	return saved(n, err, l.Version)
}
