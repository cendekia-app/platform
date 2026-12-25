package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/vocational/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/vocational/internal/domain"
)

const (
	placementColumns = `SELECT p.id,p.partner_id,p.student_id,p.supervisor_id,p.mentor,p.starts_on,p.ends_on,p.mode,p.consent,p.cancelled_at IS NOT NULL,
 EXISTS (SELECT 1 FROM vocational.assessment x WHERE (x.unit_id,x.placement_id)=(p.unit_id,p.id)),coalesce(p.reason,''),p.version`
	placements = placementColumns + ` FROM vocational.placement p WHERE p.unit_id=tenancy.current_unit()`
)

func (s session) Placements(ctx context.Context, supervisor *value.ID, since value.Date) ([]a.PlacementRow, error) {
	return db.List(ctx, s.tx, "read placements", placementColumns+`,
 coalesce(j.entries,0)::integer,coalesce(j.unread,0)::integer,(SELECT count(*) FROM vocational.visit v WHERE (v.unit_id,v.placement_id)=(p.unit_id,p.id))::integer,w.name
 FROM vocational.placement p JOIN vocational.partner w ON (w.unit_id,w.id)=(p.unit_id,p.partner_id)
 LEFT JOIN LATERAL (SELECT count(*) AS entries,count(*) FILTER (WHERE e.read_at IS NULL) AS unread FROM vocational.journal e WHERE (e.unit_id,e.placement_id)=(p.unit_id,p.id)) j ON true
 WHERE p.unit_id=tenancy.current_unit() AND p.ends_on>=$2 AND ($1::uuid IS NULL OR p.supervisor_id=$1)
 ORDER BY p.starts_on DESC,p.id`, []any{supervisor, since}, func(row pgx.CollectableRow) (a.PlacementRow, error) {
		var r a.PlacementRow
		return r, db.Doing("scan placement", row.Scan(&r.ID, &r.Partner, &r.Student, &r.Supervisor, &r.Mentor, &r.Starts, &r.Ends, &r.Mode, &r.Consent, &r.Cancelled, &r.Assessed, &r.Reason, &r.Version,
			&r.Entries, &r.Unread, &r.Visits, &r.PartnerName))
	})
}

func (s session) Placement(ctx context.Context, id value.ID) (d.Placement, error) {
	return one(db.List(ctx, s.tx, "read placement", placements+` AND p.id=$1 FOR UPDATE OF p`, []any{id}, pgx.RowToStructByPos[d.Placement]))
}

func (s session) HoldPlacements(ctx context.Context) error {
	_, err := s.tx.Run(ctx, "hold placements", `SELECT pg_advisory_xact_lock(hashtextextended('vocational.placement:'||tenancy.current_unit()::text,0))`)
	return err
}

func (s session) PlacementsOf(ctx context.Context, students []value.ID) ([]d.Placement, error) {
	return db.List(ctx, s.tx, "read placements of pupils", placements+` AND p.student_id=ANY($1)`, []any{students}, pgx.RowToStructByPos[d.Placement])
}

func (s session) AddPlacements(ctx context.Context, rows []d.Placement, by value.ID, at time.Time) error {
	for _, p := range rows {
		_, err := s.tx.Run(ctx, "add placement", `INSERT INTO vocational.placement(id,partner_id,student_id,supervisor_id,mentor,starts_on,ends_on,mode,consent,version,placed_by,placed_at)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,1,$10,$11)`, p.ID, p.Partner, p.Student, p.Supervisor, p.Mentor, p.Starts, p.Ends, p.Mode, p.Consent, by, at)
		if err != nil {
			return err
		}
	}
	return nil
}

// SavePlacement runs while the row is held, so its version is still the one before.
func (s session) SavePlacement(ctx context.Context, p d.Placement) error {
	_, err := s.tx.Run(ctx, "save placement", `UPDATE vocational.placement SET supervisor_id=$2,mentor=$3,ends_on=$4,mode=$5,consent=$6,version=$7 WHERE unit_id=tenancy.current_unit() AND id=$1`,
		p.ID, p.Supervisor, p.Mentor, p.Ends, p.Mode, p.Consent, p.Version)
	return err
}

func (s session) CancelPlacement(ctx context.Context, id value.ID, reason string, by value.ID, at time.Time) error {
	_, err := s.tx.Run(ctx, "cancel placement", `UPDATE vocational.placement SET reason=$2,cancelled_by=$3,cancelled_at=$4,version=version+1 WHERE unit_id=tenancy.current_unit() AND id=$1`, id, reason, by, at)
	return err
}

func (s session) Journal(ctx context.Context, placement value.ID) ([]d.Entry, error) {
	return db.List(ctx, s.tx, "read journal", `SELECT day,status,body,version,read_at IS NOT NULL FROM vocational.journal WHERE unit_id=tenancy.current_unit() AND placement_id=$1 ORDER BY day DESC`,
		[]any{placement}, pgx.RowToStructByPos[d.Entry])
}

func (s session) MarkRead(ctx context.Context, placement value.ID, day value.Date, version int32, by value.ID, at time.Time) error {
	n, err := s.tx.Run(ctx, "mark journal read", `UPDATE vocational.journal SET read_by=coalesce(read_by,$4),read_at=coalesce(read_at,$5) WHERE unit_id=tenancy.current_unit() AND placement_id=$1 AND day=$2 AND version=$3`,
		placement, day, version, by, at)
	if err == nil && n == 0 {
		return d.ErrJournalChanged
	}
	return err
}

func (s session) Visits(ctx context.Context, placement value.ID) ([]d.Visit, error) {
	return db.List(ctx, s.tx, "read visits", `SELECT day,way,note FROM vocational.visit WHERE unit_id=tenancy.current_unit() AND placement_id=$1 ORDER BY day DESC`, []any{placement}, pgx.RowToStructByPos[d.Visit])
}

func (s session) SaveVisit(ctx context.Context, placement value.ID, v d.Visit, by value.ID, at time.Time) error {
	_, err := s.tx.Run(ctx, "save visit", `INSERT INTO vocational.visit(placement_id,day,way,note,recorded_by,recorded_at) VALUES($1,$2,$3,$4,$5,$6)
 ON CONFLICT (unit_id,placement_id,day) DO UPDATE SET way=$3,note=$4,recorded_by=$5,recorded_at=$6`, placement, v.Day, v.Way, v.Note, by, at)
	return err
}

func (s session) Assessment(ctx context.Context, placement value.ID) (d.Assessment, error) {
	rows, err := db.List(ctx, s.tx, "read assessment", `SELECT goals,absent,mentor,assessed_on,note,certificate,version FROM vocational.assessment WHERE unit_id=tenancy.current_unit() AND placement_id=$1`,
		[]any{placement}, pgx.RowToStructByPos[d.Assessment])
	if err != nil || len(rows) == 0 {
		return d.Assessment{}, err
	}
	return rows[0], nil
}

func (s session) GoalsAt(ctx context.Context, partner value.ID) ([]string, error) {
	return db.List(ctx, s.tx, "read goals at a partner", `SELECT g.goal->>'text' FROM (SELECT x.goals FROM vocational.assessment x JOIN vocational.placement p ON (p.unit_id,p.id)=(x.unit_id,x.placement_id)
 WHERE x.unit_id=tenancy.current_unit() AND p.partner_id=$1 ORDER BY x.recorded_at DESC LIMIT 1) last, jsonb_array_elements(last.goals) WITH ORDINALITY g(goal,place) ORDER BY g.place`,
		[]any{partner}, pgx.RowTo[string])
}

func (s session) SaveAssessment(ctx context.Context, placement value.ID, x d.Assessment, by value.ID, at time.Time) error {
	n, err := s.tx.Run(ctx, "save assessment", `INSERT INTO vocational.assessment AS x(placement_id,goals,absent,mentor,assessed_on,note,certificate,version,recorded_by,recorded_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
 ON CONFLICT (unit_id,placement_id) DO UPDATE SET goals=$2,absent=$3,mentor=$4,assessed_on=$5,note=$6,certificate=$7,version=$8,recorded_by=$9,recorded_at=$10 WHERE x.version=$8-1`,
		placement, x.Goals, x.Absent, x.Mentor, x.On, x.Note, x.Certificate, x.Version, by, at)
	if err != nil || n > 0 {
		return err
	}
	now, err := s.Assessment(ctx, placement)
	return stale(now.Version, err)
}
