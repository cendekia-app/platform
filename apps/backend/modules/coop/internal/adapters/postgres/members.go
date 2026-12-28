package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/coop/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/coop/internal/domain"
)

// Rules are empty with version 0 until somebody saves them.
func (s session) Rules(ctx context.Context) (a.Rules, error) {
	out, err := one(db.List(ctx, s.tx, "read rules", `SELECT entry,regular,version FROM coop.rules WHERE unit_id=tenancy.current_unit()`, nil, func(row pgx.CollectableRow) (a.Rules, error) {
		var r a.Rules
		return r, db.Doing("scan rules", row.Scan(&r.Entry, &r.Regular, &r.Version))
	}))
	if err != nil && !errors.Is(err, d.ErrNotFound) {
		return out, err
	}
	_, err = db.List(ctx, s.tx, "read tasks", `SELECT staff_id,role='officer' FROM coop.task WHERE unit_id=tenancy.current_unit() AND until IS NULL ORDER BY since,staff_id`, nil, func(row pgx.CollectableRow) (value.ID, error) {
		var staff value.ID
		var officer bool
		err := row.Scan(&staff, &officer)
		if officer {
			out.Officers = append(out.Officers, staff)
		} else {
			out.Supervisors = append(out.Supervisors, staff)
		}
		return staff, db.Doing("scan task", err)
	})
	return out, err
}

func (s session) SaveRules(ctx context.Context, r a.Rules, by value.ID, at time.Time) error {
	sql := `UPDATE coop.rules SET entry=$1,regular=$2,version=$3 WHERE unit_id=tenancy.current_unit() AND version=$3-1`
	if r.Version == 1 {
		sql = `INSERT INTO coop.rules(entry,regular,version) VALUES($1,$2,$3) ON CONFLICT DO NOTHING`
	}
	n, err := s.tx.Run(ctx, "save rules", sql, r.Entry, r.Regular, r.Version)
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
	// Somebody who changes sides ends one task and gets the other.
	if _, err := s.tx.Run(ctx, "end tasks", `UPDATE coop.task SET until=$3,until_by=$4 WHERE unit_id=tenancy.current_unit() AND until IS NULL
 AND NOT staff_id=ANY(CASE role WHEN 'officer' THEN $1::uuid[] ELSE $2::uuid[] END)`, r.Officers, r.Supervisors, at, by); err != nil {
		return err
	}
	for role, staff := range map[string][]value.ID{"officer": r.Officers, "supervisor": r.Supervisors} {
		for _, id := range staff {
			if _, err := s.tx.Run(ctx, "give task", `INSERT INTO coop.task(id,staff_id,role,since,since_by) VALUES($1,$2,$3,$4,$5) ON CONFLICT (unit_id,staff_id) WHERE until IS NULL DO NOTHING`, value.NewID(), id, role, at, by); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s session) Members(ctx context.Context) ([]a.Member, error) {
	return db.List(ctx, s.tx, "read members", `SELECT m.id,m.number,m.staff_id,m.student_id,m.guardian_agreed_on,m.joined_on,m.left_on,
 coalesce(sum(l.balance) FILTER (WHERE l.kind='coop_entry'),0)::bigint,coalesce(sum(l.balance) FILTER (WHERE l.kind='coop_regular'),0)::bigint,coalesce(sum(l.balance) FILTER (WHERE l.kind='coop_voluntary'),0)::bigint
 FROM coop.member m LEFT JOIN coop.ledger_account l ON l.unit_id=m.unit_id AND l.holder_kind='member' AND l.holder_id=m.id
 WHERE m.unit_id=tenancy.current_unit() GROUP BY m.id ORDER BY m.number`, nil, func(row pgx.CollectableRow) (a.Member, error) {
		var m a.Member
		return m, db.Doing("scan member", row.Scan(&m.ID, &m.Number, &m.Staff, &m.Student, &m.AgreedOn, &m.JoinedOn, &m.LeftOn, &m.Entry, &m.Regular, &m.Voluntary))
	})
}

func (s session) AddMember(ctx context.Context, m a.Member, by value.ID) (int32, error) {
	number, err := one(db.List(ctx, s.tx, "add member", `INSERT INTO coop.member(id,number,staff_id,student_id,guardian_agreed_on,joined_on,joined_by)
 SELECT $1,coalesce(max(number),0)+1,$2,$3,$4,$5,$6 FROM coop.member WHERE unit_id=tenancy.current_unit() RETURNING number`,
		[]any{m.ID, m.Staff, m.Student, m.AgreedOn, m.JoinedOn, by}, pgx.RowTo[int32]))
	if broke(err, "member_staff") || broke(err, "member_student") {
		return 0, d.ErrMember
	}
	return number, err
}

func (s session) EndMember(ctx context.Context, member value.ID, on value.Date, by value.ID) error {
	_, err := s.tx.Run(ctx, "end membership", `UPDATE coop.member SET left_on=$2,left_by=$3 WHERE unit_id=tenancy.current_unit() AND id=$1 AND left_on IS NULL`, member, on, by)
	return err
}

func (s session) SharesOf(ctx context.Context, member value.ID) ([]a.YearShare, error) {
	return db.List(ctx, s.tx, "read shares", `SELECT s.year,s.member_id,s.from_savings,s.from_purchases,p.approved_at FROM coop.profit_share s JOIN coop.profit p ON (p.unit_id,p.year)=(s.unit_id,s.year)
 WHERE s.unit_id=tenancy.current_unit() AND s.member_id=$1 AND p.approved_at IS NOT NULL ORDER BY s.year DESC`, []any{member}, func(row pgx.CollectableRow) (a.YearShare, error) {
		var x a.YearShare
		return x, db.Doing("scan share", row.Scan(&x.Year, &x.Member, &x.FromSavings, &x.FromPurchases, &x.At))
	})
}

const corrections = `SELECT id,movement_id,reason,requested_by,requested_at,state,decided_by,decided_at FROM coop.correction WHERE unit_id=tenancy.current_unit()`

func (s session) AddCorrection(ctx context.Context, c d.Correction) error {
	_, err := s.tx.Run(ctx, "ask correction", `INSERT INTO coop.correction(id,movement_id,reason,requested_by,requested_at) VALUES($1,$2,$3,$4,$5)`, c.ID, c.Movement, c.Reason, c.RequestedBy, c.RequestedAt)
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
	n, err := s.tx.Run(ctx, "decide correction", `UPDATE coop.correction SET state=$2,decided_by=$3,decided_at=$4 WHERE unit_id=tenancy.current_unit() AND id=$1 AND state='asked'`, c.ID, c.State, c.DecidedBy, c.DecidedAt)
	if err == nil && n == 0 {
		return d.ErrDecided
	}
	return err
}
