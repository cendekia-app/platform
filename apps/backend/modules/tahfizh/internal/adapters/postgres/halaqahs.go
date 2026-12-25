package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/tahfizh/internal/domain"
)

const halaqahs = `SELECT h.id,h.name,h.staff_id,h.archived,h.version,
 ARRAY(SELECT m.student_id FROM tahfizh.membership m WHERE m.unit_id=h.unit_id AND m.halaqah_id=h.id AND m.left_at IS NULL ORDER BY m.student_id)
 FROM tahfizh.halaqah h WHERE h.unit_id=tenancy.current_unit()`

func (s session) Halaqahs(ctx context.Context) ([]d.Halaqah, error) {
	return db.List(ctx, s.tx, "read circles", halaqahs+` AND NOT h.archived ORDER BY lower(h.name),h.id`, nil, pgx.RowToStructByPos[d.Halaqah])
}

func (s session) HalaqahOf(ctx context.Context, student value.ID) (d.Halaqah, error) {
	h, err := one(db.List(ctx, s.tx, "read circle of a pupil", halaqahs+` AND h.id=(SELECT halaqah_id FROM tahfizh.membership
 WHERE unit_id=tenancy.current_unit() AND student_id=$1 AND left_at IS NULL)`, []any{student}, pgx.RowToStructByPos[d.Halaqah]))
	if errors.Is(err, d.ErrNotFound) {
		err = d.ErrNoHalaqah
	}
	return h, err
}

func (s session) SaveHalaqah(ctx context.Context, h d.Halaqah) error {
	sql := `UPDATE tahfizh.halaqah SET name=$2,staff_id=$3,archived=$4,version=$5 WHERE unit_id=tenancy.current_unit() AND id=$1 AND version=$5-1 AND NOT halaqah.archived`
	if h.Version == 1 {
		sql = `INSERT INTO tahfizh.halaqah(id,name,staff_id,archived,version) VALUES($1,$2,$3,$4,$5)`
	}
	n, err := s.tx.Run(ctx, "save circle", sql, h.ID, h.Name, h.Staff, h.Archived, h.Version)
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.ConstraintName == "halaqah_name" {
		return d.ErrNameTaken
	}
	if err != nil || n > 0 {
		return err
	}
	current, err := one(db.List(ctx, s.tx, "read circle", halaqahs+` AND h.id=$1`, []any{h.ID}, pgx.RowToStructByPos[d.Halaqah]))
	if err != nil {
		return err
	}
	return &d.VersionError{Current: current.Version}
}

func (s session) SetPupils(ctx context.Context, halaqah value.ID, pupils []value.ID, by value.ID, at time.Time) error {
	// Two circles saved at once could both claim a pupil; one write at a time decides who is where.
	if _, err := s.tx.Run(ctx, "hold memberships", `SELECT pg_advisory_xact_lock(hashtextextended('tahfizh.membership:'||tenancy.current_unit()::text,0))`); err != nil {
		return err
	}
	if _, err := s.tx.Run(ctx, "end memberships", `UPDATE tahfizh.membership SET left_at=$3,left_by=$4
 WHERE unit_id=tenancy.current_unit() AND left_at IS NULL AND (halaqah_id=$1)<>(student_id=ANY($2::uuid[]))`, halaqah, pupils, at, by); err != nil {
		return err
	}
	ids := make([]value.ID, len(pupils))
	for i := range ids {
		ids[i] = value.NewID()
	}
	_, err := s.tx.Run(ctx, "start memberships", `INSERT INTO tahfizh.membership(id,halaqah_id,student_id,joined_at,joined_by) SELECT x.id,$1,x.student,$4,$5
 FROM unnest($2::uuid[],$3::uuid[]) AS x(id,student) WHERE NOT EXISTS (SELECT 1 FROM tahfizh.membership m
 WHERE m.unit_id=tenancy.current_unit() AND m.student_id=x.student AND m.left_at IS NULL)`, halaqah, ids, pupils, at, by)
	return err
}
